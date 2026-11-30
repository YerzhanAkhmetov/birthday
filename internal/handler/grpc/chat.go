package grpc

import (
	"context"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/chat"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Chat struct {
	proto.UnsafeChatServer
	usecase *usecase.Usecase
}

func NewChat(uc *usecase.Usecase) *Chat {
	return &Chat{usecase: uc}
}

func (h *Chat) List(ctx context.Context, req *proto.ChatListReq) (*proto.ChatListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeChatListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.ChatListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeChatMain),
	}, nil
}

func (h *Chat) Get(ctx context.Context, req *proto.ChatGetReq) (*proto.ChatMain, error) {
	item, err := h.usecase.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return dto.EncodeChatMain(item, 0), nil
}

func (h *Chat) Create(ctx context.Context, req *proto.ChatCreateReq) (*proto.ChatCreateRep, error) {
	newId, err := h.usecase.Create(ctx, dto.DecodeChatCreateReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.ChatCreateRep{Id: newId}, nil
}

func (h *Chat) Update(ctx context.Context, req *proto.ChatUpdateReq) (*emptypb.Empty, error) {
	if err := h.usecase.Update(ctx, req.GetId(), dto.DecodeChatUpdateReq(req)); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Chat) Delete(ctx context.Context, req *proto.ChatGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Chat) SetRecipients(ctx context.Context, req *proto.ChatSetRecipientsReq) (*emptypb.Empty, error) {
	if err := h.usecase.SetRecipients(ctx, req.GetId(), req.GetPersonIds()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *Chat) SendTest(ctx context.Context, req *proto.ChatGetReq) (*emptypb.Empty, error) {
	if err := h.usecase.SendTest(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
