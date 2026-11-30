package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	avatarUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/avatar"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/profile"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Profile struct {
	proto.UnsafeProfileServer
	usecase *usecase.Usecase
	avatars *avatarUsc.Usecase
	bot     botStatusI
}

// botStatusI — настроен ли бот и работает ли 2FA (ответ AuthMe; реализует usecase auth).
type botStatusI interface {
	BotEnabled() bool
	TwoFactorOn() bool
}

func NewProfile(uc *usecase.Usecase, avatars *avatarUsc.Usecase, bot botStatusI) *Profile {
	return &Profile{usecase: uc, avatars: avatars, bot: bot}
}

func (h *Profile) Update(ctx context.Context, req *proto.ProfileUpdateReq) (*proto.AuthMe, error) {
	e, err := dto.DecodeProfileUpdateReq(req)
	if err != nil {
		return nil, err
	}
	user, err := h.usecase.Update(ctx, e)
	if err != nil {
		return nil, err
	}
	return dto.EncodeAuthMe(user, h.bot.BotEnabled(), h.bot.TwoFactorOn()), nil
}

func (h *Profile) SetAvatar(ctx context.Context, req *proto.ProfileAvatarReq) (*proto.ProfileAvatarRep, error) {
	v, err := h.avatars.Set(ctx, req.GetData())
	if err != nil {
		return nil, err
	}
	return &proto.ProfileAvatarRep{AvatarVersion: v}, nil
}

func (h *Profile) DeleteAvatar(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := h.avatars.Delete(ctx); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Profile) TelegramLink(ctx context.Context, _ *emptypb.Empty) (*proto.ProfileTelegramLinkRep, error) {
	rep, err := h.usecase.TelegramLink(ctx)
	if err != nil {
		return nil, err
	}
	return &proto.ProfileTelegramLinkRep{Url: rep.Url, ExpiresAt: timestamppb.New(rep.ExpiresAt)}, nil
}

func (h *Profile) TelegramUnlink(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := h.usecase.TelegramUnlink(ctx); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
