package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	contactModel "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	dmModel "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/service/greeting"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// tickDms — личка (решение 22): каждому пользователю с привязанным Telegram — в его время.
func (s *Service) tickDms(ctx context.Context, today, nowLocal time.Time) error {
	users, err := s.users.DmUsers(ctx)
	if err != nil {
		return fmt.Errorf("users.DmUsers: %w", err)
	}
	users = lo.Filter(users, func(u *userModel.DmUser, _ int) bool {
		return (u.DmFriends || u.DmColleagues || u.DmRelatives) && due(u.DmTime, nowLocal)
	})
	if len(users) == 0 {
		return nil
	}

	var relatives []*personModel.Main // общий календарь — читаем один раз за тик, если кому-то нужен
	if lo.SomeBy(users, func(u *userModel.DmUser) bool { return u.DmRelatives }) {
		if relatives, _, err = s.persons.List(ctx, &personModel.ListReq{}); err != nil {
			return fmt.Errorf("persons.List: %w", err)
		}
	}

	for _, u := range users {
		if ctx.Err() != nil {
			return nil
		}
		var contacts []*contactModel.Main
		if u.DmFriends || u.DmColleagues {
			if contacts, _, err = s.contacts.List(ctx, &contactModel.ListReq{OwnerUserId: u.Id}); err != nil {
				slog.Error("scheduler: dm contacts", "user_id", u.Id, "error", err)
				continue
			}
		}
		for _, j := range dmPlan(today, u, contacts, relatives) {
			if ctx.Err() != nil {
				return nil
			}
			stop, err := s.processDm(ctx, j, today)
			if err != nil {
				slog.Error("scheduler: dm job", "user_id", u.Id, "subject", j.Subj.Subject, "subject_id", j.Subj.Id,
					"kind", j.Kind, "error", err)
			}
			if stop {
				break // бот заблокирован — остальным сообщениям этому пользователю не бывать
			}
		}
	}
	return nil
}

// processDm — как process у групп. stop=true — пользователь заблокировал бота, дальше ему не пишем.
func (s *Service) processDm(ctx context.Context, j dmJob, today time.Time) (bool, error) {
	u := j.User
	key := dmModel.Key{UserId: u.Id, Subject: j.Subj.Subject, SubjectId: j.Subj.Id, NotifyDate: today, Kind: j.Kind}
	log := []any{"user_id", u.Id, "subject", j.Subj.Subject, "subject_id", j.Subj.Id, "kind", j.Kind}

	l, _, err := s.dms.Get(ctx, key)
	if err != nil {
		return false, fmt.Errorf("dms.Get: %w", err)
	}
	prev, ok := dmNextAttempt(l, s.now())
	if !ok {
		return false, nil
	}
	claimed, err := s.dms.Claim(ctx, key, prev)
	if err != nil {
		return false, fmt.Errorf("dms.Claim: %w", err)
	}
	if !claimed {
		return false, nil
	}
	attempt := prev + 1

	sendErr := s.send(ctx, u.TgChatId, dmText(j, today))
	if sendErr == nil {
		if err = s.dms.MarkSent(ctx, key, s.now()); err != nil {
			return false, fmt.Errorf("dms.MarkSent: %w", err)
		}
		slog.Info("scheduler: dm sent", append(log, "attempt", attempt)...)
		return false, nil
	}

	te := tgModel.AsError(sendErr)
	if te.Kind == tgModel.ErrForbidden {
		// пользователь сам заблокировал бота: отвязываем, админам не пишем (решение 28)
		if err = s.dms.GiveUp(ctx, key); err != nil {
			return true, fmt.Errorf("dms.GiveUp: %w", err)
		}
		if err = s.users.BlockTelegram(ctx, u.Id, s.now()); err != nil {
			return true, fmt.Errorf("users.BlockTelegram: %w", err)
		}
		slog.Info("scheduler: dm blocked by user — telegram unlinked", "user_id", u.Id)
		return true, nil
	}
	if !te.Permanent() && attempt < dmModel.MaxAttempts {
		slog.Warn("scheduler: dm failed, will retry", append(log, "attempt", attempt, "error", te.Error())...)
		return false, nil
	}
	if err = s.dms.GiveUp(ctx, key); err != nil {
		return false, fmt.Errorf("dms.GiveUp: %w", err)
	}
	slog.Error("scheduler: dm failed", append(log, "attempt", attempt, "error", te.Error())...)
	return false, s.dmFailed(ctx, u, te, today)
}

// dmFailed — сообщение админам не чаще раза в сутки на пользователя (решение 28): только логин, без ФИО и заметок.
func (s *Service) dmFailed(ctx context.Context, u *userModel.DmUser, te *tgModel.Error, today time.Time) error {
	if !u.DmErrorAt.IsZero() && greeting.Today(u.DmErrorAt, s.loc).Equal(today) {
		return nil
	}
	now := s.now()
	if err := s.users.MarkDmError(ctx, u.Id, now); err != nil {
		return fmt.Errorf("users.MarkDmError: %w", err)
	}
	u.DmErrorAt = now
	s.alertAdmins(ctx, fmt.Sprintf("⚠️ Не удалось отправить напоминание пользователю «%s»: %s.", u.Login, dmErrText(te)))
	return nil
}
