package http

import (
	"javan/internal/model"
	"javan/internal/usecase"
	"math"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type StockMutationController struct {
	Log                  *logrus.Logger
	StockMutationUseCase usecase.StockMutationUseCase
}

func NewStockMutationController(useCase usecase.StockMutationUseCase, logger *logrus.Logger) *StockMutationController {
	return &StockMutationController{
		StockMutationUseCase: useCase,
		Log:                  logger,
	}
}

func (c *StockMutationController) FindAll(ctx *fiber.Ctx) error {

	request := &model.FindAllProductWithMutationRequest{
		Page:      ctx.QueryInt("page"),
		PerPage:   ctx.QueryInt("perPage"),
		StartDate: ctx.Query("startDate"),
		EndDate:   ctx.Query("endDate"),
	}

	response, total, err := c.StockMutationUseCase.FindAll(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error getting stockMutation")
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

	return ctx.JSON(model.WebResponse[[]model.ProductWithMutationResponse]{
		Data:   response,
		Paging: paging,
	})
}
