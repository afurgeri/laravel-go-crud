package crud

import (
	"context"
	"errors"

	"go.laravel.com/model"
)

// MutationDefinition describes a form and maps validated input onto a model.
type MutationDefinition[T, Input any] struct {
	Fields []FormField
	Apply  func(record *T, input Input)
}

func Create[T, Input any](ctx context.Context, definition MutationDefinition[T, Input], input Input) (T, error) {
	var record T
	if definition.Apply == nil {
		return record, errors.New("crud: create requires a field mapping")
	}

	definition.Apply(&record, input)
	err := model.Create(ctx, &record)
	return record, err
}

// Update saves changes to an existing model.
func Update[T, Input any](ctx context.Context, definition MutationDefinition[T, Input], record *T, input Input) error {
	if record == nil {
		return errors.New("crud: update requires a record")
	}
	if definition.Apply == nil {
		return errors.New("crud: update requires a field mapping")
	}

	updated := *record
	definition.Apply(&updated, input)
	if err := model.Save(ctx, &updated); err != nil {
		return err
	}
	*record = updated
	return nil
}

// Delete removes an existing model.
func Delete[T any](ctx context.Context, record *T) error {
	if record == nil {
		return errors.New("crud: delete requires a record")
	}
	return model.Delete(ctx, record)
}
