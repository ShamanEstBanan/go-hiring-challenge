package categories

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/repository"
)

type Service interface {
	List(ctx context.Context) ([]model.Category, error)
	Create(ctx context.Context, category model.Category) (*model.Category, error)
}

type service struct {
	categories repository.CategoriesRepository
}

func NewService(categories repository.CategoriesRepository) Service {
	return &service{categories: categories}
}

func (s *service) List(ctx context.Context) ([]model.Category, error) {
	return s.categories.List(ctx)
}

func (s *service) Create(ctx context.Context, category model.Category) (*model.Category, error) {
	return s.categories.Create(ctx, category)
}
