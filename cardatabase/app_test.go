package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"cardatabase/internal/domain"
	"cardatabase/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=test dbname=testdb port=5433 sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.Owner{}, &domain.Car{}, &domain.User{}))
	require.NoError(t, db.Exec("TRUNCATE TABLE cars, owners, users RESTART IDENTITY CASCADE").Error)
	return db
}

// аналог contextLoads
func TestContextLoads(t *testing.T) {
	db := setupTestDB(t)
	assert.NotNil(t, newRouter(db))
}

// аналог testAuthentication (MockMvc -> httptest)
func TestAuthentication(t *testing.T) {
	db := setupTestDB(t)
	require.NoError(t, seedUsers(repository.NewUserRepository(db)))
	router := newRouter(db)

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"correct credentials", `{"username":"admin","password":"admin"}`, http.StatusOK},
		{"wrong password", `{"username":"admin","password":"wrong"}`, http.StatusUnauthorized},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			// t.Log(rec.Body.String())
			assert.Equal(t, tc.status, rec.Code)
		})
	}
}
