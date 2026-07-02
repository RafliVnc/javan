package usecase

import (
	"context"
	"javan/internal/model"
	"javan/internal/model/converter"
	"javan/internal/repository"
	"javan/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockMutationUseCase interface {
	FindAll(ctx context.Context, request *model.FindAllProductWithMutationRequest) ([]model.ProductWithMutationResponse, int64, error)
}

type StockMutationUseCaseImpl struct {
	DB                *gorm.DB
	Log               *logrus.Logger
	Validate          *validator.Validate
	ProductRepository repository.ProductRepository
}

func NewStockMutationUseCase(db *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	ProductRepository repository.ProductRepository) *StockMutationUseCaseImpl {
	return &StockMutationUseCaseImpl{
		DB:                db,
		Log:               logger,
		Validate:          validate,
		ProductRepository: ProductRepository,
	}
}

func (u *StockMutationUseCaseImpl) FindAll(ctx context.Context, request *model.FindAllProductWithMutationRequest) ([]model.ProductWithMutationResponse, int64, error) {
	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, 0, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	products, total, err := u.ProductRepository.FindAllWithMutation(u.DB.WithContext(ctx), request)
	if err != nil {
		u.Log.WithError(err).Error("error getting products with mutation")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.ProductWithMutationResponse, len(products))
	for i, p := range products {
		responses[i] = *converter.ToProductWithMutationResponse(&p)
	}

	return responses, total, nil
}
