package crud

import (
	"context"
	"fmt"
	"net/url"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// ListOptions contains the page and filter values requested by the caller.
type ListOptions struct {
	Page    pagination.Page
	Filters url.Values
}

func List[T any](ctx context.Context, definition Definition[T], options ListOptions) (*pagination.Paginator[T], error) {
	query := model.Query[T]()
	for _, filter := range definition.Filters {
		filtered, err := applyFilter(query, filter, options.Filters)
		if err != nil {
			return nil, fmt.Errorf("filter %q: %w", filter.Key, err)
		}
		query = filtered
	}

	for _, column := range definition.DefaultOrder {
		query = query.OrderBy(column)
	}

	return query.Paginate(ctx, options.Page)
}
