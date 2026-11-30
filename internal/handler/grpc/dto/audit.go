package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/audit/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodeAuditMain(v *model.Main, _ int) *proto.AuditMain {
	if v == nil {
		return nil
	}
	return &proto.AuditMain{
		Id:          v.Id,
		ActorUserId: v.ActorUserId,
		Action:      v.Action,
		TargetId:    v.TargetId,
		CreatedAt:   timestamppb.New(v.CreatedAt),
	}
}

func DecodeAuditListReq(v *proto.AuditListReq) *model.ListReq {
	return &model.ListReq{
		ListParams:  DecodeListParams(v.GetListParams()),
		ActorUserId: v.ActorUserId,
		Action:      v.Action,
	}
}
