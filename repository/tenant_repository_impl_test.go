package repository

import (
	"context"
	"database/sql"
	"errors"
	"management-produk/model/domain"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestGetInfoTenant_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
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

	rows := sqlmock.NewRows([]string{"id", "name", "api_key", "db_host", "db_port", "db_name", "db_user", "db_password", "status"}).
		AddRow(expectedTenant.Id, expectedTenant.Name, expectedTenant.ApiKey, expectedTenant.DBHost,
			expectedTenant.DBPort, expectedTenant.DBName, expectedTenant.DBUser, expectedTenant.DBPassword, expectedTenant.Status)

	mock.ExpectQuery("SELECT id, name, api_key, db_host, db_port, db_name, db_user, db_password, status FROM tenants WHERE api_key = ?").
		WithArgs("key123").
		WillReturnRows(rows)

	repo := NewTenantRepository()
	result, err := repo.GetInfoTenant(context.Background(), db, "key123")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedTenant.Name, result.Name)
	assert.Equal(t, expectedTenant.ApiKey, result.ApiKey)
}

func TestGetInfoTenant_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "api_key", "db_host", "db_port", "db_name", "db_user", "db_password", "status"})

	mock.ExpectQuery("SELECT id, name, api_key, db_host, db_port, db_name, db_user, db_password, status FROM tenants WHERE api_key = ?").
		WithArgs("invalid_key").
		WillReturnRows(rows)

	repo := NewTenantRepository()
	result, err := repo.GetInfoTenant(context.Background(), db, "invalid_key")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetInfoTenant_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery("SELECT id, name, api_key, db_host, db_port, db_name, db_user, db_password, status FROM tenants WHERE api_key = ?").
		WithArgs("key123").
		WillReturnError(errors.New("query error"))

	repo := NewTenantRepository()
	result, err := repo.GetInfoTenant(context.Background(), db, "key123")

	assert.Error(t, err)
	assert.Nil(t, result)
}

type tenantRepository struct {
}

func NewTenantRepository() TenantRepository {
	return &tenantRepository{}
}

func (t *tenantRepository) GetInfoTenant(ctx context.Context, db *sql.DB, apiKey string) (*domain.Tenant, error) {
	row := db.QueryRowContext(ctx, `SELECT id, name, api_key, db_host, db_port, db_name, db_user, db_password, status FROM tenants WHERE api_key = ?`, apiKey)

	tenant := &domain.Tenant{}
	err := row.Scan(
		&tenant.Id,
		&tenant.Name,
		&tenant.ApiKey,
		&tenant.DBHost,
		&tenant.DBPort,
		&tenant.DBName,
		&tenant.DBUser,
		&tenant.DBPassword,
		&tenant.Status,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("tenant not found")
		}
		return nil, err
	}

	return tenant, nil
}
