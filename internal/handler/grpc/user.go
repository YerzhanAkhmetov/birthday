package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	avatarUsc "github.com/YerzhanAkhmetov/birthday/internal/usecase/avatar"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/user"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type User struct {
	proto.UnsafeUserServer
	usecase *usecase.Usecase
	avatars *avatarUsc.Usecase
}

func NewUser(uc *usecase.Usecase, avatars *avatarUsc.Usecase) *User {
	return &User{usecase: uc, avatars: avatars}
}

// Avatar — фото как есть (image/jpeg): шлюз отдаёт HttpBody без JSON-обёртки.
func (h *User) Avatar(ctx context.Context, req *proto.UserGetReq) (*httpbody.HttpBody, error) {
	data, err := h.avatars.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &httpbody.HttpBody{ContentType: "image/jpeg", Data: data}, nil
}

func (h *User) List(ctx context.Context, req *proto.UserListReq) (*proto.UserListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeUserListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.UserListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeUserMain),
	}, nil
}

func (h *User) Get(ctx context.Context, req *proto.UserGetReq) (*proto.UserMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodeUserMain(item, 0), nil
}

func (h *User) Create(ctx context.Context, req *proto.UserCreateReq) (*proto.UserCreateRep, error) {
	obj, pass := dto.DecodeUserCreateReq(req)
	newId, err := h.usecase.Create(ctx, obj, pass)
	if err != nil {
		return nil, err
	}
	return &proto.UserCreateRep{Id: newId}, nil
}

func (h *User) Update(ctx context.Context, req *proto.UserUpdateReq) (*emptypb.Empty, error) {
	obj, pass := dto.DecodeUserUpdateReq(req)
	if err := h.usecase.Update(ctx, req.GetId(), obj, pass); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *User) Delete(ctx context.Context, req *proto.UserGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *User) Unlock(ctx context.Context, req *proto.UserGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Unlock(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
