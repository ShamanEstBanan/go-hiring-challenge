package repository

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
)

type CategoriesRepository interface {
	List(ctx context.Context) ([]model.Category, error)
	Create(ctx context.Context, category model.Category) (*model.Category, error)
}
