package model

import "github.com/shopspring/decimal"

// Variant represents a product variant.
type Variant struct {
	ID        uint
	ProductID uint
	Name      string
	SKU       string
	Price     *decimal.Decimal
}
