package converter

import (
	"javan/internal/entity"
	"javan/internal/model"
)

func ToStockMutationResponse(mutation *entity.StockMutation) model.StockMutationResponse {
	return model.StockMutationResponse{
		ID:          mutation.ID,
		Date:        mutation.Date,
		ProductID:   mutation.ProductID,
		Quantity:    mutation.Quantity,
		Price:       mutation.Price,
		Type:        string(mutation.Type),
		ReferenceID: mutation.ReferenceID,
	}
}

func ToProductWithMutationResponse(product *entity.Product) *model.ProductWithMutationResponse {
	mutations := make([]model.StockMutationResponse, len(product.Mutations))
	for i, m := range product.Mutations {
		mutations[i] = ToStockMutationResponse(&m)
	}

	return &model.ProductWithMutationResponse{
		ID:             product.ID,
		Name:           product.Name,
		IsActive:       product.IsActive,
		AvailableStock: product.AvailableStock,
		HoldStock:      product.HoldStock,
		Mutations:      mutations,
	}
}
