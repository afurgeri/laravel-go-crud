package crud

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type FilterKind string

const (
	Integer FilterKind = "integer"
	Boolean FilterKind = "boolean"
	Text    FilterKind = "text"
	Date    FilterKind = "date"
)

type FilterOperator string

const (
	EQ  FilterOperator = "="
	NE  FilterOperator = "!="
	GT  FilterOperator = ">"
	GTE FilterOperator = ">="
	LT  FilterOperator = "<"
	LTE FilterOperator = "<="

	Contains   FilterOperator = "contains"
	StartsWith FilterOperator = "starts_with"
	In         FilterOperator = "in"
	Range      FilterOperator = "range"
)

// Filter maps a public input key to a comparison on a database column.
type Filter struct {
	Key      string
	Label    string
	Column   string
	Kind     FilterKind
	Operator FilterOperator
}

// FilterValues copies only the query parameters declared by the resource.
func (d Definition[T]) FilterValues(query url.Values) url.Values {
	values := make(url.Values)
	for _, filter := range d.Filters {
		keys := []string{filter.Key}
		if filter.Operator == Range {
			fromKey, toKey := filter.rangeKeys()
			keys = []string{fromKey, toKey}
		}
		for _, key := range keys {
			if submitted := query[key]; len(submitted) > 0 {
				values[key] = slices.Clone(submitted)
			}
		}
	}
	return values
}

func (f Filter) rangeKeys() (string, string) {
	return f.Key + "_from", f.Key + "_to"
}

var likeLiteral = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func applyFilter[T any](query *model.Builder[T], filter Filter, filters url.Values) (*model.Builder[T], error) {
	if filter.Operator == Range {
		return applyDateRange(query, filter, filters)
	}

	values := filters[filter.Key]
	if len(values) == 0 {
		return query, nil
	}
	if filter.Operator == In {
		operands := make([]any, 0, len(values))
		for _, value := range values {
			if value == "" {
				continue
			}
			operand, err := filter.parseValue(value)
			if err != nil {
				return nil, err
			}
			operands = append(operands, operand)
		}
		if len(operands) == 0 {
			return query, nil
		}
		return query.WhereIn(filter.Column, operands), nil
	}

	if len(values) != 1 {
		return nil, fmt.Errorf("operator %q expects a single value", filter.Operator)
	}
	if values[0] == "" {
		return query, nil
	}

	operator, operand, err := filter.comparison(values[0])
	if err != nil {
		return nil, err
	}
	return query.Where(filter.Column, operator, operand), nil
}

func applyDateRange[T any](query *model.Builder[T], filter Filter, filters url.Values) (*model.Builder[T], error) {
	if filter.Kind != Date {
		return nil, fmt.Errorf("operator %q requires a date filter", filter.Operator)
	}

	fromKey, toKey := filter.rangeKeys()
	if len(filters[fromKey]) > 1 || len(filters[toKey]) > 1 {
		return nil, fmt.Errorf("date range expects one value per bound")
	}
	from, to := filters.Get(fromKey), filters.Get(toKey)
	if from == "" && to == "" {
		return query, nil
	}
	if from == "" || to == "" {
		return nil, fmt.Errorf("date range requires both from and to")
	}

	start, err := date.Parse(from)
	if err != nil {
		return nil, fmt.Errorf("from: %w", err)
	}
	end, err := date.Parse(to)
	if err != nil {
		return nil, fmt.Errorf("to: %w", err)
	}
	if start.After(end) {
		return nil, fmt.Errorf("start date must be on or before the end date")
	}
	return query.WhereBetween(filter.Column, start, end), nil
}

func (f Filter) comparison(value string) (string, any, error) {
	switch f.Operator {
	case EQ, NE, GT, GTE, LT, LTE:
		parsed, err := f.parseValue(value)
		return string(f.Operator), parsed, err
	case Contains, StartsWith:
		if f.Kind != Text {
			return "", nil, fmt.Errorf("operator %q requires a text filter", f.Operator)
		}
		pattern := likeLiteral.Replace(value) + "%"
		if f.Operator == Contains {
			pattern = "%" + pattern
		}
		return "like", db.Raw("? escape '!'", pattern), nil
	default:
		return "", nil, fmt.Errorf("unsupported operator %q", f.Operator)
	}
}

func (f Filter) parseValue(value string) (any, error) {
	switch f.Kind {
	case Integer:
		return strconv.ParseInt(value, 10, 64)
	case Boolean:
		return strconv.ParseBool(value)
	case Text:
		return value, nil
	case Date:
		return date.Parse(value)
	default:
		return nil, fmt.Errorf("unsupported value type %q", f.Kind)
	}
}
