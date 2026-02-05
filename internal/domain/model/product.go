package model

import "github.com/shopspring/decimal"

// Product represents a product in the catalog.
type Product struct {
	ID         uint
	Code       string
	Price      decimal.Decimal
	CategoryID uint
	Category   Category
	Variants   []Variant
}
