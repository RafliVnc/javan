package http

import (
	"javan/internal/model"
	"javan/internal/usecase"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type StockOutController struct {
	Log             *logrus.Logger
	StockOutUseCase usecase.StockOutUseCase
}

func NewStockOutController(useCase usecase.StockOutUseCase, logger *logrus.Logger) *StockOutController {
	return &StockOutController{
		StockOutUseCase: useCase,
		Log:             logger,
	}
}

func (c *StockOutController) Create(ctx *fiber.Ctx) error {
	request := new(model.CreateStockOutRequest)
	err := ctx.BodyParser(request)
	if err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := c.StockOutUseCase.Create(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to create stockOut : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockOutResponse]{Data: response})
}

func (c *StockOutController) FindAll(ctx *fiber.Ctx) error {

	request := &model.FindAllStockOutRequest{
		Page:    ctx.QueryInt("page"),
		PerPage: ctx.QueryInt("perPage"),
		Date:    ctx.Query("date"),
	}

	response, total, err := c.StockOutUseCase.FindAll(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error getting stockOut")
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

	return ctx.JSON(model.WebResponse[[]model.StockOutResponse]{
		Data:   response,
		Paging: paging,
	})
}

func (c *StockOutController) Update(ctx *fiber.Ctx) error {

	request := new(model.UpdateStockOutRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	request.ID, _ = ctx.ParamsInt("id")

	response, err := c.StockOutUseCase.Update(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error updating stockOut")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockOutResponse]{Data: response})
}

func (c *StockOutController) Delete(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		c.Log.WithError(err).Error("error parsing stockOut ID from URL")
		return fiber.NewError(fiber.StatusBadRequest, "invalid stockOut ID")
	}

	request := &model.DeleteStockOutRequest{
		ID: id,
	}

	if err := c.StockOutUseCase.Delete(ctx.UserContext(), request); err != nil {
		c.Log.WithError(err).Error("error deleting stockOut")
		return err
	}

	return ctx.JSON(model.WebResponse[bool]{Data: true})
}

func (c *StockOutController) FindById(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id parameter")
	}

	request := &model.FindByIdStockOutRequest{
		ID: id,
	}

	response, err := c.StockOutUseCase.FindById(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to find customer : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.StockOutResponse]{Data: response})
}
