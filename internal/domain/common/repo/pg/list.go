package common

import (
	"context"
	"fmt"
	"strings"

	"github.com/Masterminds/squirrel"

	commonModel "github.com/YerzhanAkhmetov/birthday/internal/domain/common/model"
)

// SortColumns — ORDER BY только по белому списку (решение 25): имя поля из запроса в SQL не попадает.
// allowed: внешнее имя → SQL-выражение. Префикс «-» → desc. Неизвестные поля пропускаются.
func SortColumns(allowed map[string]string, input []string) []string {
	result := make([]string, 0, len(input))
	for _, f := range input {
		desc := strings.HasPrefix(f, "-")
		col, ok := allowed[strings.TrimPrefix(f, "-")]
		if !ok || col == "" {
			continue
		}
		if desc {
			col += " desc"
		}
		result = append(result, col)
	}
	return result
}

// List — общая часть выборки списка (как в mobone): count при WithTotalCount/OnlyCount,
// пагинация (Page с 0, PageSize 0 = без лимита), сортировка (пусто → defaultSort).
// qb — запрос без колонок и ORDER BY; columns — колонки выборки; scan вызывается на каждую строку.
func (b *Base) List(
	ctx context.Context,
	qb squirrel.SelectBuilder,
	columns []string,
	pars commonModel.ListParams,
	allowedSort map[string]string,
	defaultSort []string,
	scan func(row RowScanner) error,
) (int64, error) {
	var totalCount int64

	if pars.WithTotalCount || pars.OnlyCount {
		sql, args, err := b.QB.Select("count(*)").FromSelect(qb.Columns("1"), "t").ToSql()
		if err != nil {
			return 0, fmt.Errorf("build count query: %w", err)
		}
		if err = b.DB(ctx).QueryRow(ctx, sql, args...).Scan(&totalCount); err != nil {
			return 0, fmt.Errorf("count query: %w", err)
		}
		if pars.OnlyCount {
			return totalCount, nil
		}
	}

	qb = qb.Columns(columns...)

	if pars.PageSize > 0 {
		qb = qb.Offset(uint64(pars.Page * pars.PageSize)).Limit(uint64(pars.PageSize))
	}

	sort := SortColumns(allowedSort, pars.Sort)
	if len(sort) == 0 {
		sort = defaultSort
	}
	qb = qb.OrderBy(sort...)

	sql, args, err := qb.ToSql()
	if err != nil {
		return 0, fmt.Errorf("build query: %w", err)
	}

	rows, err := b.DB(ctx).Query(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		if err = scan(rows); err != nil {
			return 0, fmt.Errorf("scan: %w", err)
		}
	}
	if err = rows.Err(); err != nil {
		return 0, fmt.Errorf("rows: %w", err)
	}

	return totalCount, nil
}

// RowScanner — то, что нужно scan-функции от строки результата.
type RowScanner interface {
	Scan(dest ...any) error
}

// LikePattern — «%текст%» для ILIKE с экранированием спецсимволов: пользователь ищет текст, а не шаблон.
func LikePattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}
