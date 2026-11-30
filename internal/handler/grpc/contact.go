package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/contact"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Contact struct {
	proto.UnsafeContactServer
	usecase *usecase.Usecase
}

func NewContact(uc *usecase.Usecase) *Contact {
	return &Contact{usecase: uc}
}

func (h *Contact) List(ctx context.Context, req *proto.ContactListReq) (*proto.ContactListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeContactListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.ContactListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeContactMain),
	}, nil
}

func (h *Contact) Get(ctx context.Context, req *proto.ContactGetReq) (*proto.ContactMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodeContactMain(item, 0), nil
}

func (h *Contact) Create(ctx context.Context, req *proto.ContactCreateReq) (*proto.ContactCreateRep, error) {
	obj, err := dto.DecodeContactCreateReq(req)
	if err != nil {
		return nil, err
	}
	id, err := h.usecase.Create(ctx, obj)
	if err != nil {
		return nil, err
	}
	return &proto.ContactCreateRep{Id: id}, nil
}

func (h *Contact) Update(ctx context.Context, req *proto.ContactUpdateReq) (*emptypb.Empty, error) {
	obj, err := dto.DecodeContactUpdateReq(req)
	if err != nil {
		return nil, err
	}
	if err = h.usecase.Update(ctx, req.GetId(), obj); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Contact) Delete(ctx context.Context, req *proto.ContactGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
