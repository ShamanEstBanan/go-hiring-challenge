package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/repository"
)

type Service interface {
	List(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error)
	GetByCode(ctx context.Context, code string) (*model.Product, error)
}

type service struct {
	products repository.ProductsRepository
}

func NewService(products repository.ProductsRepository) Service {
	return &service{products: products}
}

func (s *service) List(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
	return s.products.ListProducts(ctx, opts)
}

func (s *service) GetByCode(ctx context.Context, code string) (*model.Product, error) {
	return s.products.GetByCode(ctx, code)
}
