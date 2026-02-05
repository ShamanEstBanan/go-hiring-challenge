package repository

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
)

type ProductsRepository interface {
	ListProducts(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error)
	GetByCode(ctx context.Context, code string) (*model.Product, error)
}
