package helper

import (
	"javan/internal/entity"
	"time"
)

type StockItemLike struct {
	ProductID int
	Quantity  int
	Price     int
}

func BuildStockMutations(items []StockItemLike, mutationType entity.StockMutationType, referenceID int, date time.Time) []entity.StockMutation {
	mutations := make([]entity.StockMutation, 0, len(items))
	for _, item := range items {
		if item.Quantity == 0 {
			continue
		}
		mutations = append(mutations, entity.StockMutation{
			Date:        date,
			ProductID:   item.ProductID,
			Quantity:    item.Quantity,
			Price:       item.Price,
			Type:        mutationType,
			ReferenceID: referenceID,
		})
	}
	return mutations
}

func StockInItemsToLike(items []entity.StockInItem) []StockItemLike {
	out := make([]StockItemLike, len(items))
	for i, item := range items {
		out[i] = StockItemLike{ProductID: item.ProductID, Quantity: item.Quantity, Price: item.Price}
	}
	return out
}

func StockOutItemsToLike(items []entity.StockOutItem) []StockItemLike {
	out := make([]StockItemLike, len(items))
	for i, item := range items {
		out[i] = StockItemLike{ProductID: item.ProductID, Quantity: item.Quantity, Price: item.Price}
	}
	return out
}
