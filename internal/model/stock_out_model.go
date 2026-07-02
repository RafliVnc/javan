package model

type CreateStockOutRequest struct {
	Date        string                      `json:"date" validate:"required,datetime=2006-01-02"`
	ReferenceID string                      `json:"referenceId" validate:"required,max=50"`
	Purpose     string                      `json:"purpose" validate:"required"`
	Note        *string                     `json:"note" validate:"omitempty,max=255"`
	Items       []CreateStockOutItemRequest `json:"items" validate:"required,dive"`
}

type CreateStockOutItemRequest struct {
	ProductId int `json:"productId" validate:"required,gt=0"`
	Quantity  int `json:"quantity" validate:"required,gt=0"`
	Price     int `json:"price" validate:"required,gt=0"`
}

type UpdateStockOutRequest struct {
	ID          int                         `json:"id" validate:"required,gt=0"`
	Date        string                      `json:"date" validate:"required,datetime=2006-01-02"`
	ReferenceID *string                     `json:"referenceId" validate:"omitempty,max=50"`
	Purpose     string                      `json:"purpose" validate:"required"`
	Note        *string                     `json:"note" validate:"omitempty,max=255"`
	Items       []UpdateStockOutItemRequest `json:"items" validate:"required,dive"`
}

type UpdateStockOutItemRequest struct {
	ProductId int `json:"productId" validate:"required,gt=0"`
	Quantity  int `json:"quantity" validate:"required,gt=0"`
	Price     int `json:"price" validate:"required,gt=0"`
}

type DeleteStockOutRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}

type StockOutResponse struct {
	ID          int     `json:"id"`
	Date        string  `json:"date"`
	ReferenceID string  `json:"referenceId"`
	Purpose     string  `json:"purpose"`
	Note        *string `json:"note"`
}

type FindAllStockOutRequest struct {
	Date    string `json:"date" validate:"required,datetime=2006-01-02"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage" validate:"max=100"`
}

type FindByIdStockOutRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}
