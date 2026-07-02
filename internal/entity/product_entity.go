package entity

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID             int            `gorm:"column:id;primaryKey;autoIncrement"`
	Name           string         `gorm:"column:name"`
	IsActive       bool           `gorm:"column:isActive"`
	AvailableStock int            `gorm:"column:availableStock"`
	HoldStock      int            `gorm:"column:holdStock"`
	CreatedAt      time.Time      `gorm:"column:createdAt"`
	UpdatedAt      time.Time      `gorm:"column:updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deletedAt"`

	StockInItems  []StockInItem   `gorm:"foreignKey:ProductID;references:ID"`
	StockOutItems []StockOutItem  `gorm:"foreignKey:ProductID;references:ID"`
	Mutations     []StockMutation `gorm:"foreignKey:ProductID;references:ID"`
}

func (p *Product) TableName() string {
	return "products"
}
