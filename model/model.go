package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model // automatically creates ID as a pk and CreatedAt / UpdatedAt
	Name string
	Price uint
}
