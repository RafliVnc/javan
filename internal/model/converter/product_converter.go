package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToProductResponse(product *entity.Product) *model.ProductResponse {
	return &model.ProductResponse{
		ID:             product.ID,
		Name:           product.Name,
		IsActive:       product.IsActive,
		AvailableStock: product.AvailableStock,
		HoldStock:      product.HoldStock,
	}
}
