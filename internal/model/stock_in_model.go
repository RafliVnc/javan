package model

import "javan/internal/entity"

type CreateStockInRequest struct {
	Date        string                     `json:"date" validate:"required,datetime=2006-01-02"`
	ReferenceID string                     `json:"referenceId" validate:"required,max=50"`
	Status      entity.StockInStatus       `json:"status" validate:"required,oneof=ORDER RECEIVED"`
	Note        *string                    `json:"note" validate:"omitempty,max=255"`
	Items       []CreateStockInItemRequest `json:"items" validate:"required,dive"`
}

type CreateStockInItemRequest struct {
	ProductId int `json:"productId" validate:"required,gt=0"`
	Quantity  int `json:"quantity" validate:"required,gt=0"`
	Price     int `json:"price" validate:"required,gt=0"`
}

type UpdateStockInRequest struct {
	ID          int                        `json:"id" validate:"required,gt=0"`
	Date        string                     `json:"date" validate:"required,datetime=2006-01-02"`
	ReferenceID *string                    `json:"referenceId" validate:"omitempty,max=50"`
	Status      entity.StockInStatus       `json:"status" validate:"required,oneof=ORDER RECEIVED"`
	Note        *string                    `json:"note" validate:"omitempty,max=255"`
	Items       []UpdateStockInItemRequest `json:"items" validate:"required,dive"`
}

type UpdateStockInItemRequest struct {
	ProductId int `json:"productId" validate:"required,gt=0"`
	Quantity  int `json:"quantity" validate:"required,gt=0"`
	Price     int `json:"price" validate:"required,gt=0"`
}

type DeleteStockInRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}

type StockInResponse struct {
	ID          int                  `json:"id"`
	Date        string               `json:"date"`
	ReferenceID string               `json:"referenceId"`
	Status      entity.StockInStatus `json:"status"`
	Note        *string              `json:"note"`
}

type FindAllStockInRequest struct {
	Date    string `json:"date" validate:"required,datetime=2006-01-02"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage" validate:"max=100"`
}

type FindByIdStockInRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}
