package borm

import "context"

func ModelFor[T any]() GModel[T] {
	return GModel[T]{}
}

type GModel[T any] struct{}

func (g GModel[T]) Create(ctx context.Context, attrs ...Attribute) (*T, error) {
	m := g.new()
	err := m.Create(ctx, attrs...)
	return m.mod, err
}

func (g GModel[T]) new() *Model[T] {
	return &Model[T]{mod: new(T)}
}
