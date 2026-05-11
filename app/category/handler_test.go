package category

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mytheresa/go-hiring-challenge/models"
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

func TestCategoriesHandler_HandleGet(t *testing.T) {
	db, mock := setupTestDB(t)

	repo := models.NewCategoriesRepository(db)
	handler := NewCategoriesHandler(repo)

	t.Run("successful categories retrieval", func(t *testing.T) {
		mock.ExpectQuery(`SELECT .* FROM "categories"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "code", "name"}).
				AddRow(1, "clothing", "Clothing").
				AddRow(2, "shoes", "Shoes").
				AddRow(3, "accessories", "Accessories"))

		req := httptest.NewRequest("GET", "/categories", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response CategoriesResponse
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Len(t, response.Categories, 3)
		assert.Equal(t, "clothing", response.Categories[0].Code)
		assert.Equal(t, "Clothing", response.Categories[0].Name)
	})
}

func TestCategoriesHandler_HandleCreate(t *testing.T) {
	db, mock := setupTestDB(t)

	repo := models.NewCategoriesRepository(db)
	handler := NewCategoriesHandler(repo)

	t.Run("successful category creation", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO "categories"`).
			WithArgs("electronics", "Electronics").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
		mock.ExpectCommit()

		reqBody := CreateCategoryRequest{
			Code: "electronics",
			Name: "Electronics",
		}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandleCreate(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response CategoryResponse
		err := json.NewDecoder(w.Body).Decode(&response)
		assert.NoError(t, err)
		assert.Equal(t, "electronics", response.Code)
		assert.Equal(t, "Electronics", response.Name)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/categories", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandleCreate(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing required fields", func(t *testing.T) {
		reqBody := CreateCategoryRequest{
			Code: "",
			Name: "Test",
		}
		body, _ := json.Marshal(reqBody)

		req := httptest.NewRequest("POST", "/categories", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandleCreate(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
