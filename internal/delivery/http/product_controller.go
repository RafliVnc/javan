package http

import (
	"javan/internal/model"
	"javan/internal/usecase"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type ProductController struct {
	Log            *logrus.Logger
	ProductUseCase usecase.ProductUseCase
}

func NewProductController(useCase usecase.ProductUseCase, logger *logrus.Logger) *ProductController {
	return &ProductController{
		ProductUseCase: useCase,
		Log:            logger,
	}
}

func (c *ProductController) Create(ctx *fiber.Ctx) error {
	request := new(model.CreateProductRequest)
	err := ctx.BodyParser(request)
	if err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	response, err := c.ProductUseCase.Create(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to create product : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.ProductResponse]{Data: response})
}

func (c *ProductController) FindAll(ctx *fiber.Ctx) error {

	request := &model.FindAllProductRequest{
		Page:    ctx.QueryInt("page"),
		PerPage: ctx.QueryInt("perPage"),
		Name:    ctx.Query("name"),
	}

	response, total, err := c.ProductUseCase.FindAll(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error getting product")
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

	return ctx.JSON(model.WebResponse[[]model.ProductResponse]{
		Data:   response,
		Paging: paging,
	})
}

func (c *ProductController) Update(ctx *fiber.Ctx) error {

	request := new(model.UpdateProductRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	request.ID, _ = ctx.ParamsInt("id")

	response, err := c.ProductUseCase.Update(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error updating product")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.ProductResponse]{Data: response})
}

func (c *ProductController) Delete(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		c.Log.WithError(err).Error("error parsing product ID from URL")
		return fiber.NewError(fiber.StatusBadRequest, "invalid product ID")
	}

	request := &model.DeleteProductRequest{
		ID: id,
	}

	if err := c.ProductUseCase.Delete(ctx.UserContext(), request); err != nil {
		c.Log.WithError(err).Error("error deleting product")
		return err
	}

	return ctx.JSON(model.WebResponse[bool]{Data: true})
}

func (c *ProductController) FindById(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id parameter")
	}

	request := &model.FindByIdProductRequest{
		ID: id,
	}

	response, err := c.ProductUseCase.FindById(ctx.UserContext(), request)
	if err != nil {
		c.Log.Warnf("Failed to find customer : %+v", err)
		return err
	}

	return ctx.JSON(model.WebResponse[*model.ProductResponse]{Data: response})
}
