package borm

import "context"

func ModelFor[T any]() GModel[T] {
	return GModel[T]{}
}

type GModel[T any] struct {
	parent *GModel[T]

	whereAttrs []Attribute
}

func (g GModel[T]) Create(ctx context.Context, attrs ...Attribute) (*T, error) {
	m := g.new()
	allAttrs := append(g.allWhereAttrs(), attrs...)
	err := m.Create(ctx, allAttrs...)
	return m.mod, err
}

func (g GModel[T]) Where(attrs ...Attribute) GModel[T] {
	return GModel[T]{
		parent:     &g,
		whereAttrs: attrs,
	}
}

func (g GModel[T]) allWhereAttrs() []Attribute {
	if g.parent != nil {
		return append(g.parent.allWhereAttrs(), g.whereAttrs...)
	}
	return g.whereAttrs
}

func (g GModel[T]) new() *Model[T] {
	return &Model[T]{mod: new(T)}
}
