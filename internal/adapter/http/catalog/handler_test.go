package cataloghttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type mockCatalogService struct {
	listFn func(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error)
	getFn  func(ctx context.Context, code string) (*model.Product, error)
}

func (m mockCatalogService) List(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
	return m.listFn(ctx, opts)
}

func (m mockCatalogService) GetByCode(ctx context.Context, code string) (*model.Product, error) {
	return m.getFn(ctx, code)
}

func TestCatalogHandleGet_Defaults(t *testing.T) {
	service := mockCatalogService{
		listFn: func(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
			assert.Equal(t, 0, opts.Offset)
			assert.Equal(t, 10, opts.Limit)
			assert.Empty(t, opts.CategoryCode)
			assert.Nil(t, opts.PriceLessThan)

			return model.ProductListResult{
				Products: []model.Product{
					{
						Code:  "PROD001",
						Price: decimal.NewFromFloat(10.99),
						Category: model.Category{
							Code: "CLOTHING",
							Name: "Clothing",
						},
					},
				},
				Total: 8,
			}, nil
		},
	}

	handler := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	rec := httptest.NewRecorder()
	handler.HandleGet(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body ListResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, int64(8), body.Total)
	assert.Len(t, body.Products, 1)
	assert.Equal(t, "PROD001", body.Products[0].Code)
	assert.Equal(t, "CLOTHING", body.Products[0].Category.Code)
}

func TestCatalogHandleGet_PaginationAndFilters(t *testing.T) {
	service := mockCatalogService{
		listFn: func(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
			assert.Equal(t, 2, opts.Offset)
			assert.Equal(t, 5, opts.Limit)
			assert.Equal(t, "CLOTHING", opts.CategoryCode)
			if assert.NotNil(t, opts.PriceLessThan) {
				assert.True(t, opts.PriceLessThan.Equal(decimal.RequireFromString("20.00")))
			}
			return model.ProductListResult{}, nil
		},
	}

	handler := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/catalog?offset=2&limit=5&category=CLOTHING&price_less_than=20.00", nil)
	rec := httptest.NewRecorder()
	handler.HandleGet(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestCatalogHandleGet_InvalidLimit(t *testing.T) {
	handler := NewHandler(mockCatalogService{
		listFn: func(ctx context.Context, opts model.ProductListOptions) (model.ProductListResult, error) {
			return model.ProductListResult{}, errors.New("should not be called")
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil)
	rec := httptest.NewRecorder()
	handler.HandleGet(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCatalogHandleGetByCode(t *testing.T) {
	variantPrice := decimal.RequireFromString("11.99")
	service := mockCatalogService{
		getFn: func(ctx context.Context, code string) (*model.Product, error) {
			return &model.Product{
				Code:  "PROD001",
				Price: decimal.RequireFromString("10.99"),
				Category: model.Category{
					Code: "CLOTHING",
					Name: "Clothing",
				},
				Variants: []model.Variant{
					{Name: "Variant A", SKU: "SKU001A", Price: &variantPrice},
					{Name: "Variant B", SKU: "SKU001B", Price: nil},
				},
			}, nil
		},
	}

	handler := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	rec := httptest.NewRecorder()

	handler.HandleGetByCode(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var body DetailResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, "PROD001", body.Code)
	assert.Len(t, body.Variants, 2)
	assert.Equal(t, 11.99, body.Variants[0].Price)
	assert.Equal(t, 10.99, body.Variants[1].Price)
}

func TestCatalogHandleGetByCode_NotFound(t *testing.T) {
	service := mockCatalogService{
		getFn: func(ctx context.Context, code string) (*model.Product, error) {
			return nil, domain.ErrNotFound
		},
	}

	handler := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD404", nil)
	req.SetPathValue("code", "PROD404")
	rec := httptest.NewRecorder()

	handler.HandleGetByCode(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
