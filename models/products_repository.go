package models

import (
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts() ([]Product, error) {
	var products []Product
	if err := r.db.Preload("Variants").Preload("Category").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

type ProductFilters struct {
	CategoryCode  *string
	PriceLessThan *float64
}

type PaginationParams struct {
	Offset int
	Limit  int
}

type PaginatedProducts struct {
	Products []Product
	Total    int64
}

func (r *ProductsRepository) GetProductsWithPagination(params PaginationParams, filters ProductFilters) (*PaginatedProducts, error) {
	var products []Product
	var total int64

	query := r.db.Model(&Product{}).Preload("Variants").Preload("Category")

	if filters.CategoryCode != nil {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", *filters.CategoryCode)
	}
	if filters.PriceLessThan != nil {
		query = query.Where("products.price < ?", *filters.PriceLessThan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	if err := query.Offset(params.Offset).Limit(params.Limit).Find(&products).Error; err != nil {
		return nil, err
	}

	return &PaginatedProducts{
		Products: products,
		Total:    total,
	}, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	if err := r.db.Preload("Variants").Preload("Category").Where("code = ?", code).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}
