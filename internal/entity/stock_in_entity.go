package entity

import (
	"time"

	"gorm.io/gorm"
)

type StockInStatus string

const (
	StockInStatusOrder    StockInStatus = "ORDER"
	StockInStatusReceived StockInStatus = "RECEIVED"
)

type StockIn struct {
	ID          int            `gorm:"column:id;primaryKey;autoIncrement"`
	Date        time.Time      `gorm:"column:date"`
	ReferenceID *string        `gorm:"column:referenceId"`
	Status      StockInStatus  `gorm:"column:status"`
	Note        *string        `gorm:"column:note"`
	CreatedAt   time.Time      `gorm:"column:createdAt"`
	UpdatedAt   time.Time      `gorm:"column:updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deletedAt"`

	Items []StockInItem `gorm:"foreignKey:StockInID;references:ID"`
}

func (s *StockIn) TableName() string {
	return "stockIn"
}
