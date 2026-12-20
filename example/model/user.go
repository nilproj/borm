package model

import (
	"github.com/nilproj/borm"
)

var MUser = borm.ModelFor[User]()

type User struct {
	ID   int64 `bun:",pk,autoincrement"`
	Name string
	Age  int
}
