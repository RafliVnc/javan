package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToStockInResponse(stockIn *entity.StockIn) *model.StockInResponse {
	return &model.StockInResponse{
		ID:          stockIn.ID,
		Date:        stockIn.Date.Format("2006-01-02"),
		ReferenceID: *stockIn.ReferenceID,
		Status:      stockIn.Status,
		Note:        stockIn.Note,
	}
}
