package service

import (
	"context"
	"database/sql"
	"errors"
	"management-produk/model/domain"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

type mockTenantRepository struct {
	getInfoFn func(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error)
}

func (m *mockTenantRepository) GetInfoTenant(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error) {
	return m.getInfoFn(ctx, db, apiKey)
}

func TestGetInfoTenant_Success(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	expectedTenant := domain.Tenant{
		Id:         1,
		Name:       "Test Tenant",
		ApiKey:     "key123",
		DBHost:     "localhost",
		DBPort:     3306,
		DBName:     "db_test",
		DBUser:     "user",
		DBPassword: "pass",
		Status:     "active",
	}

	mockRepo := &mockTenantRepository{
		getInfoFn: func(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error) {
			return &expectedTenant, nil
		},
	}

	service := NewTenantInfoService(mockRepo, db)
	result, err := service.GetInfoTenant(context.Background(), "key123")

	assert.NoError(t, err)
	assert.Equal(t, "Test Tenant", result.Name)
	assert.Equal(t, "key123", result.APIKey)
}

func TestGetInfoTenant_NotFound(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockTenantRepository{
		getInfoFn: func(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error) {
			return nil, errors.New("tenant not found")
		},
	}

	service := NewTenantInfoService(mockRepo, db)
	_, err = service.GetInfoTenant(context.Background(), "invalid_key")

	assert.Error(t, err)
}

func TestGetInfoTenant_Error(t *testing.T) {
	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockTenantRepository{
		getInfoFn: func(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error) {
			return nil, errors.New("database error")
		},
	}

	service := NewTenantInfoService(mockRepo, db)
	_, err = service.GetInfoTenant(context.Background(), "key123")

	assert.Error(t, err)
}
