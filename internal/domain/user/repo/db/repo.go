package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"

	commonRepo "github.com/YerzhanAkhmetov/birthday/internal/domain/common/repo/pg"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

const tableName = "app_user"

var (
	// password_hash, коды Telegram — не выбираем: в список и в ответы они не попадают
	columns = []string{
		"id", "display_name", "login", "must_change_password", "token_version", "role", "active",
		"coalesce(person_id, 0)", "coalesce(phone, '')", "coalesce(email, '')", "tg_chat_id IS NOT NULL",
		"tg_chat_id IS NULL AND tg_blocked_at IS NOT NULL",
		"to_char(dm_time, 'HH24:MI')", "dm_days_before", "dm_friends", "dm_colleagues", "dm_relatives",
		"created_at", "updated_at",
		// версия фото: само фото (bytea) не тянем — только время изменения
		// floor, а не ::bigint (тот округляет): иначе на 1 мс расходится с UnixMilli в ответе PUT /api/me/avatar
		"coalesce((SELECT floor(extract(epoch FROM a.updated_at) * 1000)::bigint FROM user_avatar a WHERE a.user_id = app_user.id), 0)",
	}
	allowedSort = map[string]string{
		"id": "id", "login": "login", "display_name": "lower(display_name)", "role": "role", "created_at": "created_at",
	}
	defaultSort = []string{"lower(display_name)", "id"}
)

type Repo struct {
	*commonRepo.Base
}

func New(con *pgxpool.Pool) *Repo {
	return &Repo{Base: commonRepo.NewBase(con)}
}

func scanMain(row commonRepo.RowScanner) (*model.Main, error) {
	m := &model.Main{}
	err := row.Scan(&m.Id, &m.DisplayName, &m.Login, &m.MustChangePassword, &m.TokenVersion, &m.Role, &m.Active,
		&m.PersonId, &m.Phone, &m.Email, &m.TgLinked, &m.TgBlocked,
		&m.DmTime, &m.DmDaysBefore, &m.DmFriends, &m.DmColleagues, &m.DmRelatives,
		&m.CreatedAt, &m.UpdatedAt, &m.AvatarVersion)
	return m, err
}

func (r *Repo) getConditions(pars *model.ListReq) squirrel.Sqlizer {
	conds := squirrel.And{}
	if pars.Q != nil && *pars.Q != "" {
		like := commonRepo.LikePattern(*pars.Q)
		conds = append(conds, squirrel.Or{squirrel.ILike{"login": like}, squirrel.ILike{"display_name": like}})
	}
	if pars.Role != nil && *pars.Role != "" {
		conds = append(conds, squirrel.Eq{"role": *pars.Role})
	}
	return conds
}

func (r *Repo) List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error) {
	qb := r.QB.Select().From(tableName).Where(r.getConditions(pars))
	items := make([]*model.Main, 0)
	tCount, err := r.Base.List(ctx, qb, columns, pars.ListParams, allowedSort, defaultSort,
		func(row commonRepo.RowScanner) error {
			m, err := scanMain(row)
			if err != nil {
				return err
			}
			items = append(items, m)
			return nil
		})
	if err != nil {
		return nil, 0, fmt.Errorf("list: %w", err)
	}
	return items, tCount, nil
}

func (r *Repo) Get(ctx context.Context, id int64) (*model.Main, bool, error) {
	sql, args, err := r.QB.Select(columns...).From(tableName).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return nil, false, fmt.Errorf("build get: %w", err)
	}
	m, err := scanMain(r.DB(ctx).QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get: %w", err)
	}
	return m, true, nil
}

// GetAuthByLogin — для входа: id, хеш, активен. Логин уже в нижнем регистре.
func (r *Repo) GetAuthByLogin(ctx context.Context, login string) (*model.Auth, bool, error) {
	a := &model.Auth{}
	err := r.DB(ctx).QueryRow(ctx, `SELECT id, password_hash, active FROM app_user WHERE login = $1`, login).
		Scan(&a.Id, &a.PasswordHash, &a.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get auth: %w", err)
	}
	return a, true, nil
}

