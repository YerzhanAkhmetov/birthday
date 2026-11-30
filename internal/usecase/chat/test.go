package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// TestEvery — кнопку «Тест» можно жать не чаще раза в 10 с на чат (решение 27).
const TestEvery = 10 * time.Second

// SendTest — «🧪 Тест» + шаблон «в день» на ближайшем имениннике из получателей (решение 27).
// В журнал отправок не пишем. Дошло — ошибку с карточки чата стираем (админ проверил, что всё починил).
func (u *Usecase) SendTest(ctx context.Context, id int64) error {
	if _, err := session.Require(ctx, session.RoleAdmin); err != nil {
		return err
	}
	if id <= 0 {
		return errs.IdRequired
	}
	if !u.bot.Enabled() {
		return errs.ErrFull{Err: errs.BotDisabled, Desc: "Бот не настроен: нет TELEGRAM_BOT_TOKEN на сервере"}
	}
	c, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return fmt.Errorf("svc.Get: %w", err)
	}
	now := u.now()
	if !u.testLimiter.Allow("chat:"+strconv.FormatInt(id, 10), now) {
		return errs.ErrFull{Err: errs.TooManyAttempts, Desc: "Тест уже отправлен — подождите 10 секунд"}
	}

	text, err := u.testText(ctx, c.Name, c.TemplateDayId, c.RecipientIds, greeting.Today(now, u.loc))
	if err != nil {
		return err
	}
	if err = u.bot.SendMessage(ctx, c.ExternalId, text); err != nil {
		te := tgModel.AsError(err)
		slog.Warn("chat test failed", "chat_id", id, "error", te.Error())
		return errs.ErrFull{Err: errs.TelegramFailed, Desc: te.UserText()}
	}
	if c.LastError != "" {
		if err = u.svc.ClearError(ctx, id); err != nil {
			return fmt.Errorf("svc.ClearError: %w", err)
		}
	}
	slog.Info("chat test sent", "chat_id", id)
	return nil
}

func (u *Usecase) testText(ctx context.Context, chatName string, tplId int64, recipIds []int64, today time.Time) (string, error) {
	const prefix = "🧪 Тест\n"
	if len(recipIds) == 0 {
		return prefix + "Бот подключён к чату «" + chatName + "». Получателей пока нет — выберите их в приложении.", nil
	}
	tpl, _, err := u.tplSvc.Get(ctx, tplId, true)
	if err != nil {
		return "", fmt.Errorf("tplSvc.Get: %w", err)
	}
	persons, _, err := u.persons.List(ctx, &personModel.ListReq{Ids: new(recipIds)})
	if err != nil {
		return "", fmt.Errorf("persons.List: %w", err)
	}
	if len(persons) == 0 {
		return prefix + "Бот подключён к чату «" + chatName + "».", nil
	}
	// ближайший именинник; при равенстве — кто раньше внесён
	p := lo.MinBy(persons, func(a, b *personModel.Main) bool {
		da, db := greeting.NextBirthday(a.BirthDate, today).Days, greeting.NextBirthday(b.BirthDate, today).Days
		return da < db || (da == db && a.Id < b.Id)
	})
	subj := greeting.Subject{LastName: p.LastName, FirstName: p.FirstName, BirthDate: p.BirthDate, NoYear: !p.BirthYearKnown}
	return prefix + greeting.Fill(tpl.Text, subj, today, 0), nil
}
