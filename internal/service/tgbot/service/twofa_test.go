package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auditModel "github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	twofaModel "github.com/YerzhanAkhmetov/birthday/internal/domain/login2fa/model"
	tgModel "github.com/YerzhanAkhmetov/birthday/internal/service/telegram/model"
)

// ---- подделки 2FA ----

type fakeTwofa struct {
	recs map[string]*twofaModel.Main
}

func (f *fakeTwofa) Get(_ context.Context, id string) (*twofaModel.Main, bool, error) {
	r, ok := f.recs[id]
	if !ok {
		return nil, false, nil
	}
	c := *r
	return &c, true, nil
}

func (f *fakeTwofa) Decide(_ context.Context, id string, ok bool, now time.Time) (*twofaModel.Main, bool, error) {
	r, found := f.recs[id]
	if !found || r.Status != twofaModel.StatusPending || !now.Before(r.ExpiresAt) {
		return nil, false, nil
	}
	r.Status = twofaModel.StatusDenied
	if ok {
		r.Status = twofaModel.StatusOk
	}
	c := *r
	return &c, true, nil
}

type fakeLocks struct{ locked []string }

func (f *fakeLocks) LockNow(_ context.Context, login, ip string, _ time.Time) (time.Duration, error) {
	f.locked = append(f.locked, login+"@"+ip)
	return 15 * time.Minute, nil
}

type fakeAudit struct{ actions []string }

func (f *fakeAudit) Log(_ context.Context, actor int64, action string, target int64) {
	f.actions = append(f.actions, fmt.Sprintf("%d %s %d", actor, action, target))
}

const (
	reqId   = "0b6f3a52-6a3e-4d7a-9a51-2c1f6e0b1a11"
	adminId = int64(1)
	adminTg = int64(999) // в newSvc Telegram 999 привязан к пользователю 1
)

func newTwofaSvc(status string, expires time.Time) (*Service, *fakeBot, *fakeTwofa, *fakeLocks, *fakeAudit) {
	s, bot, _ := newSvc()
	tw := &fakeTwofa{recs: map[string]*twofaModel.Main{reqId: {
		Id: reqId, UserId: adminId, Ip: "10.0.0.5", Status: status, ExpiresAt: expires,
	}}}
	locks, audit := &fakeLocks{}, &fakeAudit{}
	s.twofa, s.locks, s.audit = tw, locks, audit
	return s, bot, tw, locks, audit
}

func press(from int64, ok bool) tgModel.Update {
	return tgModel.Update{Id: 5, Callback: &tgModel.Callback{
		Id: "cb", FromId: from, ChatId: from, MessageId: 77, Data: twofaModel.CallbackData(reqId, ok),
	}}
}

// ---- сценарии ----

func TestTwofa_Confirm(t *testing.T) {
	s, bot, tw, locks, _ := newTwofaSvc(twofaModel.StatusPending, now.Add(time.Minute))
	require.NoError(t, s.Handle(context.Background(), press(adminTg, true)))

	assert.Equal(t, twofaModel.StatusOk, tw.recs[reqId].Status)
	assert.Equal(t, []editMsg{{adminTg, 77, fmt.Sprintf(TextTwofaOk, "10.0.0.5")}}, bot.edits, "кнопки заменены итогом")
	assert.Equal(t, []string{""}, bot.answers, "«часики» на кнопке убраны")
	assert.Empty(t, locks.locked)
}

func TestTwofa_Deny(t *testing.T) {
	s, bot, tw, locks, audit := newTwofaSvc(twofaModel.StatusPending, now.Add(time.Minute))
	require.NoError(t, s.Handle(context.Background(), press(adminTg, false)))

	assert.Equal(t, twofaModel.StatusDenied, tw.recs[reqId].Status)
	assert.Equal(t, []string{"user1@10.0.0.5"}, locks.locked, "пара «логин + IP» закрыта сразу")
	assert.Equal(t, []string{"1 " + auditModel.Login2faDenied + " 1"}, audit.actions)
	assert.Equal(t, []editMsg{{adminTg, 77, fmt.Sprintf(TextTwofaDenied, "10.0.0.5", 15)}}, bot.edits)
}

func TestTwofa_ForeignTelegram(t *testing.T) {
	s, bot, tw, locks, _ := newTwofaSvc(twofaModel.StatusPending, now.Add(time.Minute))
	require.NoError(t, s.Handle(context.Background(), press(555, true)))

	assert.Equal(t, twofaModel.StatusPending, tw.recs[reqId].Status, "чужое нажатие не засчитано")
	assert.Equal(t, []string{TextTwofaForeign}, bot.answers)
	assert.Empty(t, bot.edits)
	assert.Empty(t, locks.locked)
}

func TestTwofa_Expired(t *testing.T) {
	s, bot, tw, _, _ := newTwofaSvc(twofaModel.StatusPending, now.Add(-time.Second))
	require.NoError(t, s.Handle(context.Background(), press(adminTg, true)))

	assert.Equal(t, twofaModel.StatusPending, tw.recs[reqId].Status)
	assert.Equal(t, []editMsg{{adminTg, 77, TextTwofaExpired}}, bot.edits)
}

func TestTwofa_SecondPress(t *testing.T) {
	s, bot, tw, locks, _ := newTwofaSvc(twofaModel.StatusOk, now.Add(time.Minute))
	require.NoError(t, s.Handle(context.Background(), press(adminTg, false)))

	assert.Equal(t, twofaModel.StatusOk, tw.recs[reqId].Status, "«Это не я» после «Это я» не перепишет ответ")
	assert.Equal(t, []string{TextTwofaDone}, bot.answers)
	assert.Empty(t, locks.locked)
}

func TestTwofa_UnknownOrForeignButton(t *testing.T) {
	s, bot, _, _, _ := newTwofaSvc(twofaModel.StatusPending, now.Add(time.Minute))
	for _, data := range []string{"other:button", "2fa:ok:not-a-uuid", "2fa:ok:" + "11111111-1111-1111-1111-111111111111"} {
		u := tgModel.Update{Callback: &tgModel.Callback{Id: "cb", FromId: adminTg, ChatId: adminTg, MessageId: 1, Data: data}}
		require.NoError(t, s.Handle(context.Background(), u), data)
	}
	assert.Len(t, bot.answers, 3, "на каждое нажатие ответили")
	assert.Equal(t, []editMsg{{adminTg, 1, TextTwofaExpired}}, bot.edits, "незнакомый id → «время вышло»")
	assert.Empty(t, bot.sent)
}
