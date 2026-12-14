package service

import (
	"context"
	"database/sql"
	"errors"
	"management-produk/model/domain"
	"management-produk/model/web"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

type mockProdukRepository struct {
	getAllFn  func(ctx context.Context, tx *sql.Tx, limit int, offset int) ([]domain.Produk, error)
	createFn  func(ctx context.Context, tx *sql.Tx, produk domain.Produk) (domain.Produk, error)
	getByIdFn func(ctx context.Context, tx *sql.Tx, id int) (domain.Produk, error)
	deleteFn  func(ctx context.Context, tx *sql.Tx, id int) error
	updateFn  func(ctx context.Context, tx *sql.Tx, id int, produk domain.Produk) (domain.Produk, error)
	countFn   func(ctx context.Context, tx *sql.Tx) (int, error)
}

func (m *mockProdukRepository) GetAllProduk(ctx context.Context, tx *sql.Tx, limit int, offset int) ([]domain.Produk, error) {
	return m.getAllFn(ctx, tx, limit, offset)
}

func (m *mockProdukRepository) CreateProduk(ctx context.Context, tx *sql.Tx, produk domain.Produk) (domain.Produk, error) {
	return m.createFn(ctx, tx, produk)
}

func (m *mockProdukRepository) GetById(ctx context.Context, tx *sql.Tx, id int) (domain.Produk, error) {
	return m.getByIdFn(ctx, tx, id)
}

func (m *mockProdukRepository) Delete(ctx context.Context, tx *sql.Tx, id int) error {
	return m.deleteFn(ctx, tx, id)
}

func (m *mockProdukRepository) Update(ctx context.Context, tx *sql.Tx, id int, produk domain.Produk) (domain.Produk, error) {
	return m.updateFn(ctx, tx, id, produk)
}

func (m *mockProdukRepository) CountProduk(ctx context.Context, tx *sql.Tx) (int, error) {
	return m.countFn(ctx, tx)
}

func TestGetAllProdukService_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	expectedProduks := []domain.Produk{
		{Id: 1, Nama: "Laptop", Harga: 15000000, Created_at: time.Now()},
		{Id: 2, Nama: "Mouse", Harga: 500000, Created_at: time.Now()},
	}

	mockRepo := &mockProdukRepository{
		getAllFn: func(ctx context.Context, tx *sql.Tx, limit int, offset int) ([]domain.Produk, error) {
			return expectedProduks, nil
		},
		countFn: func(ctx context.Context, tx *sql.Tx) (int, error) {
			return 2, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	response, err := service.GetAllProduk(ctx, 10, 1)

	assert.NoError(t, err)
	assert.Equal(t, 2, len(response.Data))
	assert.Equal(t, 2, response.TotalData)
}

func TestGetAllProdukService_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockProdukRepository{
		getAllFn: func(ctx context.Context, tx *sql.Tx, limit int, offset int) ([]domain.Produk, error) {
			return []domain.Produk{}, nil
		},
		countFn: func(ctx context.Context, tx *sql.Tx) (int, error) {
			return 0, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	response, err := service.GetAllProduk(ctx, 10, 1)

	assert.NoError(t, err)
	assert.Equal(t, 0, len(response.Data))
}

func TestCreateProdukService_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.ProdukRequest{
		Name:  "Monitor",
		Harga: 3000000,
	}

	createdProduk := domain.Produk{
		Id:    1,
		Nama:  request.Name,
		Harga: request.Harga,
	}

	mockRepo := &mockProdukRepository{
		createFn: func(ctx context.Context, tx *sql.Tx, produk domain.Produk) (domain.Produk, error) {
			return createdProduk, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	response, err := service.CreateProduk(ctx, request)

	assert.NoError(t, err)
	assert.Equal(t, "Monitor", response.Name)
	assert.Equal(t, 3000000, response.Harga)
}

func TestCreateProdukService_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.ProdukRequest{
		Name:  "Monitor",
		Harga: 3000000,
	}

	mockRepo := &mockProdukRepository{
		createFn: func(ctx context.Context, tx *sql.Tx, produk domain.Produk) (domain.Produk, error) {
			return domain.Produk{}, errors.New("create failed")
		},
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	_, err = service.CreateProduk(ctx, request)

	assert.Error(t, err)
}

func TestGetByIdService_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	expectedProduk := domain.Produk{
		Id:    1,
		Nama:  "Keyboard",
		Harga: 1500000,
	}

	mockRepo := &mockProdukRepository{
		getByIdFn: func(ctx context.Context, tx *sql.Tx, id int) (domain.Produk, error) {
			return expectedProduk, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	response, err := service.GetById(ctx, 1)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Id)
	assert.Equal(t, "Keyboard", response.Name)
}

func TestGetByIdService_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockProdukRepository{
		getByIdFn: func(ctx context.Context, tx *sql.Tx, id int) (domain.Produk, error) {
			return domain.Produk{}, errors.New("not found")
		},
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	_, err = service.GetById(ctx, 999)

	assert.Error(t, err)
}

func TestDeleteProdukService_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockProdukRepository{
		deleteFn: func(ctx context.Context, tx *sql.Tx, id int) error {
			return nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	err = service.Delete(ctx, 1)

	assert.NoError(t, err)
}

func TestDeleteProdukService_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mockRepo := &mockProdukRepository{
		deleteFn: func(ctx context.Context, tx *sql.Tx, id int) error {
			return errors.New("delete failed")
		},
	}

	mock.ExpectBegin()
	mock.ExpectRollback()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	err = service.Delete(ctx, 1)

	assert.Error(t, err)
}

func TestUpdateProdukService_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	request := web.ProdukRequest{
		Name:  "Monitor Updated",
		Harga: 3500000,
	}

	updatedProduk := domain.Produk{
		Id:    1,
		Nama:  request.Name,
		Harga: request.Harga,
	}

	mockRepo := &mockProdukRepository{
		updateFn: func(ctx context.Context, tx *sql.Tx, id int, produk domain.Produk) (domain.Produk, error) {
			return updatedProduk, nil
		},
	}

	mock.ExpectBegin()
	mock.ExpectCommit()

	service := NewProdukService(mockRepo, db)
	ctx := context.WithValue(context.Background(), "db_name", "db_test")

	response, err := service.Update(ctx, 1, request)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Id)
	assert.Equal(t, "Monitor Updated", response.Name)
}
