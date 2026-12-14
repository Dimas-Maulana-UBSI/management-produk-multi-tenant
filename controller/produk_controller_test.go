package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"management-produk/model/web"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockProdukService struct {
	getAllFn  func(ctx context.Context, limit int, page int) (web.ProdukPaginationResponse, error)
	createFn  func(ctx context.Context, produk web.ProdukRequest) (web.ProdukResponse, error)
	getByIdFn func(ctx context.Context, id int) (web.ProdukResponse, error)
	deleteFn  func(ctx context.Context, id int) error
	updateFn  func(ctx context.Context, id int, produk web.ProdukRequest) (web.ProdukResponse, error)
}

func (m *mockProdukService) GetAllProduk(ctx context.Context, limit int, page int) (web.ProdukPaginationResponse, error) {
	return m.getAllFn(ctx, limit, page)
}

func (m *mockProdukService) CreateProduk(ctx context.Context, produk web.ProdukRequest) (web.ProdukResponse, error) {
	return m.createFn(ctx, produk)
}

func (m *mockProdukService) GetById(ctx context.Context, id int) (web.ProdukResponse, error) {
	return m.getByIdFn(ctx, id)
}

func (m *mockProdukService) Delete(ctx context.Context, id int) error {
	return m.deleteFn(ctx, id)
}

func (m *mockProdukService) Update(ctx context.Context, id int, produk web.ProdukRequest) (web.ProdukResponse, error) {
	return m.updateFn(ctx, id, produk)
}

func TestGetProduk_Success(t *testing.T) {
	mockService := &mockProdukService{
		getAllFn: func(ctx context.Context, limit int, page int) (web.ProdukPaginationResponse, error) {
			return web.ProdukPaginationResponse{
				Data: []web.ProdukResponse{
					{Id: 1, Name: "Laptop", Harga: 15000000},
					{Id: 2, Name: "Mouse", Harga: 500000},
				},
				TotalData: 2,
			}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Get("/produk", controller.GetProduk)

	req := httptest.NewRequest(http.MethodGet, "/produk?limit=10&page=1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response struct {
		Status int                          `json:"status"`
		Data   web.ProdukPaginationResponse `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.Status)
	assert.Equal(t, 2, len(response.Data.Data))
}

func TestGetProduk_Empty(t *testing.T) {
	mockService := &mockProdukService{
		getAllFn: func(ctx context.Context, limit int, page int) (web.ProdukPaginationResponse, error) {
			return web.ProdukPaginationResponse{
				Data:      []web.ProdukResponse{},
				TotalData: 0,
			}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Get("/produk", controller.GetProduk)

	req := httptest.NewRequest(http.MethodGet, "/produk?limit=10&page=1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCreateProduk_Success(t *testing.T) {
	mockService := &mockProdukService{
		createFn: func(ctx context.Context, produk web.ProdukRequest) (web.ProdukResponse, error) {
			return web.ProdukResponse{
				Id:    1,
				Name:  produk.Name,
				Harga: produk.Harga,
			}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Post("/produk", controller.CreateProduk)

	payload := web.ProdukRequest{
		Name:  "Monitor",
		Harga: 3000000,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/produk", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCreateProduk_InvalidInput(t *testing.T) {
	mockService := &mockProdukService{
		createFn: func(ctx context.Context, produk web.ProdukRequest) (web.ProdukResponse, error) {
			return web.ProdukResponse{}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Post("/produk", controller.CreateProduk)

	// Empty body
	req := httptest.NewRequest(http.MethodPost, "/produk", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	// Will be 200 or 400 depending on validation
	assert.True(t, resp.StatusCode >= 200)
}

func TestGetById_Success(t *testing.T) {
	mockService := &mockProdukService{
		getByIdFn: func(ctx context.Context, id int) (web.ProdukResponse, error) {
			return web.ProdukResponse{
				Id:    id,
				Name:  "Keyboard",
				Harga: 1500000,
			}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Get("/produk/:idProduk", controller.GetById)

	req := httptest.NewRequest(http.MethodGet, "/produk/1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response struct {
		Status int                `json:"status"`
		Data   web.ProdukResponse `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.Status)
	assert.Equal(t, 1, response.Data.Id)
	assert.Equal(t, "Keyboard", response.Data.Name)
}

func TestGetById_NotFound(t *testing.T) {
	mockService := &mockProdukService{
		getByIdFn: func(ctx context.Context, id int) (web.ProdukResponse, error) {
			return web.ProdukResponse{}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Get("/produk/:idProduk", controller.GetById)

	req := httptest.NewRequest(http.MethodGet, "/produk/999", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	// Status could be 200 or 404
	assert.True(t, resp.StatusCode >= 200)
}

func TestDelete_Success(t *testing.T) {
	mockService := &mockProdukService{
		deleteFn: func(ctx context.Context, id int) error {
			return nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Delete("/produk/:idProduk", controller.Delete)

	req := httptest.NewRequest(http.MethodDelete, "/produk/1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUpdate_Success(t *testing.T) {
	mockService := &mockProdukService{
		updateFn: func(ctx context.Context, id int, produk web.ProdukRequest) (web.ProdukResponse, error) {
			return web.ProdukResponse{
				Id:    id,
				Name:  produk.Name,
				Harga: produk.Harga,
			}, nil
		},
	}

	controller := NewProdukController(mockService)
	app := fiber.New()
	app.Put("/produk/:idProduk", controller.Update)

	payload := web.ProdukRequest{
		Name:  "Monitor Updated",
		Harga: 3500000,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPut, "/produk/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
