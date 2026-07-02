package usecase

import (
	"context"
	"fmt"
	"javan/internal/entity"
	"javan/internal/model"
	"javan/internal/model/converter"
	"javan/internal/repository"
	"javan/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ProductUseCase interface {
	Create(ctx context.Context, request *model.CreateProductRequest) (*model.ProductResponse, error)
	FindAll(ctx context.Context, request *model.FindAllProductRequest) ([]model.ProductResponse, int64, error)
	Update(ctx context.Context, request *model.UpdateProductRequest) (*model.ProductResponse, error)
	Delete(ctx context.Context, request *model.DeleteProductRequest) error
	FindById(ctx context.Context, request *model.FindByIdProductRequest) (*model.ProductResponse, error)
}

type ProductUseCaseImpl struct {
	DB                *gorm.DB
	Log               *logrus.Logger
	Validate          *validator.Validate
	ProductRepository repository.ProductRepository
}

func NewProductUseCase(db *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	ProductRepository repository.ProductRepository) *ProductUseCaseImpl {
	return &ProductUseCaseImpl{
		DB:                db,
		Log:               logger,
		Validate:          validate,
		ProductRepository: ProductRepository,
	}
}

func (u *ProductUseCaseImpl) Create(ctx context.Context, request *model.CreateProductRequest) (*model.ProductResponse, error) {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	Product := &entity.Product{
		Name:     request.Name,
		IsActive: true,
	}

	if err := u.ProductRepository.Create(tx, Product); err != nil {
		u.Log.Warnf("Failed create Product to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"name": request.Name,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToProductResponse(Product), nil

}

func (u *ProductUseCaseImpl) FindAll(ctx context.Context, request *model.FindAllProductRequest) ([]model.ProductResponse, int64, error) {
	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, 0, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	Products, total, err := u.ProductRepository.FindAll(u.DB.WithContext(ctx), request)
	if err != nil {
		u.Log.WithError(err).Error("error getting Products")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.ProductResponse, len(Products))
	for i, Product := range Products {
		responses[i] = *converter.ToProductResponse(&Product)
	}

	return responses, total, nil
}

func (u *ProductUseCaseImpl) Update(ctx context.Context, request *model.UpdateProductRequest) (*model.ProductResponse, error) {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	Product, err := u.ProductRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting Product")
		return nil, fiber.ErrInternalServerError
	}

	if Product == nil {
		u.Log.Warnf("Product not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Product with id %d not found", request.ID))
	}

	ProductNew := &entity.Product{
		ID:       request.ID,
		Name:     request.Name,
		IsActive: Product.IsActive,
	}

	if err := u.ProductRepository.Update(tx, ProductNew); err != nil {
		u.Log.Warnf("Failed update Product to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"name": request.Name,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToProductResponse(ProductNew), nil
}

func (u *ProductUseCaseImpl) Delete(ctx context.Context, request *model.DeleteProductRequest) error {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	Product, err := u.ProductRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting Product")
		return fiber.ErrInternalServerError
	}

	if Product == nil {
		u.Log.Warnf("Product not found : %d", request.ID)
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Product with id %d not found", request.ID))
	}

	if err := u.ProductRepository.Delete(tx, request.ID); err != nil {
		u.Log.WithError(err).Error("error deleting Product")
		return fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"id": request.ID,
		}).Warnf("Failed commit to database : %+v", err)
		return fiber.ErrInternalServerError
	}

	return nil
}

func (u *ProductUseCaseImpl) FindById(ctx context.Context, request *model.FindByIdProductRequest) (*model.ProductResponse, error) {

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	product, err := u.ProductRepository.FindById(u.DB.WithContext(ctx), request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting product by id")
		return nil, fiber.ErrInternalServerError
	}

	if product == nil {
		u.Log.Warnf("Product not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Product with id %d not found", request.ID))
	}

	response := converter.ToProductResponse(product)

	return response, nil
}
