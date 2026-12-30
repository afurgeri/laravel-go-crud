package crud

// Definition configures the CRUD operations for model T.
type Definition[T any] struct {
	Title   string
	Columns []Column
	Filters []Filter

	// DefaultOrder lists the ascending sort columns. End with a unique column
	// so that pagination has a deterministic order.
	DefaultOrder []string
}

// Column describes how a field is displayed in the listing.
type Column struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Format string `json:"format,omitempty"`
}

// Schema contains the display configuration sent to the frontend.
type Schema struct {
	Title   string         `json:"title"`
	Columns []Column       `json:"columns"`
	Filters []FilterSchema `json:"filters,omitempty"`
}

// FilterSchema describes a filter without exposing its database column.
type FilterSchema struct {
	Key      string         `json:"key"`
	Label    string         `json:"label,omitempty"`
	Kind     FilterKind     `json:"kind"`
	Operator FilterOperator `json:"operator"`
}

func (d Definition[T]) Schema() Schema {
	filters := make([]FilterSchema, 0, len(d.Filters))
	for _, filter := range d.Filters {
		filters = append(filters, FilterSchema{
			Key:      filter.Key,
			Label:    filter.Label,
			Kind:     filter.Kind,
			Operator: filter.Operator,
		})
	}
	return Schema{
		Title:   d.Title,
		Columns: d.Columns,
		Filters: filters,
	}
}
