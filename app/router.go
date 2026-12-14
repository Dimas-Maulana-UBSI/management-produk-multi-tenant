package app

import (
	swagger "github.com/arsmn/fiber-swagger/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/mustache/v2"
	"management-produk/helper"
	"management-produk/model/web"
)

func NewRouter() *fiber.App {
	dbMaster := NewMasterDB()
	engine := mustache.New("./views", ".mustache")
	app := fiber.New(fiber.Config{
		Views: engine,
		 ErrorHandler: func(c *fiber.Ctx, err error) error {
        ae := helper.ToAppError(err)
        return c.Status(ae.StatusCode).JSON(web.WebResponse{
            Status:  ae.StatusCode,
            Message: ae.Message,
            Data:    nil,
        })
    },
	})

	app.Use(recover.New())

	NewAuthRouter(app, dbMaster)
	NewProdukRouter(app, dbMaster)
	// Expose hanya apispec.json, bukan seluruh folder
	app.Get("/apispec.json", func(c *fiber.Ctx) error {
    	return c.SendFile("./apispec.json")
	})
	app.Get("/docs/*", swagger.HandlerDefault)

	return app
}