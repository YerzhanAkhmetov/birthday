package grpc

import (
	"context"

	"github.com/samber/lo"

	"github.com/YerzhanAkhmetov/birthday/internal/handler/grpc/dto"
	usecase "github.com/YerzhanAkhmetov/birthday/internal/usecase/audit"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

type Audit struct {
	proto.UnsafeAuditServer
	usecase *usecase.Usecase
}

func NewAudit(uc *usecase.Usecase) *Audit {
	return &Audit{usecase: uc}
}

func (h *Audit) List(ctx context.Context, req *proto.AuditListReq) (*proto.AuditListRep, error) {
	items, tCount, err := h.usecase.List(ctx, dto.DecodeAuditListReq(req))
	if err != nil {
		return nil, err
	}
	return &proto.AuditListRep{
		PaginationInfo: dto.EncodePagination(req.GetListParams(), tCount),
		Results:        lo.Map(items, dto.EncodeAuditMain),
	}, nil
}
