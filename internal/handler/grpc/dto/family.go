package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/family/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodeFamilyMain(v *model.Main, _ int) *proto.FamilyMain {
	if v == nil {
		return nil
	}
	return &proto.FamilyMain{
		Id:        v.Id,
		Name:      v.Name,
		CreatedAt: timestamppb.New(v.CreatedAt),
	}
}

func DecodeFamilyListReq(v *proto.FamilyListReq) *model.ListReq {
	return &model.ListReq{ListParams: DecodeListParams(v.GetListParams())}
}

func DecodeFamilyCreateReq(v *proto.FamilyCreateReq) *model.Edit {
	return &model.Edit{Name: new(v.GetName())}
}
