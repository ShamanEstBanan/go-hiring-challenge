package postgres

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{db: db}
}

func (r *ProductsRepository) ListProducts(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
	base := r.db.WithContext(ctx).Model(&Product{})
	if opts.CategoryCode != "" {
		base = base.Joins("Category").Where("categories.code = ?", opts.CategoryCode)
	}
	if opts.PriceLessThan != nil {
		base = base.Where("price < ?", *opts.PriceLessThan)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return model.ProductListResult{}, err
	}

	var products []Product
	if err := base.
		Preload("Category").
		Order("id").
		Offset(opts.Offset).
		Limit(opts.Limit).
		Find(&products).Error; err != nil {
		return model.ProductListResult{}, err
	}

	result := make([]model.Product, len(products))
	for i, p := range products {
		result[i] = toDomainProduct(p)
	}

	return model.ProductListResult{
		Products: result,
		Total:    total,
	}, nil
}

func (r *ProductsRepository) GetByCode(ctx context.Context, code string) (*model.Product, error) {
	var product Product
	if err := r.db.WithContext(ctx).
		Preload("Category").
		Preload("Variants").
		Where("code = ?", code).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	domainProduct := toDomainProduct(product)
	return &domainProduct, nil
}
