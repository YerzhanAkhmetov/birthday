package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/samber/lo"

	chatModel "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

const (
	tickEvery = time.Minute
	// 429 «подождите N секунд»: короткую паузу ждём тут же, длинную — до следующего повтора
	maxInlineWait = 30 * time.Second
	personsChunk  = 1000
)

type Service struct {
	chats     chatI
	persons   personI
	contacts  contactI
	templates templateI
	notifs    notificationI
	dms       dmLogI
	users     userI
	bot       botI
	loc       *time.Location
	now       func() time.Time
}

func New(chats chatI, persons personI, contacts contactI, templates templateI, notifs notificationI, dms dmLogI,
	users userI, bot botI, loc *time.Location) *Service {
	return &Service{
		chats: chats, persons: persons, contacts: contacts, templates: templates, notifs: notifs, dms: dms,
		users: users, bot: bot, loc: loc, now: time.Now,
	}
}

func (s *Service) Run(ctx context.Context) {
	if !s.bot.Enabled() {
		return
	}
	slog.Info("scheduler: started", "tz", s.loc.String())
	t := time.NewTicker(tickEvery)
	defer t.Stop()
	for {
		s.safeTick(ctx)
		select {
		case <-ctx.Done():
			slog.Info("scheduler: stopped")
			return
		case <-t.C:
		}
	}
}

// safeTick — паника в одном тике не роняет приложение и не останавливает следующие тики.
func (s *Service) safeTick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("scheduler: panic", "panic", fmt.Sprint(r))
		}
	}()
	if err := s.Tick(ctx); err != nil && ctx.Err() == nil {
		slog.Error("scheduler: tick", "error", err)
	}
}

// Tick — один проход: кого пора поздравить сейчас (группы, потом личка). Экспортирован для тестов.
func (s *Service) Tick(ctx context.Context) error {
	release, ok, err := s.notifs.TryLock(ctx)
	if err != nil {
		return fmt.Errorf("notifs.TryLock: %w", err)
	}
	if !ok {
		slog.Debug("scheduler: другой процесс уже рассылает")
		return nil
	}
	defer release()

	now := s.now()
	today := greeting.Today(now, s.loc)
	nowLocal := now.In(s.loc)

	// сбой групп не мешает личке и наоборот
	gErr := s.tickGroups(ctx, today, nowLocal)
	if gErr != nil {
		gErr = fmt.Errorf("groups: %w", gErr)
	}
	dErr := s.tickDms(ctx, today, nowLocal)
	if dErr != nil {
		dErr = fmt.Errorf("dms: %w", dErr)
	}
	return errors.Join(gErr, dErr)
}

func (s *Service) tickGroups(ctx context.Context, today, nowLocal time.Time) error {
	chats, _, err := s.chats.List(ctx, &chatModel.ListReq{})
	if err != nil {
		return fmt.Errorf("chats.List: %w", err)
	}
	chats = lo.Filter(chats, func(c *chatModel.Main, _ int) bool {
		return len(c.RecipientIds) > 0 && due(c.NotifyTime, nowLocal)
	})
	if len(chats) == 0 {
		return nil
	}

	persons, err := s.loadPersons(ctx, chats)
	if err != nil {
		return err
	}

	tpls := map[int64]*templateModel.Main{}
	for _, j := range plan(today, chats, persons) {
		if ctx.Err() != nil {
			return nil
		}
		if err = s.process(ctx, j, today, tpls); err != nil {
			slog.Error("scheduler: job", "chat_id", j.Chat.Id, "person_id", j.Person.Id, "kind", j.Kind, "error", err)
		}
	}
	return nil
}

func (s *Service) loadPersons(ctx context.Context, chats []*chatModel.Main) (map[int64]*personModel.Main, error) {
	ids := lo.Uniq(lo.FlatMap(chats, func(c *chatModel.Main, _ int) []int64 { return c.RecipientIds }))
	res := make(map[int64]*personModel.Main, len(ids))
	for _, chunk := range lo.Chunk(ids, personsChunk) {
		items, _, err := s.persons.List(ctx, &personModel.ListReq{Ids: new(chunk)})
		if err != nil {
			return nil, fmt.Errorf("persons.List: %w", err)
		}
		maps.Copy(res, lo.KeyBy(items, func(p *personModel.Main) int64 { return p.Id }))
	}
	return res, nil
}

