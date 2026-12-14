package service

import (
	"context"
	"database/sql"
	"errors"
	"management-produk/helper"
	"management-produk/model/domain"
	"management-produk/model/web"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

type mockAutentikasiRepository struct {
	createUserFn func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error)
	createDbFn   func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error)
	getUserFn    func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error)
}

func (m *mockAutentikasiRepository) CreateUser(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
	return m.createUserFn(ctx, tx, tenant)
}

func (m *mockAutentikasiRepository) CreateDb(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
	return m.createDbFn(ctx, tx, tenant)
}

func (m *mockAutentikasiRepository) GetUser(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
	return m.getUserFn(ctx, tx, tenant)
}

func TestRegistrasi_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.RegistrasiRequest{
		Name:     "test_company",
		Password: "password123",
	}

	mockRepo := &mockAutentikasiRepository{
		createUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return tenant, nil
		},
		createDbFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return tenant, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewAutentikasiService(db, mockRepo)

	response, err := service.Registrasi(context.Background(), request)

	assert.NoError(t, err)
	assert.Equal(t, "test_company", response.Name)
	assert.Equal(t, "active", response.Status)
	assert.NotEmpty(t, response.ApiKey)
}

func TestRegistrasi_CreateUserError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.RegistrasiRequest{
		Name:     "test_company",
		Password: "password123",
	}

	mockRepo := &mockAutentikasiRepository{
		createUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return domain.Tenant{}, errors.New("insert failed")
		},
		createDbFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return tenant, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewAutentikasiService(db, mockRepo)

	_, err = service.Registrasi(context.Background(), request)

	assert.Error(t, err)
}

func TestRegistrasi_CreateDbError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.RegistrasiRequest{
		Name:     "test_company",
		Password: "password123",
	}

	mockRepo := &mockAutentikasiRepository{
		createUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return tenant, nil
		},
		createDbFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return domain.Tenant{}, errors.New("create db failed")
		},
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewAutentikasiService(db, mockRepo)

	_, err = service.Registrasi(context.Background(), request)

	assert.Error(t, err)
}

func TestLogin_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	dbTenant := domain.Tenant{
		Name:       "test_company",
		ApiKey:     "key123",
		DBHost:     "localhost",
		DBPort:     3306,
		DBName:     "db_test",
		DBPassword: string(hashedPassword),
	}

	mockRepo := &mockAutentikasiRepository{
		getUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return dbTenant, nil
		},
	}

	request := web.LoginRequest{
		Name:     "test_company",
		Password: "password123",
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewAutentikasiService(db, mockRepo)

	response, err := service.Login(context.Background(), request)

	assert.NoError(t, err)
	assert.Equal(t, "test_company", response.Name)
	assert.Equal(t, "key123", response.ApiKey)
}

func TestLogin_WrongPassword(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	dbTenant := domain.Tenant{
		Name:       "test_company",
		ApiKey:     "key123",
		DBPassword: string(hashedPassword),
	}

	mockRepo := &mockAutentikasiRepository{
		getUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return dbTenant, nil
		},
	}

	request := web.LoginRequest{
		Name:     "test_company",
		Password: "wrongpassword",
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewAutentikasiService(db, mockRepo)

	_, err = service.Login(context.Background(), request)

	assert.Error(t, err)
}

func TestLogin_UserNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockAutentikasiRepository{
		getUserFn: func(ctx context.Context, tx *sql.Tx, tenant domain.Tenant) (domain.Tenant, error) {
			return domain.Tenant{}, helper.NotFound("user not found")
		},
	}

	request := web.LoginRequest{
		Name:     "nonexistent",
		Password: "password123",
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewAutentikasiService(db, mockRepo)

	_, err = service.Login(context.Background(), request)

	assert.Error(t, err)
}

func TestLogin_TransactionError(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockAutentikasiRepository{}

	request := web.LoginRequest{
		Name:     "test_company",
		Password: "password123",
	}

	mock.ExpectBegin().WillReturnError(errors.New("begin transaction failed"))

	service := NewAutentikasiService(db, mockRepo)

	_, err = service.Login(context.Background(), request)

	assert.Error(t, err)
}
