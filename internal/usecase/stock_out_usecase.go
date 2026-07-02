package usecase

import (
	"context"
	"fmt"
	"javan/internal/entity"
	"javan/internal/helper"
	"javan/internal/model"
	"javan/internal/model/converter"
	"javan/internal/repository"
	"javan/internal/utils"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockOutUseCase interface {
	Create(ctx context.Context, request *model.CreateStockOutRequest) (*model.StockOutResponse, error)
	FindAll(ctx context.Context, request *model.FindAllStockOutRequest) ([]model.StockOutResponse, int64, error)
	Update(ctx context.Context, request *model.UpdateStockOutRequest) (*model.StockOutResponse, error)
	Delete(ctx context.Context, request *model.DeleteStockOutRequest) error
	FindById(ctx context.Context, request *model.FindByIdStockOutRequest) (*model.StockOutResponse, error)
}

type StockOutUseCaseImpl struct {
	DB                      *gorm.DB
	Log                     *logrus.Logger
	Validate                *validator.Validate
	StockOutRepository      repository.StockOutRepository
	ProductRepository       repository.ProductRepository
	StockOutItemRepository  repository.StockOutItemRepository
	StockMutationRepository repository.StockMutationRepository
}

func NewStockOutUseCase(db *gorm.DB,
	logger *logrus.Logger,
	validate *validator.Validate,
	StockOutRepository repository.StockOutRepository,
	ProductRepository repository.ProductRepository,
	StockOutItemRepository repository.StockOutItemRepository,
	StockMutationRepository repository.StockMutationRepository,
) *StockOutUseCaseImpl {
	return &StockOutUseCaseImpl{
		DB:                      db,
		Log:                     logger,
		Validate:                validate,
		StockOutRepository:      StockOutRepository,
		ProductRepository:       ProductRepository,
		StockOutItemRepository:  StockOutItemRepository,
		StockMutationRepository: StockMutationRepository,
	}
}

func (u *StockOutUseCaseImpl) validateProductsExist(ctx context.Context, ids []int) ([]entity.Product, error) {
	products, err := u.ProductRepository.BatchFindById(u.DB.WithContext(ctx), ids)
	if err != nil {
		return nil, fiber.ErrInternalServerError
	}

	if len(products) != len(ids) {
		return nil, fiber.NewError(fiber.StatusBadRequest, "one or more products not found")
	}

	return products, nil
}

func (u *StockOutUseCaseImpl) Create(ctx context.Context, request *model.CreateStockOutRequest) (*model.StockOutResponse, error) {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	date, err := time.Parse("2006-01-02", request.Date)
	if err != nil {
		u.Log.Warnf("Failed to parse date: %+v", err)
		return nil, err
	}

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	productIDs := make([]int, len(request.Items))
	for i, item := range request.Items {
		productIDs[i] = item.ProductId
	}

	products, err := u.validateProductsExist(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	stockMap := make(map[int]int)
	for _, item := range request.Items {
		stockMap[item.ProductId] += item.Quantity
	}

	productByID := make(map[int]entity.Product)
	for _, p := range products {
		productByID[p.ID] = p
	}

	for productID, requestedQty := range stockMap {
		product, ok := productByID[productID]
		if !ok {
			continue
		}
		if product.AvailableStock < requestedQty {
			return nil, fiber.NewError(fiber.StatusBadRequest,
				fmt.Sprintf("insufficient stock for product id %d: available %d, requested %d",
					productID, product.AvailableStock, requestedQty))
		}
	}

	items := make([]entity.StockOutItem, len(request.Items))
	for i, item := range request.Items {
		items[i] = entity.StockOutItem{
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
	}

	StockOut := &entity.StockOut{
		Date:        date,
		ReferenceID: &request.ReferenceID,
		Purpose:     request.Purpose,
		Note:        request.Note,
		Items:       items,
	}

	if err := u.StockOutRepository.Create(tx, StockOut); err != nil {
		u.Log.Warnf("Failed create StockOut to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	stockDelta := make(map[int]int)
	for productID, qty := range stockMap {
		stockDelta[productID] = -qty
	}

	if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockDelta); err != nil {
		u.Log.Warnf("Failed update product stock : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	mutations := helper.BuildStockMutations(helper.StockOutItemsToLike(items), entity.StockMutationTypeOut, StockOut.ID, date)
	if len(mutations) > 0 {
		if err := u.StockMutationRepository.BatchCreateByProductId(tx, mutations); err != nil {
			u.Log.Warnf("Failed create stock mutation : %+v", err)
			return nil, fiber.ErrInternalServerError
		}
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"referenceId": request.ReferenceID,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToStockOutResponse(StockOut), nil
}

func (u *StockOutUseCaseImpl) FindAll(ctx context.Context, request *model.FindAllStockOutRequest) ([]model.StockOutResponse, int64, error) {
	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, 0, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	StockOuts, total, err := u.StockOutRepository.FindAll(u.DB.WithContext(ctx), request)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockOuts")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.StockOutResponse, len(StockOuts))
	for i, StockOut := range StockOuts {
		responses[i] = *converter.ToStockOutResponse(&StockOut)
	}

	return responses, total, nil
}

func (u *StockOutUseCaseImpl) Update(ctx context.Context, request *model.UpdateStockOutRequest) (*model.StockOutResponse, error) {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	date, err := time.Parse("2006-01-02", request.Date)
	if err != nil {
		u.Log.Warnf("Failed to parse date: %+v", err)
		return nil, err
	}

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	productIDs := make([]int, len(request.Items))
	for i, item := range request.Items {
		productIDs[i] = item.ProductId
	}

	products, err := u.validateProductsExist(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	StockOut, err := u.StockOutRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockOut")
		return nil, fiber.ErrInternalServerError
	}

	if StockOut == nil {
		u.Log.Warnf("StockOut not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockOut with id %d not found", request.ID))
	}

	items := make([]entity.StockOutItem, len(request.Items))
	for i, item := range request.Items {
		items[i] = entity.StockOutItem{
			StockOutID: request.ID,
			ProductID:  item.ProductId,
			Quantity:   item.Quantity,
			Price:      item.Price,
		}
	}

	stockDelta := make(map[int]int)
	for _, oldItem := range StockOut.Items {
		stockDelta[oldItem.ProductID] += oldItem.Quantity
	}
	for _, item := range request.Items {
		stockDelta[item.ProductId] -= item.Quantity
	}

	productByID := make(map[int]entity.Product)
	for _, p := range products {
		productByID[p.ID] = p
	}

	for productID, delta := range stockDelta {
		if delta >= 0 {
			continue
		}
		product, ok := productByID[productID]
		if !ok {
			continue
		}
		if product.AvailableStock+delta < 0 {
			return nil, fiber.NewError(fiber.StatusBadRequest,
				fmt.Sprintf("insufficient stock for product id %d: available %d, requested change %d",
					productID, product.AvailableStock, -delta))
		}
	}

	StockOutNew := &entity.StockOut{
		ID:          request.ID,
		Date:        date,
		ReferenceID: StockOut.ReferenceID,
		Purpose:     request.Purpose,
		Note:        request.Note,
		Items:       items,
	}

	if err := u.StockOutRepository.Update(tx, StockOutNew); err != nil {
		u.Log.Warnf("Failed update StockOut to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := u.StockOutItemRepository.DeleteByStockOutID(tx, request.ID); err != nil {
		u.Log.Warnf("Failed delete old StockOut items : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := u.StockOutItemRepository.CreateBatch(tx, items); err != nil {
		u.Log.Warnf("Failed insert new StockOut items : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if len(stockDelta) > 0 {
		if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockDelta); err != nil {
			u.Log.Warnf("Failed update product stock : %+v", err)
			return nil, fiber.ErrInternalServerError
		}
	}

	mutations := helper.BuildStockMutations(helper.StockOutItemsToLike(StockOut.Items), entity.StockMutationTypeIn, request.ID, StockOut.Date)
	mutations = append(mutations, helper.BuildStockMutations(helper.StockOutItemsToLike(items), entity.StockMutationTypeOut, request.ID, date)...)

	if len(mutations) > 0 {
		if err := u.StockMutationRepository.BatchCreateByProductId(tx, mutations); err != nil {
			u.Log.Warnf("Failed create stock mutation : %+v", err)
			return nil, fiber.ErrInternalServerError
		}
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"referenceID": StockOutNew.ReferenceID,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToStockOutResponse(StockOutNew), nil
}

func (u *StockOutUseCaseImpl) Delete(ctx context.Context, request *model.DeleteStockOutRequest) error {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	StockOut, err := u.StockOutRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockOut")
		return fiber.ErrInternalServerError
	}

	if StockOut == nil {
		u.Log.Warnf("StockOut not found : %d", request.ID)
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockOut with id %d not found", request.ID))
	}

	if err := u.StockOutItemRepository.DeleteByStockOutID(tx, request.ID); err != nil {
		u.Log.WithError(err).Error("error deleting StockOut items")
		return fiber.ErrInternalServerError
	}

	if err := u.StockOutRepository.Delete(tx, request.ID); err != nil {
		u.Log.WithError(err).Error("error deleting StockOut")
		return fiber.ErrInternalServerError
	}

	stockDelta := make(map[int]int)
	for _, item := range StockOut.Items {
		stockDelta[item.ProductID] += item.Quantity
	}

	if len(stockDelta) > 0 {
		if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockDelta); err != nil {
			u.Log.Warnf("Failed update product stock : %+v", err)
			return fiber.ErrInternalServerError
		}

		mutations := helper.BuildStockMutations(helper.StockOutItemsToLike(StockOut.Items), entity.StockMutationTypeIn, StockOut.ID, StockOut.Date)
		if len(mutations) > 0 {
			if err := u.StockMutationRepository.BatchCreateByProductId(tx, mutations); err != nil {
				u.Log.Warnf("Failed create stock mutation : %+v", err)
				return fiber.ErrInternalServerError
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"id": request.ID,
		}).Warnf("Failed commit to database : %+v", err)
		return fiber.ErrInternalServerError
	}

	return nil
}

func (u *StockOutUseCaseImpl) FindById(ctx context.Context, request *model.FindByIdStockOutRequest) (*model.StockOutResponse, error) {

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	stockOut, err := u.StockOutRepository.FindById(u.DB.WithContext(ctx), request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockOut by id")
		return nil, fiber.ErrInternalServerError
	}

	if stockOut == nil {
		u.Log.Warnf("StockOut not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockOut with id %d not found", request.ID))
	}

	response := converter.ToStockOutResponse(stockOut)

	return response, nil
}
