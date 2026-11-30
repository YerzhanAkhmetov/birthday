package chat

import (
	"context"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
)

type ServiceI interface {
	List(ctx context.Context, pars *model.ListReq) ([]*model.Main, int64, error)
	Get(ctx context.Context, id int64, errNE bool) (*model.Main, bool, error)
	Create(ctx context.Context, obj *model.Edit) (int64, error)
	Update(ctx context.Context, id int64, obj *model.Edit) error
	Delete(ctx context.Context, id int64) error
	SetRecipients(ctx context.Context, chatId int64, personIds []int64) error
	ClearError(ctx context.Context, id int64) error
}

// PersonServiceI — получатели чата (для тестового сообщения).
type PersonServiceI interface {
	List(ctx context.Context, pars *personModel.ListReq) ([]*personModel.Main, int64, error)
}

// BotI — отправка в Telegram (internal/service/telegram).
type BotI interface {
	Enabled() bool
	SendMessage(ctx context.Context, chatId int64, text string) error
}

// LimiterI — «Тест» не чаще раза в 10 с на чат.
type LimiterI interface {
	Allow(key string, now time.Time) bool
}

// TemplateServiceI — проверить, что выбранный шаблон существует и нужного вида.
type TemplateServiceI interface {
	Get(ctx context.Context, id int64, errNE bool) (*templateModel.Main, bool, error)
}

// AuditI — журнал действий админа (решение 26).
type AuditI interface {
	Log(ctx context.Context, actorUserId int64, action string, targetId int64)
}
