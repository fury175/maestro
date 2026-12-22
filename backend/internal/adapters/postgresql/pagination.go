package pgdb

import (
	"context"
	"net/url"

	"github.com/booscaaa/go-paginate/v4/paginate"
	"github.com/jackc/pgx/v5"
)

// PageQuery carries the client's already-whitelisted query values for a
type PageQuery struct {
	Cursor       string
	Limit        int
	Sort         []string
	Search       string
	SearchFields []string
}

// ListPage runs b as a cursor-paginated query, mapping rows into T by column
func ListPage[T any](ctx context.Context, db *PgxDB, b *paginate.PaginatorBuilder, q PageQuery, baseURL *url.URL) (paginate.CursorPage[T], error) {
	params := &paginate.PaginationParams{
		Page:         1,
		Limit:        q.Limit,
		Cursor:       q.Cursor,
		Sort:         q.Sort,
		Search:       q.Search,
		SearchFields: q.SearchFields,
	}

	b.FromStruct(params).WithoutOffset().Limit(q.Limit + 1)

	query, queryArgs, err := b.BuildSQL()
	if err != nil {
		return paginate.CursorPage[T]{}, err
	}

	rows, err := db.Query(ctx, query, queryArgs...)
	if err != nil {
		return paginate.CursorPage[T]{}, err
	}
	defer rows.Close()

	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return paginate.CursorPage[T]{}, err
	}

	return paginate.NewCursorPage(items, params, baseURL), nil
}
