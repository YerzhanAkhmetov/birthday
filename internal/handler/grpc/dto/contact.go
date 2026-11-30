package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/contact/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodeContactMain(v *model.Main, _ int) *proto.ContactMain {
	if v == nil {
		return nil
	}
	return &proto.ContactMain{
		Id:             v.Id,
		Kind:           v.Kind,
		LastName:       v.LastName,
		FirstName:      v.FirstName,
		MiddleName:     v.MiddleName,
		BirthDate:      encodeDate(v.BirthDate),
		BirthYearKnown: v.BirthYearKnown,
		Note:           v.Note,
		CreatedAt:      timestamppb.New(v.CreatedAt),
		UpdatedAt:      timestamppb.New(v.UpdatedAt),
	}
}

// DecodeContactListReq — владельца здесь нет: его ставит usecase из сессии.
func DecodeContactListReq(v *proto.ContactListReq) *model.ListReq {
	return &model.ListReq{
		ListParams: DecodeListParams(v.GetListParams()),
		Kind:       v.Kind,
		Q:          v.Q,
	}
}

func DecodeContactCreateReq(v *proto.ContactCreateReq) (*model.Edit, error) {
	birthDate, err := decodeDate("birth_date", v.GetBirthDate())
	if err != nil {
		return nil, err
	}
	yearKnown := true
	if v.BirthYearKnown != nil {
		yearKnown = *v.BirthYearKnown
	}
	return &model.Edit{
		Kind:           new(v.GetKind()),
		LastName:       new(v.GetLastName()),
		FirstName:      new(v.GetFirstName()),
		MiddleName:     new(v.GetMiddleName()),
		BirthDate:      new(birthDate),
		BirthYearKnown: &yearKnown,
		Note:           new(v.GetNote()),
	}, nil
}

func DecodeContactUpdateReq(v *proto.ContactUpdateReq) (*model.Edit, error) {
	e := &model.Edit{
		Kind:           v.Kind,
		LastName:       v.LastName,
		FirstName:      v.FirstName,
		MiddleName:     v.MiddleName,
		BirthYearKnown: v.BirthYearKnown,
		Note:           v.Note,
	}
	if v.BirthDate != nil {
		birthDate, err := decodeDate("birth_date", *v.BirthDate)
		if err != nil {
			return nil, err
		}
		e.BirthDate = new(birthDate)
	}
	return e, nil
}
