package route

import (
	"javan/internal/delivery/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/spf13/viper"
)

type RouteConfig struct {
	App                     *fiber.App
	ProductController       *http.ProductController
	StockInController       *http.StockInController
	StockOutController      *http.StockOutController
	StockMutationController *http.StockMutationController
	Config                  *viper.Viper
}

func (c *RouteConfig) Setup() {
	c.App.Use(cors.New(cors.Config{
		AllowOrigins: c.Config.GetString("cors.CORS_ALLOW_ORIGINS"),
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// product
	c.App.Get("/api/products", c.ProductController.FindAll)
	c.App.Get("/api/products/:id", c.ProductController.FindById)
	c.App.Post("/api/products", c.ProductController.Create)
	c.App.Put("/api/products/:id", c.ProductController.Update)
	c.App.Delete("/api/products/:id", c.ProductController.Delete)

	// stockIn
	c.App.Get("/api/stockIn", c.StockInController.FindAll)
	c.App.Get("/api/stockIn/:id", c.StockInController.FindById)
	c.App.Post("/api/stockIn", c.StockInController.Create)
	c.App.Put("/api/stockIn/:id", c.StockInController.Update)
	c.App.Delete("/api/stockIn/:id", c.StockInController.Delete)

	// stockOut
	c.App.Get("/api/stockOut", c.StockOutController.FindAll)
	c.App.Get("/api/stockOut/:id", c.StockOutController.FindById)
	c.App.Post("/api/stockOut", c.StockOutController.Create)
	c.App.Put("/api/stockOut/:id", c.StockOutController.Update)
	c.App.Delete("/api/stockOut/:id", c.StockOutController.Delete)

	// stockMutation
	c.App.Get("/api/stockMutation", c.StockMutationController.FindAll)
}
