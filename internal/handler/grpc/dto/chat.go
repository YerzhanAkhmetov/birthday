package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/chat/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodeChatMain(v *model.Main, _ int) *proto.ChatMain {
	if v == nil {
		return nil
	}
	return &proto.ChatMain{
		Id:               v.Id,
		Name:             v.Name,
		Channel:          v.Channel,
		ExternalId:       v.ExternalId,
		NotifyTime:       v.NotifyTime,
		DaysBefore:       v.DaysBefore,
		TemplateDayId:    v.TemplateDayId,
		TemplateBeforeId: v.TemplateBeforeId,
		LastError:        v.LastError,
		LastErrorAt:      encodeTime(v.LastErrorAt),
		LastSentAt:       encodeTime(v.LastSentAt),
		RecipientIds:     v.RecipientIds,
		CreatedAt:        timestamppb.New(v.CreatedAt),
		UpdatedAt:        timestamppb.New(v.UpdatedAt),
	}
}

func DecodeChatListReq(v *proto.ChatListReq) *model.ListReq {
	return &model.ListReq{ListParams: DecodeListParams(v.GetListParams())}
}

func DecodeChatCreateReq(v *proto.ChatCreateReq) *model.Edit {
	e := &model.Edit{
		Name:             new(v.GetName()),
		ExternalId:       new(v.GetExternalId()),
		DaysBefore:       new(v.GetDaysBefore()),
		TemplateDayId:    new(v.GetTemplateDayId()),
		TemplateBeforeId: new(v.GetTemplateBeforeId()),
	}
	if v.GetNotifyTime() != "" { // не передали — 09:00 по умолчанию
		e.NotifyTime = new(v.GetNotifyTime())
	}
	return e
}

func DecodeChatUpdateReq(v *proto.ChatUpdateReq) *model.Edit {
	return &model.Edit{
		Name:             v.Name,
		ExternalId:       v.ExternalId,
		NotifyTime:       v.NotifyTime,
		DaysBefore:       v.DaysBefore,
		TemplateDayId:    v.TemplateDayId,
		TemplateBeforeId: v.TemplateBeforeId,
	}
}