// process — одно сообщение: проверить журнал → занять попытку → отправить → записать итог.
func (s *Service) process(ctx context.Context, j job, today time.Time, tpls map[int64]*templateModel.Main) error {
	key := notifModel.Key{PersonId: j.Person.Id, ChatId: j.Chat.Id, NotifyDate: today, Kind: j.Kind}

	l, _, err := s.notifs.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("notifs.Get: %w", err)
	}
	prev, ok := nextAttempt(l, s.now())
	if !ok {
		return nil
	}

	text, ok, err := s.text(ctx, j, today, tpls)
	if err != nil || !ok {
		return err
	}

	claimed, err := s.notifs.Claim(ctx, key, prev)
	if err != nil {
		return fmt.Errorf("notifs.Claim: %w", err)
	}
	if !claimed {
		return nil // запись изменилась после Get — значит, её уже обработали
	}
	attempt := prev + 1

	sendErr := s.send(ctx, j.Chat.ExternalId, text)
	if sendErr == nil {
		// «лучше дубль, чем пропуск»: sent пишем сразу после ответа Telegram (решение 27)
		if err = s.notifs.MarkSent(ctx, key, s.now()); err != nil {
			return fmt.Errorf("notifs.MarkSent: %w", err)
		}
		if err = s.chats.MarkSent(ctx, j.Chat.Id, s.now()); err != nil {
			return fmt.Errorf("chats.MarkSent: %w", err)
		}
		j.Chat.LastError, j.Chat.LastErrorAt = "", time.Time{}
		slog.Info("scheduler: sent", "chat_id", j.Chat.Id, "person_id", j.Person.Id, "kind", j.Kind, "attempt", attempt)
		return nil
	}

	te := tgModel.AsError(sendErr)
	if !te.Permanent() && attempt < notifModel.MaxAttempts {
		slog.Warn("scheduler: send failed, will retry", "chat_id", j.Chat.Id, "person_id", j.Person.Id,
			"kind", j.Kind, "attempt", attempt, "error", te.Error())
		return nil
	}
	if err = s.notifs.GiveUp(ctx, key); err != nil {
		return fmt.Errorf("notifs.GiveUp: %w", err)
	}
	slog.Error("scheduler: send failed", "chat_id", j.Chat.Id, "person_id", j.Person.Id, "kind", j.Kind,
		"attempt", attempt, "error", te.Error())
	return s.chatFailed(ctx, j.Chat, te, today)
}

// text — сообщение по шаблону чата. Шаблона нет (удалили / не выбран) — пропускаем с ошибкой в лог.
func (s *Service) text(ctx context.Context, j job, today time.Time, tpls map[int64]*templateModel.Main) (string, bool, error) {
	tplId := j.Chat.TemplateDayId
	if j.Kind == templateModel.KindBefore {
		tplId = j.Chat.TemplateBeforeId
	}
	if tplId == 0 {
		return "", false, nil
	}
	tpl, ok := tpls[tplId]
	if !ok {
		var found bool
		var err error
		tpl, found, err = s.templates.Get(ctx, tplId, false)
		if err != nil {
			return "", false, fmt.Errorf("templates.Get: %w", err)
		}
		if !found {
			return "", false, fmt.Errorf("template %d not found", tplId)
		}
		tpls[tplId] = tpl
	}
	subj := greeting.Subject{
		LastName: j.Person.LastName, FirstName: j.Person.FirstName,
		BirthDate: j.Person.BirthDate, NoYear: !j.Person.BirthYearKnown,
	}
	return greeting.Fill(tpl.Text, subj, today, j.Days), true, nil
}

// send — с одной короткой паузой на 429 (Telegram сам говорит, сколько ждать).
func (s *Service) send(ctx context.Context, chatId int64, text string) error {
	err := s.bot.SendMessage(ctx, chatId, text)
	if err == nil {
		return nil
	}
	te := tgModel.AsError(err)
	if te.Kind != tgModel.ErrRateLimited || te.RetryAfter > maxInlineWait {
		return err
	}
	select {
	case <-ctx.Done():
		return err
	case <-time.After(te.RetryAfter):
	}
	return s.bot.SendMessage(ctx, chatId, text)
}

// chatFailed — ошибка на карточку чата + сообщение админам не чаще раза в сутки на чат (решение 28).
func (s *Service) chatFailed(ctx context.Context, c *chatModel.Main, te *tgModel.Error, today time.Time) error {
	alreadyToday := !c.LastErrorAt.IsZero() && greeting.Today(c.LastErrorAt, s.loc).Equal(today)
	now := s.now()
	msg := te.UserText()
	if err := s.chats.MarkError(ctx, c.Id, msg, now); err != nil {
		return fmt.Errorf("chats.MarkError: %w", err)
	}
	c.LastError, c.LastErrorAt = msg, now
	if alreadyToday {
		return nil
	}
	s.alertAdmins(ctx, fmt.Sprintf("⚠️ Не удалось отправить поздравление в чат «%s»: %s.", c.Name, msg))
	return nil
}

// alertAdmins — личка всех админов с привязанным Telegram. Не дошло — только WARN (это и так сообщение о сбое).
func (s *Service) alertAdmins(ctx context.Context, text string) {
	ids, err := s.users.AdminTgChatIds(ctx)
	if err != nil {
		slog.Error("scheduler: admin chats", "error", err)
		return
	}
	if len(ids) == 0 {
		slog.Warn("scheduler: нет админов с привязанным Telegram — о сбое знает только лог и карточка чата")
		return
	}
	for _, id := range slices.Compact(slices.Sorted(slices.Values(ids))) {
		if err = s.bot.SendMessage(ctx, id, text); err != nil {
			slog.Warn("scheduler: admin alert failed", "error", tgModel.AsError(err).Error())
		}
	}
}
