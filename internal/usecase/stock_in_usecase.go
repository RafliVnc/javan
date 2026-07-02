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

type StockInUseCase interface {
	Create(ctx context.Context, request *model.CreateStockInRequest) (*model.StockInResponse, error)
	FindAll(ctx context.Context, request *model.FindAllStockInRequest) ([]model.StockInResponse, int64, error)
	Update(ctx context.Context, request *model.UpdateStockInRequest) (*model.StockInResponse, error)
	Delete(ctx context.Context, request *model.DeleteStockInRequest) error
	FindById(ctx context.Context, request *model.FindByIdStockInRequest) (*model.StockInResponse, error)
}

type StockInUseCaseImpl struct {
	DB                      *gorm.DB
	Log                     *logrus.Logger
	Validate                *validator.Validate
	StockInRepository       repository.StockInRepository
	ProductRepository       repository.ProductRepository
	StockInItemRepository   repository.StockInItemRepository
	StockMutationRepository repository.StockMutationRepository
}

func NewStockInUseCase(db *gorm.DB,
	logger *logrus.Logger,
	validate *validator.Validate,
	StockInRepository repository.StockInRepository,
	ProductRepository repository.ProductRepository,
	StockInItemRepository repository.StockInItemRepository,
	StockMutationRepository repository.StockMutationRepository,
) *StockInUseCaseImpl {
	return &StockInUseCaseImpl{
		DB:                      db,
		Log:                     logger,
		Validate:                validate,
		StockInRepository:       StockInRepository,
		ProductRepository:       ProductRepository,
		StockInItemRepository:   StockInItemRepository,
		StockMutationRepository: StockMutationRepository,
	}
}

func (u *StockInUseCaseImpl) validateProductsExist(ctx context.Context, productIDs []int) error {
	products, err := u.ProductRepository.BatchFindById(u.DB.WithContext(ctx), productIDs)
	if err != nil {
		return err
	}

	if len(products) != len(productIDs) {
		return fiber.NewError(fiber.StatusBadRequest, "Some products not found")
	}

	return nil
}

