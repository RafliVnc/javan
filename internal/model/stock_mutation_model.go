package model

import "time"

type CreateStockMutationRequest struct {
	Date        string `json:"date" validate:"required,datetime=2006-01-02"`
	ProductId   int    `json:"productId" validate:"required,gt=0"`
	Quantity    int    `json:"quantity" validate:"required,gt=0"`
	Price       int    `json:"price" validate:"required,gt=0"`
	ReferenceID int    `json:"referenceId" validate:"required"`
}

type StockMutationResponse struct {
	ID          int       `json:"id"`
	Date        time.Time `json:"date"`
	ProductID   int       `json:"productId"`
	Quantity    int       `json:"quantity"`
	Price       int       `json:"price"`
	Type        string    `json:"type"`
	ReferenceID int       `json:"referenceId"`
}

type ProductWithMutationResponse struct {
	ID             int                     `json:"id"`
	Name           string                  `json:"name"`
	IsActive       bool                    `json:"isActive"`
	AvailableStock int                     `json:"availableStock"`
	HoldStock      int                     `json:"holdStock"`
	Mutations      []StockMutationResponse `json:"mutations"`
}

type FindAllStockMutationRequest struct {
	Date    string `json:"date" validate:"omitempty,datetime=2006-01-02"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage" validate:"max=100"`
}
