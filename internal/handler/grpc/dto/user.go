package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

// EncodeAuthMe — botEnabled: настроен ли бот, twoFactorOn: работает ли 2FA админов
// (не свойства пользователя, но нужны фронту вместе с «кто я»).
func EncodeAuthMe(v *model.Main, botEnabled, twoFactorOn bool) *proto.AuthMe {
	if v == nil {
		return nil
	}
	return &proto.AuthMe{
		Id:                 v.Id,
		DisplayName:        v.DisplayName,
		Login:              v.Login,
		Role:               v.Role,
		MustChangePassword: v.MustChangePassword,
		PersonId:           v.PersonId,
		Phone:              v.Phone,
		Email:              v.Email,
		TgLinked:           v.TgLinked,
		CreatedAt:          timestamppb.New(v.CreatedAt),
		DmTime:             v.DmTime,
		DmDaysBefore:       v.DmDaysBefore,
		DmFriends:          v.DmFriends,
		DmColleagues:       v.DmColleagues,
		DmRelatives:        v.DmRelatives,
		AvatarVersion:      v.AvatarVersion,
		BotEnabled:         botEnabled,
		TgBlocked:          v.TgBlocked,
		TwoFactorOn:        twoFactorOn,
	}
}

func EncodeUserMain(v *model.Main, _ int) *proto.UserMain {
	if v == nil {
		return nil
	}
	return &proto.UserMain{
		Id:                 v.Id,
		DisplayName:        v.DisplayName,
		Login:              v.Login,
		Role:               v.Role,
		Active:             v.Active,
		MustChangePassword: v.MustChangePassword,
		PersonId:           v.PersonId,
		Phone:              v.Phone,
		Email:              v.Email,
		TgLinked:           v.TgLinked,
		CreatedAt:          timestamppb.New(v.CreatedAt),
		UpdatedAt:          timestamppb.New(v.UpdatedAt),
		AvatarVersion:      v.AvatarVersion,
	}
}

func DecodeUserListReq(v *proto.UserListReq) *model.ListReq {
	return &model.ListReq{
		ListParams: DecodeListParams(v.GetListParams()),
		Q:          v.Q,
		Role:       v.Role,
	}
}

func DecodeUserCreateReq(v *proto.UserCreateReq) (*model.Edit, string) {
	return &model.Edit{
		DisplayName: new(v.GetDisplayName()),
		Login:       new(v.GetLogin()),
		Role:        new(v.GetRole()),
		Active:      v.Active,
		PersonId:    new(v.GetPersonId()),
		Phone:       new(v.GetPhone()),
		Email:       new(v.GetEmail()),
	}, v.GetPassword()
}

func DecodeUserUpdateReq(v *proto.UserUpdateReq) (*model.Edit, string) {
	return &model.Edit{
		DisplayName: v.DisplayName,
		Login:       v.Login,
		Role:        v.Role,
		Active:      v.Active,
		PersonId:    v.PersonId,
		Phone:       v.Phone,
		Email:       v.Email,
	}, v.GetPassword()
}
