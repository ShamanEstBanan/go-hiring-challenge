package postgres

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"gorm.io/gorm"
)

type CategoriesRepository struct {
	db *gorm.DB
}

func NewCategoriesRepository(db *gorm.DB) *CategoriesRepository {
	return &CategoriesRepository{db: db}
}

func (r *CategoriesRepository) List(ctx context.Context) ([]model.Category, error) {
	var categories []Category
	if err := r.db.WithContext(ctx).Order("id").Find(&categories).Error; err != nil {
		return nil, err
	}

	result := make([]model.Category, len(categories))
	for i, c := range categories {
		result[i] = toDomainCategory(c)
	}
	return result, nil
}

func (r *CategoriesRepository) Create(ctx context.Context, category model.Category) (*model.Category, error) {
	record := Category{
		Code: category.Code,
		Name: category.Name,
	}
	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return nil, err
	}
	created := toDomainCategory(record)
	return &created, nil
}
