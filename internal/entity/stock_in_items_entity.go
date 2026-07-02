package entity

import "time"

type StockInItem struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	StockInID int       `gorm:"column:stockInId"`
	ProductID int       `gorm:"column:productId"`
	Quantity  int       `gorm:"column:quantity"`
	Price     int       `gorm:"column:price"`
	CreatedAt time.Time `gorm:"column:createdAt"`

	StockIn StockIn `gorm:"foreignKey:StockInID;references:ID"`
	Product Product `gorm:"foreignKey:ProductID;references:ID"`
}

func (s *StockInItem) TableName() string {
	return "stockInItems"
}
