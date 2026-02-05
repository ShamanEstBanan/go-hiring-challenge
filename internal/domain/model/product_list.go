package model

import "github.com/shopspring/decimal"

type ProductListOptions struct {
	Offset        int
	Limit         int
	CategoryCode  string
	PriceLessThan *decimal.Decimal
}

type ProductListResult struct {
	Products []Product
	Total    int64
}