func (r *Repo) GetPasswordHash(ctx context.Context, id int64) (string, error) {
	var h string
	err := r.DB(ctx).QueryRow(ctx, `SELECT password_hash FROM app_user WHERE id = $1`, id).Scan(&h)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errs.ObjectNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get hash: %w", err)
	}
	return h, nil
}

// CountActiveAdmins — сколько админов могут войти (нет ни одного → создаём первого из env).
func (r *Repo) CountActiveAdmins(ctx context.Context) (int64, error) {
	var n int64
	err := r.DB(ctx).QueryRow(ctx, `SELECT count(*) FROM app_user WHERE role = 'admin' AND active`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count admins: %w", err)
	}
	return n, nil
}

// AdminTgChatIds — личка Telegram всех активных админов (куда слать сообщения о сбоях, решение 28).
func (r *Repo) AdminTgChatIds(ctx context.Context) ([]int64, error) {
	rows, err := r.DB(ctx).Query(ctx,
		`SELECT tg_chat_id FROM app_user WHERE role = 'admin' AND active AND tg_chat_id IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("admin tg chats: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("collect admin tg chats: %w", err)
	}
	return ids, nil
}

// TgChatId — личка Telegram активного пользователя (0 — не привязан, выключен или нет такого).
func (r *Repo) TgChatId(ctx context.Context, id int64) (int64, error) {
	var chatId *int64
	err := r.DB(ctx).QueryRow(ctx, `SELECT tg_chat_id FROM app_user WHERE id = $1 AND active`, id).Scan(&chatId)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("tg chat id: %w", err)
	}
	if chatId == nil {
		return 0, nil
	}
	return *chatId, nil
}

// SetTgLinkCode — новый код привязки (хеш). Старый код тем самым отменяется (решение 28).
func (r *Repo) SetTgLinkCode(ctx context.Context, id int64, hash string, expiresAt time.Time) error {
	tag, err := r.DB(ctx).Exec(ctx,
		`UPDATE app_user SET tg_link_code_hash = $2, tg_link_expires_at = $3 WHERE id = $1`, id, hash, expiresAt)
	if err != nil {
		return fmt.Errorf("set tg link code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// LinkTelegram — /start <код>: одним UPDATE находим живой код, привязываем чат и гасим код (повтор → не найдено).
// Чат уже у другого пользователя → ErrTgTaken (UNIQUE tg_chat_id), код при этом остаётся.
func (r *Repo) LinkTelegram(ctx context.Context, hash string, chatId int64, now time.Time) (int64, string, error) {
	var (
		id   int64
		name string
	)
	err := r.DB(ctx).QueryRow(ctx,
		`UPDATE app_user SET tg_chat_id = $2, tg_link_code_hash = NULL, tg_link_expires_at = NULL,
		        tg_blocked_at = NULL, updated_at = $3
		 WHERE tg_link_code_hash = $1 AND tg_link_expires_at > $3 AND active
		 RETURNING id, display_name`, hash, chatId, now).Scan(&id, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", model.ErrTgCodeInvalid
	}
	if c, ok := commonRepo.UniqueViolation(err); ok && c == "app_user_tg_chat_id_key" {
		return 0, "", model.ErrTgTaken
	}
	if err != nil {
		return 0, "", fmt.Errorf("link telegram: %w", err)
	}
	return id, name, nil
}

// UnlinkTelegram — «Отключить» (blockedAt zero) или бот заблокирован (blockedAt — когда узнали).
func (r *Repo) UnlinkTelegram(ctx context.Context, id int64, blockedAt time.Time) error {
	var blocked any
	if !blockedAt.IsZero() {
		blocked = blockedAt
	}
	_, err := r.DB(ctx).Exec(ctx,
		`UPDATE app_user SET tg_chat_id = NULL, tg_link_code_hash = NULL, tg_link_expires_at = NULL,
		        tg_blocked_at = $2, updated_at = now()
		 WHERE id = $1`, id, blocked)
	if err != nil {
		return fmt.Errorf("unlink telegram: %w", err)
	}
	return nil
}

// SetPwdResetCode — новый код сброса пароля (хеш), счётчик попыток с нуля. Прежний код тем самым отменяется.
func (r *Repo) SetPwdResetCode(ctx context.Context, id int64, hash string, expiresAt time.Time) error {
	tag, err := r.DB(ctx).Exec(ctx,
		`UPDATE app_user SET pwd_reset_code_hash = $2, pwd_reset_expires_at = $3, pwd_reset_attempts = 0
		 WHERE id = $1`, id, hash, expiresAt)
	if err != nil {
		return fmt.Errorf("set pwd reset code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// UsePwdResetAttempt — засчитать ввод кода и сравнить его одной командой: параллельные подборы
// не проскочат лимит попыток. Нет живого кода / попытки кончились / не совпал → ErrPwdResetCodeInvalid.
func (r *Repo) UsePwdResetAttempt(ctx context.Context, id int64, hash string, now time.Time, maxAttempts int) error {
	var match bool
	err := r.DB(ctx).QueryRow(ctx,
		`UPDATE app_user SET pwd_reset_attempts = pwd_reset_attempts + 1
		 WHERE id = $1 AND active AND pwd_reset_code_hash IS NOT NULL
		   AND pwd_reset_expires_at > $3 AND pwd_reset_attempts < $4
		 RETURNING pwd_reset_code_hash = $2`, id, hash, now, maxAttempts).Scan(&match)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrPwdResetCodeInvalid
	}
	if err != nil {
		return fmt.Errorf("use pwd reset attempt: %w", err)
	}
	if !match {
		return model.ErrPwdResetCodeInvalid
	}
	return nil
}

// ApplyPwdReset — новый пароль по проверенному коду: гасим код, старые сессии выходят (token_version + 1).
// Код уже использован параллельным запросом → ErrPwdResetCodeInvalid.
func (r *Repo) ApplyPwdReset(ctx context.Context, id int64, hash, passwordHash string, now time.Time) error {
	tag, err := r.DB(ctx).Exec(ctx,
		`UPDATE app_user SET password_hash = $3, must_change_password = FALSE, token_version = token_version + 1,
		        pwd_reset_code_hash = NULL, pwd_reset_expires_at = NULL, pwd_reset_attempts = 0, updated_at = $4
		 WHERE id = $1 AND active AND pwd_reset_code_hash = $2`, id, hash, passwordHash, now)
	if err != nil {
		return fmt.Errorf("apply pwd reset: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return model.ErrPwdResetCodeInvalid
	}
	return nil
}

// DmUsers — кому сейчас можно писать в личку: активные с привязанным Telegram.
func (r *Repo) DmUsers(ctx context.Context) ([]*model.DmUser, error) {
	rows, err := r.DB(ctx).Query(ctx,
		`SELECT id, login, tg_chat_id, coalesce(person_id, 0), to_char(dm_time, 'HH24:MI'), dm_days_before,
		        dm_friends, dm_colleagues, dm_relatives, dm_error_at
		 FROM app_user WHERE active AND tg_chat_id IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("dm users: %w", err)
	}
	res, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*model.DmUser, error) {
		u := &model.DmUser{}
		var errAt *time.Time
		err := row.Scan(&u.Id, &u.Login, &u.TgChatId, &u.PersonId, &u.DmTime, &u.DmDaysBefore,
			&u.DmFriends, &u.DmColleagues, &u.DmRelatives, &errAt)
		u.DmErrorAt = lo.FromPtr(errAt)
		return u, err
	})
	if err != nil {
		return nil, fmt.Errorf("collect dm users: %w", err)
	}
	return res, nil
}

