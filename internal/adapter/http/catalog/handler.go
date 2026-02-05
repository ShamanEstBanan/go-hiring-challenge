package cataloghttp

import (
	"errors"
	"net/http"
	"strconv"

	httpapi "github.com/mytheresa/go-hiring-challenge/internal/adapter/http"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/mytheresa/go-hiring-challenge/internal/usecase/catalog"
	"github.com/shopspring/decimal"
)

type ListResponse struct {
	Products []Product `json:"products"`
	Total    int64     `json:"total"`
}

type Product struct {
	Code     string   `json:"code"`
	Price    float64  `json:"price"`
	Category Category `json:"category"`
}

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Variant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type DetailResponse struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category Category  `json:"category"`
	Variants []Variant `json:"variants"`
}

type Handler struct {
	service catalog.Service
}

func NewHandler(service catalog.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	opts, err := parseListOptions(r)
	if err != nil {
		httpapi.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.service.List(r.Context(), opts)
	if err != nil {
		httpapi.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := make([]Product, len(res.Products))
	for i, p := range res.Products {
		products[i] = Product{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: Category{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
	}

	httpapi.OKResponse(w, ListResponse{
		Products: products,
		Total:    res.Total,
	})
}

func (h *Handler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		httpapi.ErrorResponse(w, http.StatusBadRequest, "code is required")
		return
	}

	product, err := h.service.GetByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpapi.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		httpapi.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	variants := make([]Variant, len(product.Variants))
	for i, v := range product.Variants {
		price := product.Price
		if v.Price != nil {
			price = *v.Price
		}
		variants[i] = Variant{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price.InexactFloat64(),
		}
	}

	httpapi.OKResponse(w, DetailResponse{
		Code:  product.Code,
		Price: product.Price.InexactFloat64(),
		Category: Category{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	})
}

func parseListOptions(r *http.Request) (model.ProductListOptions, error) {
	query := r.URL.Query()

	offset := 0
	if raw := query.Get("offset"); raw != "" {
		val, err := strconv.Atoi(raw)
		if err != nil || val < 0 {
			return model.ProductListOptions{}, errInvalidParam("offset")
		}
		offset = val
	}

	limit := 10
	if raw := query.Get("limit"); raw != "" {
		val, err := strconv.Atoi(raw)
		if err != nil || val < 1 || val > 100 {
			return model.ProductListOptions{}, errInvalidParam("limit")
		}
		limit = val
	}

	var priceLessThan *decimal.Decimal
	if raw := query.Get("price_less_than"); raw != "" {
		val, err := decimal.NewFromString(raw)
		if err != nil {
			return model.ProductListOptions{}, errInvalidParam("price_less_than")
		}
		priceLessThan = &val
	}

	return model.ProductListOptions{
		Offset:        offset,
		Limit:         limit,
		CategoryCode:  query.Get("category"),
		PriceLessThan: priceLessThan,
	}, nil
}

type invalidParamError struct {
	param string
}

func (e invalidParamError) Error() string {
	return "invalid " + e.param
}

func errInvalidParam(param string) error {
	return invalidParamError{param: param}
}
