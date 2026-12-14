package middleware

import (
	"context"
	"management-produk/helper"
	"management-produk/service"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
)

func TenantMiddleware(tenantService service.TenantService) fiber.Handler {
	return func(c *fiber.Ctx) error {

		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "API key required",
			})
		}

		tenantInfo, err := tenantService.GetInfoTenant(c.UserContext(), apiKey)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid API key",
			})
		}

		ctx,cancel := context.WithTimeout(c.UserContext(),5*time.Second)
		defer cancel()

		ctx = context.WithValue(
			ctx,
			helper.DBNameKey,
			tenantInfo.DBName,
		)

		c.SetUserContext(ctx)

		return c.Next()
	}
}
