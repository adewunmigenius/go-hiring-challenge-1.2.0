package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{})
	assert.NoError(t, err)

	t.Cleanup(func() {
		sqlDB.Close()
	})

	return gormDB, mock
}

func TestCatalogHandler_HandleGet(t *testing.T) {
	db, mock := setupTestDB(t)

	repo := models.NewProductsRepository(db)
	handler := NewCatalogHandler(repo)

	t.Run("successful catalog retrieval", func(t *testing.T) {
		mock.ExpectQuery(`SELECT count\(\*\) FROM "products"`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

		mock.ExpectQuery(`SELECT .* FROM "products"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
				AddRow(1, "PROD001", decimal.NewFromFloat(10.99), 1).
				AddRow(2, "PROD002", decimal.NewFromFloat(12.49), 2))

		mock.ExpectQuery(`SELECT .* FROM "categories"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "name"}).
				AddRow(1, "clothing", "Clothing").
				AddRow(2, "shoes", "Shoes"))

		mock.ExpectQuery(`SELECT .* FROM "product_variants"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"}))

		req := httptest.NewRequest("GET", "/catalog", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response CatalogResponse
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Products, 2)
		assert.Equal(t, int64(2), response.Total)
		assert.Equal(t, "PROD001", response.Products[0].Code)
		assert.Equal(t, "clothing", response.Products[0].Category.Code)
	})

	t.Run("with pagination parameters", func(t *testing.T) {
		mock.ExpectQuery(`SELECT count\(\*\) FROM "products"`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		mock.ExpectQuery(`SELECT .* FROM "products"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
				AddRow(1, "PROD001", decimal.NewFromFloat(10.99), 1))

		mock.ExpectQuery(`SELECT .* FROM "categories"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "name"}).
				AddRow(1, "clothing", "Clothing"))

		mock.ExpectQuery(`SELECT .* FROM "product_variants"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"}))

		req := httptest.NewRequest("GET", "/catalog?offset=10&limit=5", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("with category filter", func(t *testing.T) {
		mock.ExpectQuery(`SELECT count\(\*\) FROM "products" JOIN categories ON products\.category_id = categories\.id WHERE categories\.code = \$1`).
			WithArgs("clothing").
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

		mock.ExpectQuery(`SELECT .* FROM "products" JOIN categories ON products\.category_id = categories\.id WHERE categories\.code = \$1.*`).
			WithArgs("clothing", 10).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
				AddRow(1, "PROD001", decimal.NewFromFloat(10.99), 1))

		mock.ExpectQuery(`SELECT .* FROM "categories"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "name"}).
				AddRow(1, "clothing", "Clothing"))

		mock.ExpectQuery(`SELECT .* FROM "product_variants"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"}))

		req := httptest.NewRequest("GET", "/catalog?category=clothing", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestCatalogHandler_HandleGetProductDetails(t *testing.T) {
	db, mock := setupTestDB(t)

	repo := models.NewProductsRepository(db)
	handler := NewCatalogHandler(repo)

	t.Run("successful product details retrieval", func(t *testing.T) {
		mock.ExpectQuery(`SELECT.*FROM "products".*`).
			WithArgs("PROD001", 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
				AddRow(1, "PROD001", decimal.NewFromFloat(10.99), 1))

		mock.ExpectQuery(`SELECT .* FROM "categories".*`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "name"}).
				AddRow(1, "clothing", "Clothing"))

		mock.ExpectQuery(`SELECT .* FROM "product_variants".*`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"}).
				AddRow(1, 1, "Variant A", "SKU001A", decimal.NewFromFloat(11.99)).
				AddRow(2, 1, "Variant B", "SKU001B", nil))

		mux := http.NewServeMux()
		mux.HandleFunc("GET /catalog/{code}", handler.HandleGetProductDetails)

		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response ProductDetailsResponse
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, "PROD001", response.Code)
		assert.Equal(t, "clothing", response.Category.Code)
		assert.Len(t, response.Variants, 2)
		assert.Equal(t, float64(11.99), response.Variants[0].Price) // explicit price
		assert.Equal(t, float64(10.99), response.Variants[1].Price) // inherited price
	})

	t.Run("product not found", func(t *testing.T) {
		mock.ExpectQuery(`SELECT.*FROM "products".*`).
			WithArgs("NONEXISTENT", 1).
			WillReturnError(gorm.ErrRecordNotFound)

		mux := http.NewServeMux()
		mux.HandleFunc("GET /catalog/{code}", handler.HandleGetProductDetails)

		req := httptest.NewRequest("GET", "/catalog/NONEXISTENT", nil)
		w := httptest.NewRecorder()

		mux.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("missing product code", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/catalog/", nil)
		w := httptest.NewRecorder()

		handler.HandleGetProductDetails(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
