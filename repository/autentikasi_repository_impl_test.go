package repository

import (
	"context"
	"errors"
	"management-produk/model/domain"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestCreateDb_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name:   "test_company",
		DBName: "db_test_company",
	}

	// Mock expectations
	mock.ExpectBegin()
	mock.ExpectExec("CREATE DATABASE IF NOT EXISTS").
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS").
		WillReturnResult(sqlmock.NewResult(0, 0))

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	result, err := repo.CreateDb(context.Background(), tx, tenant)

	assert.NoError(t, err)
	assert.Equal(t, tenant.Name, result.Name)
	assert.Equal(t, tenant.DBName, result.DBName)
}

func TestCreateDb_CreateDatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name:   "test_company",
		DBName: "db_test_company",
	}

	// Mock error on CREATE DATABASE
	mock.ExpectBegin()
	mock.ExpectExec("CREATE DATABASE IF NOT EXISTS").
		WillReturnError(errors.New("database error"))

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	_, err = repo.CreateDb(context.Background(), tx, tenant)

	assert.Error(t, err)
}

func TestCreateUser_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name:       "test_tenant",
		ApiKey:     "key123",
		DBHost:     "localhost",
		DBPort:     3306,
		DBName:     "db_test",
		DBUser:     "user",
		DBPassword: "pass123",
		Status:     "active",
	}

	mock.ExpectBegin()
	mock.ExpectExec("insert into tenants").
		WithArgs(tenant.Name, tenant.ApiKey, tenant.DBHost, tenant.DBPort,
			tenant.DBName, tenant.DBUser, tenant.DBPassword, tenant.Status).
		WillReturnResult(sqlmock.NewResult(1, 1))

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	result, err := repo.CreateUser(context.Background(), tx, tenant)

	assert.NoError(t, err)
	assert.Equal(t, tenant.Name, result.Name)
	assert.Equal(t, tenant.ApiKey, result.ApiKey)
}

func TestCreateUser_InsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name:       "test_tenant",
		ApiKey:     "key123",
		DBHost:     "localhost",
		DBPort:     3306,
		DBName:     "db_test",
		DBUser:     "user",
		DBPassword: "pass123",
		Status:     "active",
	}

	mock.ExpectBegin()
	mock.ExpectExec("insert into tenants").
		WithArgs(tenant.Name, tenant.ApiKey, tenant.DBHost, tenant.DBPort,
			tenant.DBName, tenant.DBUser, tenant.DBPassword, tenant.Status).
		WillReturnError(errors.New("insert error"))

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	_, err = repo.CreateUser(context.Background(), tx, tenant)

	assert.Error(t, err)
}

func TestGetUser_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name: "test_tenant",
	}

	expectedTenant := domain.Tenant{
		Name:       "test_tenant",
		ApiKey:     "key123",
		DBHost:     "localhost",
		DBPort:     3306,
		DBName:     "db_test",
		DBPassword: "hashedpass",
	}

	rows := sqlmock.NewRows([]string{"name", "api_key", "db_host", "db_port", "db_name", "db_password"}).
		AddRow("test_tenant", "key123", "localhost", 3306, "db_test", "hashedpass")

	mock.ExpectBegin()
	mock.ExpectQuery("select name,api_key,db_host,db_port,db_name,db_password from tenants").
		WithArgs("test_tenant").
		WillReturnRows(rows)

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	result, err := repo.GetUser(context.Background(), tx, tenant)

	assert.NoError(t, err)
	assert.Equal(t, expectedTenant.Name, result.Name)
	assert.Equal(t, expectedTenant.ApiKey, result.ApiKey)
	assert.Equal(t, expectedTenant.DBHost, result.DBHost)
}

func TestGetUser_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name: "nonexistent",
	}

	rows := sqlmock.NewRows([]string{"name", "api_key", "db_host", "db_port", "db_name", "db_password"})

	mock.ExpectBegin()
	mock.ExpectQuery("select name,api_key,db_host,db_port,db_name,db_password from tenants").
		WithArgs("nonexistent").
		WillReturnRows(rows)

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	_, err = repo.GetUser(context.Background(), tx, tenant)

	assert.Error(t, err)
}

func TestGetUser_QueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	tenant := domain.Tenant{
		Name: "test_tenant",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("select name,api_key,db_host,db_port,db_name,db_password from tenants").
		WithArgs("test_tenant").
		WillReturnError(errors.New("query error"))

	tx, err := db.Begin()
	assert.NoError(t, err)

	repo := NewAutentikasiRepository()
	_, err = repo.GetUser(context.Background(), tx, tenant)

	assert.Error(t, err)
}
