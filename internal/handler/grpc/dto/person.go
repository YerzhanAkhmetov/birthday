package dto

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func EncodePersonMain(v *model.Main, _ int) *proto.PersonMain {
	if v == nil {
		return nil
	}
	return &proto.PersonMain{
		Id:             v.Id,
		LastName:       v.LastName,
		FirstName:      v.FirstName,
		MiddleName:     v.MiddleName,
		BirthDate:      encodeDate(v.BirthDate),
		BirthYearKnown: v.BirthYearKnown,
		LinkKind:       v.LinkKind,
		LinkPersonId:   v.LinkPersonId,
		FamilyIds:      v.FamilyIds,
		CreatedAt:      timestamppb.New(v.CreatedAt),
		UpdatedAt:      timestamppb.New(v.UpdatedAt),
	}
}

func DecodePersonListReq(v *proto.PersonListReq) *model.ListReq {
	return &model.ListReq{
		ListParams: DecodeListParams(v.GetListParams()),
		Q:          v.Q,
		FamilyId:   v.FamilyId,
	}
}

func DecodePersonCreateReq(v *proto.PersonCreateReq) (*model.Edit, error) {
	birthDate, err := decodeDate("birth_date", v.GetBirthDate())
	if err != nil {
		return nil, err
	}
	return &model.Edit{
		LastName:       new(v.GetLastName()),
		FirstName:      new(v.GetFirstName()),
		MiddleName:     new(v.GetMiddleName()),
		BirthDate:      new(birthDate),
		BirthYearKnown: new(v.GetBirthYearKnown()),
		LinkKind:       new(v.GetLinkKind()),
		LinkPersonId:   new(v.GetLinkPersonId()),
		FamilyIds:      new(v.GetFamilyIds()),
	}, nil
}

func DecodePersonUpdateReq(v *proto.PersonUpdateReq) (*model.Edit, error) {
	e := &model.Edit{
		LastName:       v.LastName,
		FirstName:      v.FirstName,
		MiddleName:     v.MiddleName,
		BirthYearKnown: v.BirthYearKnown,
		LinkKind:       v.LinkKind,
		LinkPersonId:   v.LinkPersonId,
	}
	if v.BirthDate != nil {
		birthDate, err := decodeDate("birth_date", *v.BirthDate)
		if err != nil {
			return nil, err
		}
		e.BirthDate = new(birthDate)
	}
	if v.FamilyIds != nil {
		e.FamilyIds = new(v.FamilyIds.GetValues())
	}
	return e, nil
}
