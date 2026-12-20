package borm

import (
	"context"
	"reflect"
)

type Attribute map[string]any

func (attr Attribute) ApplyTo(ctx context.Context, mod any) error {
	el := reflect.ValueOf(mod).Elem()
	table := DBFromContext(ctx).Dialect().Tables().Get(el.Type())

	for k, v := range attr {
		f, err := table.Field(k)
		if err != nil {
			return err
		}

		el.FieldByName(f.GoName).Set(reflect.ValueOf(v))
	}

	return nil
}