// MarkDmError — запомнить, что админам о сбое лички уже написали (раз в сутки).
func (r *Repo) MarkDmError(ctx context.Context, id int64, at time.Time) error {
	if _, err := r.DB(ctx).Exec(ctx, `UPDATE app_user SET dm_error_at = $2 WHERE id = $1`, id, at); err != nil {
		return fmt.Errorf("mark dm error: %w", err)
	}
	return nil
}

func setMap(obj *model.Edit) map[string]any {
	set := map[string]any{}
	if obj.DisplayName != nil {
		set["display_name"] = *obj.DisplayName
	}
	if obj.Login != nil {
		set["login"] = *obj.Login
	}
	if obj.PasswordHash != nil {
		set["password_hash"] = *obj.PasswordHash
	}
	if obj.MustChangePassword != nil {
		set["must_change_password"] = *obj.MustChangePassword
	}
	if obj.BumpTokenVersion {
		set["token_version"] = squirrel.Expr("token_version + 1")
	}
	if obj.Role != nil {
		set["role"] = *obj.Role
	}
	if obj.Active != nil {
		set["active"] = *obj.Active
	}
	if obj.PersonId != nil {
		set["person_id"] = nullIfZero(*obj.PersonId)
	}
	if obj.Phone != nil {
		set["phone"] = nullIfEmpty(*obj.Phone)
	}
	if obj.Email != nil {
		set["email"] = nullIfEmpty(*obj.Email)
	}
	if obj.DmTime != nil {
		set["dm_time"] = squirrel.Expr("CAST(?::text AS time)", *obj.DmTime)
	}
	if obj.DmDaysBefore != nil {
		set["dm_days_before"] = *obj.DmDaysBefore
	}
	if obj.DmFriends != nil {
		set["dm_friends"] = *obj.DmFriends
	}
	if obj.DmColleagues != nil {
		set["dm_colleagues"] = *obj.DmColleagues
	}
	if obj.DmRelatives != nil {
		set["dm_relatives"] = *obj.DmRelatives
	}
	if obj.UpdatedAt != nil {
		set["updated_at"] = *obj.UpdatedAt
	}
	return set
}