func (u *StockInUseCaseImpl) Create(ctx context.Context, request *model.CreateStockInRequest) (*model.StockInResponse, error) {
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

	if err := u.validateProductsExist(ctx, productIDs); err != nil {
		return nil, err
	}

	items := make([]entity.StockInItem, len(request.Items))
	stockUpdates := make(map[int]int)
	for i, item := range request.Items {
		items[i] = entity.StockInItem{
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
		stockUpdates[item.ProductId] += item.Quantity
	}

	StockIn := &entity.StockIn{
		Date:        date,
		ReferenceID: &request.ReferenceID,
		Status:      request.Status,
		Note:        request.Note,
		Items:       items,
	}

	if err := u.StockInRepository.Create(tx, StockIn); err != nil {
		u.Log.Warnf("Failed create StockIn to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if request.Status == entity.StockInStatusReceived {
		if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockUpdates); err != nil {
			u.Log.Warnf("Failed update product stock : %+v", err)
			return nil, fiber.ErrInternalServerError
		}

		mutations := helper.BuildStockMutations(helper.StockInItemsToLike(items), entity.StockMutationTypeIn, StockIn.ID, date)
		if len(mutations) > 0 {
			if err := u.StockMutationRepository.BatchCreateByProductId(tx, mutations); err != nil {
				u.Log.Warnf("Failed create stock mutation : %+v", err)
				return nil, fiber.ErrInternalServerError
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"referenceId": request.ReferenceID,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToStockInResponse(StockIn), nil
}

func (u *StockInUseCaseImpl) FindAll(ctx context.Context, request *model.FindAllStockInRequest) ([]model.StockInResponse, int64, error) {
	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, 0, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	StockIns, total, err := u.StockInRepository.FindAll(u.DB.WithContext(ctx), request)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockIns")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.StockInResponse, len(StockIns))
	for i, StockIn := range StockIns {
		responses[i] = *converter.ToStockInResponse(&StockIn)
	}

	return responses, total, nil
}

func (u *StockInUseCaseImpl) Update(ctx context.Context, request *model.UpdateStockInRequest) (*model.StockInResponse, error) {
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

	if err := u.validateProductsExist(ctx, productIDs); err != nil {
		return nil, err
	}

	StockIn, err := u.StockInRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockIn")
		return nil, fiber.ErrInternalServerError
	}

	if StockIn == nil {
		u.Log.Warnf("StockIn not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockIn with id %d not found", request.ID))
	}

	oldStatus := StockIn.Status
	newStatus := request.Status

	items := make([]entity.StockInItem, len(request.Items))
	for i, item := range request.Items {
		items[i] = entity.StockInItem{
			StockInID: request.ID,
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
	}

	StockInNew := &entity.StockIn{
		ID:          request.ID,
		Date:        date,
		ReferenceID: StockIn.ReferenceID,
		Status:      newStatus,
		Note:        request.Note,
		Items:       items,
	}

	if err := u.StockInRepository.Update(tx, StockInNew); err != nil {
		u.Log.Warnf("Failed update StockIn to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := u.StockInItemRepository.DeleteByStockInID(tx, request.ID); err != nil {
		u.Log.Warnf("Failed delete old StockIn items : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := u.StockInItemRepository.CreateBatch(tx, items); err != nil {
		u.Log.Warnf("Failed insert new StockIn items : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	stockDelta := make(map[int]int)

	wasReceived := oldStatus == entity.StockInStatusReceived
	isReceived := newStatus == entity.StockInStatusReceived

	var mutations []entity.StockMutation

	if wasReceived {
		for _, oldItem := range StockIn.Items {
			stockDelta[oldItem.ProductID] -= oldItem.Quantity
		}
		mutations = append(mutations, helper.BuildStockMutations(helper.StockInItemsToLike(StockIn.Items), entity.StockMutationTypeOut, request.ID, StockIn.Date)...)
	}

	if isReceived {
		for _, item := range request.Items {
			stockDelta[item.ProductId] += item.Quantity
		}
		mutations = append(mutations, helper.BuildStockMutations(helper.StockInItemsToLike(items), entity.StockMutationTypeIn, request.ID, date)...)
	}

	if len(stockDelta) > 0 {
		if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockDelta); err != nil {
			u.Log.Warnf("Failed update product stock : %+v", err)
			return nil, fiber.ErrInternalServerError
		}
	}

	if len(mutations) > 0 {
		if err := u.StockMutationRepository.BatchCreateByProductId(tx, mutations); err != nil {
			u.Log.Warnf("Failed create stock mutation : %+v", err)
			return nil, fiber.ErrInternalServerError
		}
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithFields(logrus.Fields{
			"referenceID": StockInNew.ReferenceID,
		}).Warnf("Failed commit to database : %+v", err)
		return nil, fiber.ErrInternalServerError
	}

	return converter.ToStockInResponse(StockInNew), nil
}

func (u *StockInUseCaseImpl) Delete(ctx context.Context, request *model.DeleteStockInRequest) error {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	StockIn, err := u.StockInRepository.FindById(tx, request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockIn")
		return fiber.ErrInternalServerError
	}

	if StockIn == nil {
		u.Log.Warnf("StockIn not found : %d", request.ID)
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockIn with id %d not found", request.ID))
	}

	if err := u.StockInItemRepository.DeleteByStockInID(tx, request.ID); err != nil {
		u.Log.WithError(err).Error("error deleting StockIn items")
		return fiber.ErrInternalServerError
	}

	if err := u.StockInRepository.Delete(tx, request.ID); err != nil {
		u.Log.WithError(err).Error("error deleting StockIn")
		return fiber.ErrInternalServerError
	}

	if StockIn.Status == entity.StockInStatusReceived {
		stockDelta := make(map[int]int)
		for _, item := range StockIn.Items {
			stockDelta[item.ProductID] -= item.Quantity
		}

		if err := u.ProductRepository.BatchUpdateAvailableStock(tx, stockDelta); err != nil {
			u.Log.Warnf("Failed update product stock : %+v", err)
			return fiber.ErrInternalServerError
		}

		mutations := helper.BuildStockMutations(helper.StockInItemsToLike(StockIn.Items), entity.StockMutationTypeOut, StockIn.ID, StockIn.Date)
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

func (u *StockInUseCaseImpl) FindById(ctx context.Context, request *model.FindByIdStockInRequest) (*model.StockInResponse, error) {

	details, errorMessage, err := utils.ValidateStruct(request)
	if err != nil {
		u.Log.Warnf("Failed to validate request: %+v", details)
		return nil, model.NewErrorResponse(fiber.StatusBadRequest, errorMessage, details)
	}

	stockIn, err := u.StockInRepository.FindById(u.DB.WithContext(ctx), request.ID)
	if err != nil {
		u.Log.WithError(err).Error("error getting StockIn by id")
		return nil, fiber.ErrInternalServerError
	}

	if stockIn == nil {
		u.Log.Warnf("StockIn not found : %d", request.ID)
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("StockIn with id %d not found", request.ID))
	}

	response := converter.ToStockInResponse(stockIn)

	return response, nil
}
