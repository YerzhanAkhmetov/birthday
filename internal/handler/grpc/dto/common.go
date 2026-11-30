package dto

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
	"github.com/YerzhanAkhmetov/birthday/pkg/proto/common"
)

const dateLayout = "2006-01-02"

func DecodeListParams(v *common.ListParamsSt) commonModel.ListParams {
	if v == nil {
		return commonModel.ListParams{}
	}
	return commonModel.ListParams{
		Page:           v.Page,
		PageSize:       v.PageSize,
		WithTotalCount: v.WithTotalCount,
		OnlyCount:      v.OnlyCount,
		SortName:       v.SortName,
		Sort:           v.Sort,
	}
}

func EncodePagination(v *common.ListParamsSt, tCount int64) *common.PaginationInfoSt {
	return &common.PaginationInfoSt{
		Page:       v.GetPage(),
		PageSize:   v.GetPageSize(),
		TotalCount: tCount,
	}
}

// decodeDate — YYYY-MM-DD → дата; пусто → нулевая (usecase скажет «обязательно»), мусор → ошибка поля.
func decodeDate(field, s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, errs.Invalid("Неверная дата", map[string]string{field: util.FieldInvalid})
	}
	return t, nil
}

func encodeDate(t time.Time) string {
	return t.Format(dateLayout)
}

// encodeTime — нулевое время (не было события) → null в JSON
func encodeTime(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}
