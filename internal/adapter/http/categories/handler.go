package categorieshttp

import (
	"encoding/json"
	"net/http"
	"strings"

	httpapi "github.com/mytheresa/go-hiring-challenge/internal/adapter/http"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/model"
	"github.com/mytheresa/go-hiring-challenge/internal/usecase/categories"
)

type Handler struct {
	service categories.Service
}

func NewHandler(service categories.Service) *Handler {
	return &Handler{service: service}
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ListResponse struct {
	Categories []CategoryResponse `json:"categories"`
}

func (h *Handler) HandleList(w http.ResponseWriter, r *http.Request) {
	categoriesList, err := h.service.List(r.Context())
	if err != nil {
		httpapi.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := make([]CategoryResponse, len(categoriesList))
	for i, c := range categoriesList {
		resp[i] = CategoryResponse{Code: c.Code, Name: c.Name}
	}

	httpapi.OKResponse(w, ListResponse{Categories: resp})
}

func (h *Handler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req CategoryResponse
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpapi.ErrorResponse(w, http.StatusBadRequest, "invalid json body")
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	if req.Code == "" || req.Name == "" {
		httpapi.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	created, err := h.service.Create(r.Context(), model.Category{
		Code: req.Code,
		Name: req.Name,
	})
	if err != nil {
		httpapi.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpapi.OKResponse(w, CategoryResponse{
		Code: created.Code,
		Name: created.Name,
	})
}
