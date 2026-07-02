package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToStockInResponse(product *entity.StockIn) *model.StockInResponse {
	return &model.StockInResponse{
		ID:          product.ID,
		Date:        product.Date.Format("2006-01-02"),
		ReferenceID: *product.ReferenceID,
		Status:      product.Status,
		Note:        product.Note,
	}
}
