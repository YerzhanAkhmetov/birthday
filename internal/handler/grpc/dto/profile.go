package dto

import (
	personModel "github.com/YerzhanAkhmetov/birthday/internal/domain/person/model"
	userModel "github.com/YerzhanAkhmetov/birthday/internal/domain/user/model"
	"github.com/YerzhanAkhmetov/birthday/internal/usecase/profile"
	proto "github.com/YerzhanAkhmetov/birthday/pkg/proto/birthday_v1"
)

func DecodeProfileUpdateReq(v *proto.ProfileUpdateReq) (*profile.Edit, error) {
	e := &profile.Edit{
		User: userModel.Edit{
			DisplayName:  v.DisplayName,
			Phone:        v.Phone,
			Email:        v.Email,
			DmTime:       v.DmTime,
			DmDaysBefore: v.DmDaysBefore,
			DmFriends:    v.DmFriends,
			DmColleagues: v.DmColleagues,
			DmRelatives:  v.DmRelatives,
		},
	}
	if p := v.GetPerson(); p != nil {
		pe := &personModel.Edit{
			LastName:       p.LastName,
			FirstName:      p.FirstName,
			MiddleName:     p.MiddleName,
			BirthYearKnown: p.BirthYearKnown,
		}
		if p.BirthDate != nil {
			d, err := decodeDate("birth_date", *p.BirthDate)
			if err != nil {
				return nil, err
			}
			pe.BirthDate = new(d)
		}
		e.Person = pe
	}
	return e, nil
}
