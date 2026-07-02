package entity

import (
	"time"

	"gorm.io/gorm"
)

type StockOut struct {
	ID          int            `gorm:"column:id;primaryKey;autoIncrement"`
	Date        time.Time      `gorm:"column:date"`
	ReferenceID *string        `gorm:"column:referenceId"`
	Purpose     string         `gorm:"column:purpose"`
	Note        *string        `gorm:"column:note"`
	CreatedAt   time.Time      `gorm:"column:createdAt"`
	UpdatedAt   time.Time      `gorm:"column:updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deletedAt"`

	Items []StockOutItem `gorm:"foreignKey:StockOutID;references:ID"`
}

func (s *StockOut) TableName() string {
	return "stockOut"
}
