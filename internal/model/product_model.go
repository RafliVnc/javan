package model

type CreateProductRequest struct {
	Name string `json:"name" validate:"required,max=255"`
}
type UpdateProductRequest struct {
	ID       int    `json:"id" validate:"required,gt=0"`
	Name     string `json:"name" validate:"required,max=100"`
	IsActive bool   `json:"isActive" validate:"required"`
}

type DeleteProductRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}

type ProductResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	IsActive       bool   `json:"isActive"`
	AvailableStock int    `json:"availableStock"`
	HoldStock      int    `json:"holdStock"`
}

type FindAllProductRequest struct {
	Name    string `json:"name" validate:"max=255"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage" validate:"max=100"`
}

type FindByIdProductRequest struct {
	ID int `json:"id" validate:"required,gt=0"`
}

type FindAllProductWithMutationRequest struct {
	Name      string `query:"name"`
	StartDate string `query:"startDate" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `query:"endDate" validate:"omitempty,datetime=2006-01-02"`
	Page      int    `query:"page" validate:"required,min=1"`
	PerPage   int    `query:"perPage" validate:"required,min=1"`
}
