package postgres

import "github.com/mytheresa/go-hiring-challenge/internal/domain/model"

func toDomainCategory(c Category) model.Category {
	return model.Category{
		ID:   c.ID,
		Code: c.Code,
		Name: c.Name,
	}
}

func toDomainVariant(v Variant) model.Variant {
	return model.Variant{
		ID:        v.ID,
		ProductID: v.ProductID,
		Name:      v.Name,
		SKU:       v.SKU,
		Price:     v.Price,
	}
}

func toDomainProduct(p Product) model.Product {
	var variants []model.Variant
	if len(p.Variants) > 0 {
		variants = make([]model.Variant, len(p.Variants))
		for i, v := range p.Variants {
			variants[i] = toDomainVariant(v)
		}
	}

	return model.Product{
		ID:         p.ID,
		Code:       p.Code,
		Price:      p.Price,
		CategoryID: p.CategoryID,
		Category:   toDomainCategory(p.Category),
		Variants:   variants,
	}
}
