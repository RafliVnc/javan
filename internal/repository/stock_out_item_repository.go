package repository

import (
	"javan/internal/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockOutItemRepository interface {
	DeleteByStockOutID(tx *gorm.DB, stockOutID int) error
	CreateBatch(tx *gorm.DB, items []entity.StockOutItem) error
}

type StockOutItemRepositoryImpl struct {
	Log *logrus.Logger
}

func NewStockOutItemRepository(log *logrus.Logger) *StockOutItemRepositoryImpl {
	return &StockOutItemRepositoryImpl{
		Log: log,
	}
}

func (r *StockOutItemRepositoryImpl) DeleteByStockOutID(tx *gorm.DB, stockOutID int) error {
	return tx.Where(`"stockOutId" = ?`, stockOutID).Delete(&entity.StockOutItem{}).Error
}

func (r *StockOutItemRepositoryImpl) CreateBatch(tx *gorm.DB, items []entity.StockOutItem) error {
	if len(items) == 0 {
		return nil
	}
	return tx.Create(&items).Error
}
