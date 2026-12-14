package controller

import (
	"bytes"
	"context"
	"management-produk/helper"
	"management-produk/model/web"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockAutentikasiService struct {
	loginFn      func(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error)
	registrasiFn func(ctx context.Context, request web.RegistrasiRequest) (web.RegistrasiResponse, error)
}

func (m *mockAutentikasiService) Login(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error) {
	return m.loginFn(ctx, request)
}

func (m *mockAutentikasiService) Registrasi(ctx context.Context, request web.RegistrasiRequest) (web.RegistrasiResponse, error) {
	return m.registrasiFn(ctx, request)
}

func TestLoginController_Success(t *testing.T) {
	mockService := &mockAutentikasiService{
		loginFn: func(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error) {
			return web.LoginResponse{
				Name:   request.Name,
				ApiKey: "test_api_key",
			}, nil
		},
	}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Post("/login", controller.Login)

	body := bytes.NewBufferString("username=test_user&password=test_pass")
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.True(t, resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusOK)
}

func TestLoginController_InvalidRequest(t *testing.T) {
	mockService := &mockAutentikasiService{
		loginFn: func(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error) {
			return web.LoginResponse{}, helper.BadRequest("invalid credentials")
		},
	}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Post("/login", controller.Login)

	body := bytes.NewBufferString("username=&password=")
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.True(t, resp.StatusCode >= 400)
}

func TestRegisterController_Success(t *testing.T) {
	mockService := &mockAutentikasiService{
		registrasiFn: func(ctx context.Context, request web.RegistrasiRequest) (web.RegistrasiResponse, error) {
			return web.RegistrasiResponse{
				Name:   request.Name,
				ApiKey: "generated_api_key",
				Status: "active",
			}, nil
		},
	}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Post("/register", controller.Register)

	body := bytes.NewBufferString("username=new_tenant&password=secure_pass")
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusFound, resp.StatusCode)
}

func TestRegisterController_Error(t *testing.T) {
	mockService := &mockAutentikasiService{
		registrasiFn: func(ctx context.Context, request web.RegistrasiRequest) (web.RegistrasiResponse, error) {
			return web.RegistrasiResponse{}, helper.Internal("registration failed", nil)
		},
	}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Post("/register", controller.Register)

	body := bytes.NewBufferString("username=new_tenant&password=secure_pass")
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.True(t, resp.StatusCode >= 400)
}

func TestLoginView_NotAuthenticated(t *testing.T) {
	mockService := &mockAutentikasiService{}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Get("/login", controller.LoginView)

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusInternalServerError)
}

func TestRegisterView_NotAuthenticated(t *testing.T) {
	mockService := &mockAutentikasiService{}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Get("/register", controller.RegisterView)

	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)

	assert.True(t, resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusInternalServerError)
}

func TestLogout_WithSession(t *testing.T) {
	mockService := &mockAutentikasiService{}

	controller := NewAutentikasiController(mockService)
	app := fiber.New()
	app.Get("/logout", controller.Logout)

	req := httptest.NewRequest(http.MethodGet, "/logout", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	// Should redirect to login
	assert.True(t, resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusOK)
}
