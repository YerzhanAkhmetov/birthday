package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/person"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Person struct {
	proto.UnsafePersonServer
	usecase *usecase.Usecase
}

func NewPerson(uc *usecase.Usecase) *Person {
	return &Person{usecase: uc}
}

func (h *Person) List(ctx context.Context, req *proto.PersonListReq) (*proto.PersonListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodePersonListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.PersonListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodePersonMain),
	}, nil
}

func (h *Person) Get(ctx context.Context, req *proto.PersonGetReq) (*proto.PersonMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodePersonMain(item, 0), nil
}

func (h *Person) Create(ctx context.Context, req *proto.PersonCreateReq) (*proto.PersonCreateRep, error) {
	obj, err := dto.DecodePersonCreateReq(req)
	if err != nil {
		return nil, err
	}
	newId, err := h.usecase.Create(ctx, obj)
	if err != nil {
		return nil, err
	}
	return &proto.PersonCreateRep{Id: newId}, nil
}

func (h *Person) Update(ctx context.Context, req *proto.PersonUpdateReq) (*emptypb.Empty, error) {
	obj, err := dto.DecodePersonUpdateReq(req)
	if err != nil {
		return nil, err
	}
	if err = h.usecase.Update(ctx, req.GetId(), obj); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Person) Delete(ctx context.Context, req *proto.PersonGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