func (r *Repo) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	sql, args, err := r.QB.Insert(tableName).SetMap(setMap(obj)).Suffix("RETURNING id").ToSql()
	if err != nil {
		return 0, fmt.Errorf("build create: %w", err)
	}
	var id int64
	if err = r.DB(ctx).QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		return 0, mapErr(fmt.Errorf("create: %w", err))
	}
	return id, nil
}

func (r *Repo) Update(ctx context.Context, id int64, obj *model.Edit) error {
	set := setMap(obj)
	if len(set) == 0 {
		return nil
	}
	sql, args, err := r.QB.Update(tableName).SetMap(set).Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build update: %w", err)
	}
	tag, err := r.DB(ctx).Exec(ctx, sql, args...)
	if err != nil {
		return mapErr(fmt.Errorf("update: %w", err))
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// Delete — его личные контакты удаляются каскадом, записи журнала остаются (actor = NULL).
func (r *Repo) Delete(ctx context.Context, id int64) error {
	tag, err := r.DB(ctx).Exec(ctx, `DELETE FROM app_user WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ObjectNotFound
	}
	return nil
}

// mapErr — занятый логин/человек, несуществующий человек, неверный формат → ошибка поля, а не 500.
func mapErr(err error) error {
	if c, ok := commonRepo.UniqueViolation(err); ok {
		switch c {
		case "app_user_login_key":
			return errs.Invalid("Логин уже занят", map[string]string{"login": util.FieldTaken})
		case "app_user_person_id_key":
			return errs.Invalid("Этот человек уже связан с другим пользователем", map[string]string{"person_id": util.FieldTaken})
		}
	}
	if c, _ := commonRepo.ForeignKeyViolation(err); c == "app_user_person_id_fkey" {
		return errs.Invalid("Человек не найден", map[string]string{"person_id": util.FieldNotFound})
	}
	return err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullIfZero(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}
