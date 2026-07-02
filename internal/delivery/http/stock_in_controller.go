package http

import (
	"javan/internal/model"
	"javan/internal/usecase"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type StockInController struct {
	Log            *logrus.Logger
	StockInUseCase usecase.StockInUseCase
}

func NewStockInController(useCase usecase.StockInUseCase, logger *logrus.Logger) *StockInController {
	return &StockInController{
		StockInUseCase: useCase,
		Log:            logger,
	}
}

func (c *StockInController) Create(ctx *fiber.Ctx) error {
	request := new(model.CreateStockInRequest)
	err := ctx.BodyParser(request)
	if err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := c.StockInUseCase.Create(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to create stockIn : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockInResponse]{Data: response})
}

func (c *StockInController) FindAll(ctx *fiber.Ctx) error {

	request := &model.FindAllStockInRequest{
		Page:    ctx.QueryInt("page"),
		PerPage: ctx.QueryInt("perPage"),
		Date:    ctx.Query("date"),
	}

	response, total, err := c.StockInUseCase.FindAll(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error getting stockIn")
		return err
	}

	var paging *model.PageMetadata
	if request.Page > 0 && request.PerPage > 0 {
		paging = &model.PageMetadata{
			Page:      request.Page,
			PerPage:   request.PerPage,
			TotalItem: total,
			TotalPage: int64(math.Ceil(float64(total) / float64(request.PerPage))),
		}
	}

	return ctx.JSON(model.WebResponse[[]model.StockInResponse]{
		Data:   response,
		Paging: paging,
	})
}

func (c *StockInController) Update(ctx *fiber.Ctx) error {

	request := new(model.UpdateStockInRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	request.ID, _ = ctx.ParamsInt("id")

	response, err := c.StockInUseCase.Update(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error updating stockIn")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockInResponse]{Data: response})
}

func (c *StockInController) Delete(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		c.Log.WithError(err).Error("error parsing stockIn ID from URL")
		return fiber.NewError(fiber.StatusBadRequest, "invalid stockIn ID")
	}

	request := &model.DeleteStockInRequest{
		ID: id,
	}

	if err := c.StockInUseCase.Delete(ctx.UserContext(), request); err != nil {
		c.Log.WithError(err).Error("error deleting stockIn")
		return err
	}

	return ctx.JSON(model.WebResponse[bool]{Data: true})
}

func (c *StockInController) FindById(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id parameter")
	}

	request := &model.FindByIdStockInRequest{
		ID: id,
	}

	response, err := c.StockInUseCase.FindById(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to find customer : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockInResponse]{Data: response})
}
