package model

import (
	"github.com/nilproj/borm"
)

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

var (
	MUser         = borm.ModelFor[User]()
	MUserFemale   = MUser.Where(borm.Attribute{"gender": GenderFemale})
	MUserFemaleUS = MUserFemale.Where(borm.Attribute{"country": "US"})
)

type User struct {
	ID      int64 `bun:",pk,autoincrement"`
	Name    string
	Age     int
	Gender  Gender
	Country string
}
