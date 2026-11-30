package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// Main — семья (группировка людей, решение 10)
type Main struct {
	Id        int64
	Name      string
	CreatedAt time.Time
}

type Edit struct {
	Name *string
}

type ListReq struct {
	commonModel.ListParams
}
