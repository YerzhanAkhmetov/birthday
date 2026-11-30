package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/template/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodeTemplateMain(v *model.Main, _ int) *proto.TemplateMain {
	if v == nil {
		return nil
	}
	return &proto.TemplateMain{
		Id:        v.Id,
		Name:      v.Name,
		Kind:      v.Kind,
		Text:      v.Text,
		CreatedAt: timestamppb.New(v.CreatedAt),
		UpdatedAt: timestamppb.New(v.UpdatedAt),
	}
}

func DecodeTemplateListReq(v *proto.TemplateListReq) *model.ListReq {
	return &model.ListReq{
		ListParams: DecodeListParams(v.GetListParams()),
		Kind:       v.Kind,
	}
}

func DecodeTemplateCreateReq(v *proto.TemplateCreateReq) *model.Edit {
	return &model.Edit{
		Name: new(v.GetName()),
		Kind: new(v.GetKind()),
		Text: new(v.GetText()),
	}
}

func DecodeTemplateUpdateReq(v *proto.TemplateUpdateReq) *model.Edit {
	return &model.Edit{
		Name: v.Name,
		Text: v.Text,
	}
}
