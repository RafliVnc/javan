package entity

import "time"

type StockMutationType string

const (
	StockMutationTypeIn  StockMutationType = "IN"
	StockMutationTypeOut StockMutationType = "OUT"
)

type StockMutation struct {
	ID          int               `gorm:"column:id;primaryKey;autoIncrement"`
	Date        time.Time         `gorm:"column:date"`
	ProductID   int               `gorm:"column:productId"`
	Quantity    int               `gorm:"column:quantity"`
	Price       int               `gorm:"column:price"`
	Type        StockMutationType `gorm:"column:type"`
	ReferenceID int               `gorm:"column:referenceId"`
	CreatedAt   time.Time         `gorm:"column:createdAt"`

	Product Product `gorm:"foreignKey:ProductID;references:ID"`
}

func (s *StockMutation) TableName() string {
	return "stockMutations"
}
