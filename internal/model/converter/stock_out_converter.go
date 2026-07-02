package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToStockOutResponse(stockOut *entity.StockOut) *model.StockOutResponse {
	return &model.StockOutResponse{
		ID:          stockOut.ID,
		Date:        stockOut.Date.Format("2006-01-02"),
		ReferenceID: *stockOut.ReferenceID,
		Purpose:     stockOut.Purpose,
		Note:        stockOut.Note,
	}
}
