package grpc

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/constant"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/auth"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

// Auth — токен уходит не в теле, а в metadata ответа; шлюз превращает его в HttpOnly-cookie
// и не пропускает этот заголовок к клиенту (internal/app/grpc_gateway.go).
type Auth struct {
	proto.UnsafeAuthServer
	usecase *usecase.Usecase
}

func NewAuth(uc *usecase.Usecase) *Auth {
	return &Auth{usecase: uc}
}

func (h *Auth) Login(ctx context.Context, req *proto.AuthLoginReq) (*proto.AuthMe, error) {
	res, err := h.usecase.Login(ctx, req.GetLogin(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	if res.TwoFactorId != "" {
		// cookie не ставим, пока админ не нажал «Это я»
		return &proto.AuthMe{TwoFactorId: res.TwoFactorId}, nil
	}
	if err = setSession(ctx, res.Token); err != nil {
		return nil, err
	}
	return h.me(res.User), nil
}

// TwoFactor — опрос 2FA: при ok ставим cookie входа и cookie устройства.
func (h *Auth) TwoFactor(ctx context.Context, req *proto.AuthTwoFactorReq) (*proto.AuthTwoFactorRep, error) {
	res, err := h.usecase.TwoFactor(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	rep := &proto.AuthTwoFactorRep{Status: res.Status}
	if res.Token == "" {
		return rep, nil
	}
	if err = grpc.SetHeader(ctx, metadata.Pairs(
		constant.MdSetSession, res.Token,
		constant.MdSetDevice, res.DeviceToken,
	)); err != nil {
		return nil, fmt.Errorf("grpc.SetHeader: %w", err)
	}
	rep.Me = h.me(res.User)
	return rep, nil
}

func (h *Auth) me(user *model.Main) *proto.AuthMe {
	return dto.EncodeAuthMe(user, h.usecase.BotEnabled(), h.usecase.TwoFactorOn())
}

func (h *Auth) Logout(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := clearSession(ctx); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Auth) LogoutAll(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := h.usecase.LogoutAll(ctx); err != nil {
		return nil, err
	}
	if err := clearSession(ctx); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Auth) Me(ctx context.Context, _ *emptypb.Empty) (*proto.AuthMe, error) {
	user, err := h.usecase.Me(ctx)
	if err != nil {
		return nil, err
	}
	return h.me(user), nil
}

func (h *Auth) ChangePassword(ctx context.Context, req *proto.AuthChangePasswordReq) (*emptypb.Empty, error) {
	tok, err := h.usecase.ChangePassword(ctx, req.GetCurrentPassword(), req.GetNewPassword())
	if err != nil {
		return nil, err
	}
	if err = setSession(ctx, tok); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// PasswordReset — «Забыли пароль?»: код в Telegram (только админу). Ответ всегда пустой.
func (h *Auth) PasswordReset(ctx context.Context, req *proto.AuthPasswordResetReq) (*emptypb.Empty, error) {
	if err := h.usecase.PasswordReset(ctx, req.GetLogin()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// PasswordResetConfirm — код + новый пароль. Cookie не ставим: дальше обычный вход.
func (h *Auth) PasswordResetConfirm(ctx context.Context, req *proto.AuthPasswordResetConfirmReq) (*emptypb.Empty, error) {
	if err := h.usecase.PasswordResetConfirm(ctx, req.GetLogin(), req.GetCode(), req.GetNewPassword()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func setSession(ctx context.Context, tok string) error {
	if err := grpc.SetHeader(ctx, metadata.Pairs(constant.MdSetSession, tok)); err != nil {
		return fmt.Errorf("grpc.SetHeader: %w", err)
	}
	return nil
}

func clearSession(ctx context.Context) error {
	if err := grpc.SetHeader(ctx, metadata.Pairs(constant.MdClearSession, "1")); err != nil {
		return fmt.Errorf("grpc.SetHeader: %w", err)
	}
	return nil
}
