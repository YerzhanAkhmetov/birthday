package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/template"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Template struct {
	proto.UnsafeTemplateServer
	usecase *usecase.Usecase
}

func NewTemplate(uc *usecase.Usecase) *Template {
	return &Template{usecase: uc}
}

func (h *Template) List(ctx context.Context, req *proto.TemplateListReq) (*proto.TemplateListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeTemplateListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.TemplateListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeTemplateMain),
	}, nil
}

func (h *Template) Get(ctx context.Context, req *proto.TemplateGetReq) (*proto.TemplateMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodeTemplateMain(item, 0), nil
}

func (h *Template) Create(ctx context.Context, req *proto.TemplateCreateReq) (*proto.TemplateCreateRep, error) {
	newId, err := h.usecase.Create(ctx, dto.DecodeTemplateCreateReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.TemplateCreateRep{Id: newId}, nil
}

func (h *Template) Update(ctx context.Context, req *proto.TemplateUpdateReq) (*emptypb.Empty, error) {
	if err := h.usecase.Update(ctx, req.GetId(), dto.DecodeTemplateUpdateReq(req)); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Template) Delete(ctx context.Context, req *proto.TemplateGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
