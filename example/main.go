package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nilproj/borm"
	"github.com/nilproj/borm/example/model"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
	"github.com/uptrace/bun/extra/bundebug"
)

func main() {
	sqldb, err := sql.Open(sqliteshim.ShimName, "file::memory:")
	if err != nil {
		panic(err)
	}

	db := bun.NewDB(sqldb, sqlitedialect.New()).
		WithQueryHook(bundebug.NewQueryHook(bundebug.WithVerbose(true)))
	defer db.Close()

	ctx := borm.ContextWithDB(context.Background(), db)
	if err := db.ResetModel(ctx, (*model.User)(nil)); err != nil {
		panic(err)
	}

	usrJohn, err := model.MUser.Create(ctx, borm.Attribute{"name": "John", "age": 30})
	fmt.Printf("%#v, %v\n", usrJohn, err)

	err = borm.ModelOf(usrJohn).Update(ctx, borm.Attribute{"name": "John Doe"})
	fmt.Printf("%#v, %v\n", usrJohn, err)

	err = borm.ModelOf(usrJohn).Delete(ctx)
	fmt.Println(err)

	usrJane, err := model.MUserFemaleUS.Create(ctx, borm.Attribute{"name": "jane", "age": 20})
	fmt.Printf("%#v, %v\n", usrJane, err)
}
