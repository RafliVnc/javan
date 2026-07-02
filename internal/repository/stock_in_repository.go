package repository

import (
	"errors"
	"javan/internal/entity"
	"javan/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockInRepository interface {
	Create(db *gorm.DB, entity *entity.StockIn) error
	Update(db *gorm.DB, entity *entity.StockIn) error
	FindAll(db *gorm.DB, request *model.FindAllStockInRequest) ([]entity.StockIn, int64, error)
	Delete(db *gorm.DB, id int) error
	FindById(db *gorm.DB, id int) (*entity.StockIn, error)
}

type StockInRepositoryImpl struct {
	Log *logrus.Logger
}

func NewStockInRepository(log *logrus.Logger) *StockInRepositoryImpl {
	return &StockInRepositoryImpl{
		Log: log,
	}
}

func (r *StockInRepositoryImpl) Create(db *gorm.DB, entity *entity.StockIn) error {
	return db.Create(entity).Error
}

func (r *StockInRepositoryImpl) Update(db *gorm.DB, entity *entity.StockIn) error {
	return db.Save(entity).Error
}

func (r *StockInRepositoryImpl) FindAll(db *gorm.DB, request *model.FindAllStockInRequest) ([]entity.StockIn, int64, error) {
	var StockIns []entity.StockIn
	var total int64

	query := db.Model(new(entity.StockIn)).Scopes(r.filterStockIn(request))
	if request.Page > 0 && request.PerPage > 0 {
		query = query.Offset((request.Page - 1) * request.PerPage).Limit(request.PerPage)
	}

	if err := query.Count(&total).Find(&StockIns).Error; err != nil {
		return nil, 0, err
	}

	return StockIns, total, nil
}

func (r *StockInRepositoryImpl) filterStockIn(request *model.FindAllStockInRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if date := request.Date; date != "" {
			tx = tx.Where("date = ?", date)
		}

		return tx
	}
}

func (r *StockInRepositoryImpl) Delete(db *gorm.DB, id int) error {
	return db.Delete(new(entity.StockIn), id).Error
}

func (r *StockInRepositoryImpl) FindById(db *gorm.DB, id int) (*entity.StockIn, error) {
	StockIn := &entity.StockIn{}
	if err := db.Preload("Items").First(&StockIn, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return StockIn, nil
}
