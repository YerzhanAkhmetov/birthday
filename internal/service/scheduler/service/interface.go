package service

import (
	"context"
	"time"

	chatModel "github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	contactModel "github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	dmModel "github.com/YerzhanAkhmetov/birthday/internal/domain/dmlog/model"
	notifModel "github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	templateModel "github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
)

type chatI interface {
	List(ctx context.Context, pars *chatModel.ListReq) ([]*chatModel.Main, int64, error)
	MarkSent(ctx context.Context, id int64, at time.Time) error
	MarkError(ctx context.Context, id int64, msg string, at time.Time) error
}

type personI interface {
	List(ctx context.Context, pars *personModel.ListReq) ([]*personModel.Main, int64, error)
}

type templateI interface {
	Get(ctx context.Context, id int64, errNE bool) (*templateModel.Main, bool, error)
}

type notificationI interface {
	TryLock(ctx context.Context) (func(), bool, error)
	Get(ctx context.Context, k notifModel.Key) (*notifModel.Log, bool, error)
	Claim(ctx context.Context, k notifModel.Key, prevAttempts int) (bool, error)
	MarkSent(ctx context.Context, k notifModel.Key, at time.Time) error
	GiveUp(ctx context.Context, k notifModel.Key) error
}

type userI interface {
	AdminTgChatIds(ctx context.Context) ([]int64, error)
	DmUsers(ctx context.Context) ([]*userModel.DmUser, error)
	BlockTelegram(ctx context.Context, id int64, at time.Time) error
	MarkDmError(ctx context.Context, id int64, at time.Time) error
}

type contactI interface {
	List(ctx context.Context, pars *contactModel.ListReq) ([]*contactModel.Main, int64, error)
}

type dmLogI interface {
	Get(ctx context.Context, k dmModel.Key) (*dmModel.Log, bool, error)
	Claim(ctx context.Context, k dmModel.Key, prevAttempts int) (bool, error)
	MarkSent(ctx context.Context, k dmModel.Key, at time.Time) error
	GiveUp(ctx context.Context, k dmModel.Key) error
}

type botI interface {
	Enabled() bool
	SendMessage(ctx context.Context, chatId int64, text string) error
}
