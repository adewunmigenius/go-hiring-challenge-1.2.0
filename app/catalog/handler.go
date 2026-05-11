package catalog

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/app/category"
	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

type CatalogResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
}

type ProductResponse struct {
	Code     string                    `json:"code"`
	Price    float64                   `json:"price"`
	Category category.CategoryResponse `json:"category"`
}

type ProductDetailsResponse struct {
	Code     string                    `json:"code"`
	Price    float64                   `json:"price"`
	Category category.CategoryResponse `json:"category"`
	Variants []VariantResponse         `json:"variants"`
}

type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type CatalogHandler struct {
	repo *models.ProductsRepository
}

func NewCatalogHandler(r *models.ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset := 0
	limit := 10

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed >= 1 && parsed <= 100 {
			limit = parsed
		}
	}

	var filters models.ProductFilters
	if category := r.URL.Query().Get("category"); category != "" {
		filters.CategoryCode = &category
	}
	if priceStr := r.URL.Query().Get("price_less_than"); priceStr != "" {
		if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
			filters.PriceLessThan = &price
		}
	}

	params := models.PaginationParams{
		Offset: offset,
		Limit:  limit,
	}

	result, err := h.repo.GetProductsWithPagination(params, filters)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := make([]ProductResponse, len(result.Products))
	for i, p := range result.Products {
		products[i] = ProductResponse{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: category.CategoryResponse{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
	}

	response := CatalogResponse{
		Products: products,
		Total:    result.Total,
	}

	api.OKResponse(w, response)
}

func (h *CatalogHandler) HandleGetProductDetails(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			api.ErrorResponse(w, http.StatusNotFound, "Product not found")
			return
		}

		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	variants := make([]VariantResponse, len(product.Variants))
	for i, v := range product.Variants {
		price := v.Price.InexactFloat64()
		if v.Price.IsZero() {
			price = product.Price.InexactFloat64()
		}

		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price,
		}
	}

	response := ProductDetailsResponse{
		Code:  product.Code,
		Price: product.Price.InexactFloat64(),
		Category: category.CategoryResponse{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	}

	api.OKResponse(w, response)
}
