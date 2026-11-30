package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/family"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Family struct {
	proto.UnsafeFamilyServer
	usecase *usecase.Usecase
}

func NewFamily(uc *usecase.Usecase) *Family {
	return &Family{usecase: uc}
}

func (h *Family) List(ctx context.Context, req *proto.FamilyListReq) (*proto.FamilyListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeFamilyListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.FamilyListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeFamilyMain),
	}, nil
}

func (h *Family) Create(ctx context.Context, req *proto.FamilyCreateReq) (*proto.FamilyCreateRep, error) {
	newId, err := h.usecase.Create(ctx, dto.DecodeFamilyCreateReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.FamilyCreateRep{Id: newId}, nil
}

func (h *Family) Delete(ctx context.Context, req *proto.FamilyGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
