package borm

import (
	"context"
	"maps"
	"reflect"
	"slices"
)

func ModelOf[T any](mod *T) *Model[T] {
	return &Model[T]{mod}
}

type Model[T any] struct {
	mod *T
}

func (m *Model[T]) Create(ctx context.Context, attrs ...Attribute) error {
	if len(attrs) > 0 {
		el := reflect.ValueOf(m.mod).Elem()
		table := DBFromContext(ctx).Dialect().Tables().Get(el.Type())

		for _, attr := range attrs {
			for k, v := range attr {
				f, err := table.Field(k)
				if err != nil {
					return err
				}

				el.FieldByName(f.GoName).Set(reflect.ValueOf(v))
			}
		}
	}

	_, err := DBFromContext(ctx).NewInsert().Model(m.mod).Exec(ctx)
	return err
}

func (m *Model[T]) Update(ctx context.Context, attrs ...Attribute) error {
	cols := map[string]any{}

	if len(attrs) > 0 {
		el := reflect.ValueOf(m.mod).Elem()
		table := DBFromContext(ctx).Dialect().Tables().Get(el.Type())

		for _, attr := range attrs {
			for k, v := range attr {
				f, err := table.Field(k)
				if err != nil {
					return err
				}

				cols[k] = nil
				el.FieldByName(f.GoName).Set(reflect.ValueOf(v))
			}
		}
	}

	_, err := DBFromContext(ctx).NewUpdate().Model(m.mod).WherePK().
		Column(slices.Collect(maps.Keys(cols))...).
		Exec(ctx)
	return err
}

func (m *Model[T]) Delete(ctx context.Context) error {
	_, err := DBFromContext(ctx).NewDelete().Model(m.mod).WherePK().Exec(ctx)
	return err
}
