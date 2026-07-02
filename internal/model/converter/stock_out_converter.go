package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToStockOutResponse(product *entity.StockOut) *model.StockOutResponse {
	return &model.StockOutResponse{
		ID:          product.ID,
		Date:        product.Date.Format("2006-01-02"),
		ReferenceID: *product.ReferenceID,
		Purpose:     product.Purpose,
		Note:        product.Note,
	}
}
