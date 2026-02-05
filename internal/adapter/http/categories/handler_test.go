package categorieshttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/stretchr/testify/assert"
)

type mockCategoriesService struct {
	listFn   func(ctx context.Context) ([]model.Category, error)
	createFn func(ctx context.Context, category model.Category) (*model.Category, error)
}

func (m mockCategoriesService) List(ctx context.Context) ([]model.Category, error) {
	return m.listFn(ctx)
}

func (m mockCategoriesService) Create(ctx context.Context, category model.Category) (*model.Category, error) {
	return m.createFn(ctx, category)
}

func TestCategoriesHandleList(t *testing.T) {
	service := mockCategoriesService{
		listFn: func(ctx context.Context) ([]model.Category, error) {
			return []model.Category{
				{Code: "CLOTHING", Name: "Clothing"},
				{Code: "SHOES", Name: "Shoes"},
			}, nil
		},
	}

	handler := NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec := httptest.NewRecorder()
	handler.HandleList(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body ListResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Len(t, body.Categories, 2)
	assert.Equal(t, "CLOTHING", body.Categories[0].Code)
}

func TestCategoriesHandleCreate(t *testing.T) {
	service := mockCategoriesService{
		createFn: func(ctx context.Context, category model.Category) (*model.Category, error) {
			assert.Equal(t, "ACCESSORIES", category.Code)
			assert.Equal(t, "Accessories", category.Name)
			return &category, nil
		},
	}

	handler := NewHandler(service)
	payload := []byte(`{"code":"ACCESSORIES","name":"Accessories"}`)
	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(payload))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var body CategoryResponse
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.Equal(t, "ACCESSORIES", body.Code)
	assert.Equal(t, "Accessories", body.Name)
}
