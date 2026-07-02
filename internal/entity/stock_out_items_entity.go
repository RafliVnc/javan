package entity

import "time"

type StockOutItem struct {
	ID         int       `gorm:"column:id;primaryKey;autoIncrement"`
	StockOutID int       `gorm:"column:stockOutId"`
	ProductID  int       `gorm:"column:productId"`
	Quantity   int       `gorm:"column:quantity"`
	Price      int       `gorm:"column:price"`
	CreatedAt  time.Time `gorm:"column:createdAt"`

	StockOut StockOut `gorm:"foreignKey:StockOutID;references:ID"`
	Product  Product  `gorm:"foreignKey:ProductID;references:ID"`
}

func (s *StockOutItem) TableName() string {
	return "stockOutItems"
}
