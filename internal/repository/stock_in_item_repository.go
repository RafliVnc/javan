package repository

import (
	"javan/internal/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockInItemRepository interface {
	DeleteByStockInID(tx *gorm.DB, stockInID int) error
	CreateBatch(tx *gorm.DB, items []entity.StockInItem) error
}

type StockInItemRepositoryImpl struct {
	Log *logrus.Logger
}

func NewStockInItemRepository(log *logrus.Logger) *StockInItemRepositoryImpl {
	return &StockInItemRepositoryImpl{
		Log: log,
	}
}

func (r *StockInItemRepositoryImpl) DeleteByStockInID(tx *gorm.DB, stockInID int) error {
	return tx.Where(`"stockInId" = ?`, stockInID).Delete(&entity.StockInItem{}).Error
}

func (r *StockInItemRepositoryImpl) CreateBatch(tx *gorm.DB, items []entity.StockInItem) error {
	if len(items) == 0 {
		return nil
	}
	return tx.Create(&items).Error
}
