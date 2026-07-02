package config

import (
	"javan/internal/delivery/http"
	"javan/internal/delivery/http/route"
	"javan/internal/repository"
	"javan/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Log      *logrus.Logger
	App      *fiber.App
	DB       *gorm.DB
	Config   *viper.Viper
	Validate *validator.Validate
}

func Bootstrap(config *BootstrapConfig) {

	// Repo
	productRepository := repository.NewProductRepository(config.Log)
	stockInRepository := repository.NewStockInRepository(config.Log)
	stockInItemRepository := repository.NewStockInItemRepository(config.Log)
	stockOutRepository := repository.NewStockOutRepository(config.Log)
	stockOutItemRepository := repository.NewStockOutItemRepository(config.Log)
	stockMutationRepository := repository.NewStockMutationRepository(config.Log)

	// Uscase
	productUseCase := usecase.NewProductUseCase(config.DB, config.Log, config.Validate, productRepository)
	stockInUseCase := usecase.NewStockInUseCase(config.DB, config.Log, config.Validate, stockInRepository, productRepository, stockInItemRepository, stockMutationRepository)
	stockOutUseCase := usecase.NewStockOutUseCase(config.DB, config.Log, config.Validate, stockOutRepository, productRepository, stockOutItemRepository, stockMutationRepository)
	stockMutationUseCase := usecase.NewStockMutationUseCase(config.DB, config.Log, config.Validate, productRepository)

	// Controller
	productController := http.NewProductController(productUseCase, config.Log)
	stockInController := http.NewStockInController(stockInUseCase, config.Log)
	stockOutController := http.NewStockOutController(stockOutUseCase, config.Log)
	stockMutationController := http.NewStockMutationController(stockMutationUseCase, config.Log)

	routeConfig := route.RouteConfig{
		App:                     config.App,
		ProductController:       productController,
		StockInController:       stockInController,
		StockOutController:      stockOutController,
		StockMutationController: stockMutationController,
		Config:                  config.Config,
	}

	routeConfig.Setup()
}
