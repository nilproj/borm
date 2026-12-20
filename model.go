package borm

import "context"

func ModelOf[T any](mod *T) *Model[T] {
	return &Model[T]{mod}
}

type Model[T any] struct {
	mod *T
}

func (m *Model[T]) Create(ctx context.Context, attrs ...Attribute) error {
	for _, attr := range attrs {
		if err := attr.ApplyTo(ctx, m.mod); err != nil {
			return err
		}
	}

	_, err := DBFromContext(ctx).NewInsert().Model(m.mod).Exec(ctx)
	return err
}
