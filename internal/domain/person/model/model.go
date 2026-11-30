package model

import (
	"time"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// LinkKinds — виды связи «Сабит — сын Нуржамал» (раунд 5 п.3). Тот же список — CHECK в миграции.
var LinkKinds = []string{"сын", "дочь", "муж", "жена", "брат", "сестра", "мать", "отец", "внук", "внучка", "племянник", "племянница"}

// Main — общий родственник
type Main struct {
	Id             int64
	LastName       string
	FirstName      string
	MiddleName     string
	BirthDate      time.Time
	BirthYearKnown bool
	LinkKind       string // пусто — связи нет
	LinkPersonId   int64  // 0 — связи нет
	FamilyIds      []int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Edit struct {
	LastName       *string
	FirstName      *string
	MiddleName     *string
	BirthDate      *time.Time
	BirthYearKnown *bool
	LinkKind       *string
	LinkPersonId   *int64
	FamilyIds      *[]int64 // nil — не менять семьи
	UpdatedAt      *time.Time
}

type ListReq struct {
	commonModel.ListParams

	Q        *string // поиск по ФИО
	FamilyId *int64
	Ids      *[]int64
}
