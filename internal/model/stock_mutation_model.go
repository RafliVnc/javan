package model

type CreateStockMutationRequest struct {
	Date        string `json:"date" validate:"required,datetime=2006-01-02"`
	ProductId   int    `json:"productId" validate:"required,gt=0"`
	Quantity    int    `json:"quantity" validate:"required,gt=0"`
	Price       int    `json:"price" validate:"required,gt=0"`
	ReferenceID int    `json:"referenceId" validate:"required"`
}

type StockMutationResponse struct {
	ID          int    `json:"id"`
	Date        string `json:"date"`
	ReferenceID int    `json:"referenceId"`
	ProductID   int    `json:"productId"`
	Quantity    int    `json:"quantity"`
	Price       int    `json:"price"`
}

type FindAllStockMutationRequest struct {
	Date    string `json:"date" validate:"omitempty,datetime=2006-01-02"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage" validate:"max=100"`
}
