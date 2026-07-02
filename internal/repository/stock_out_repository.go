package repository

import (
	"errors"
	"javan/internal/entity"
	"javan/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockOutRepository interface {
	Create(db *gorm.DB, entity *entity.StockOut) error
	Update(db *gorm.DB, entity *entity.StockOut) error
	FindAll(db *gorm.DB, request *model.FindAllStockOutRequest) ([]entity.StockOut, int64, error)
	Delete(db *gorm.DB, id int) error
	FindById(db *gorm.DB, id int) (*entity.StockOut, error)
}

type StockOutRepositoryImpl struct {
	Log *logrus.Logger
}

func NewStockOutRepository(log *logrus.Logger) *StockOutRepositoryImpl {
	return &StockOutRepositoryImpl{
		Log: log,
	}
}

func (r *StockOutRepositoryImpl) Create(db *gorm.DB, entity *entity.StockOut) error {
	return db.Create(entity).Error
}

func (r *StockOutRepositoryImpl) Update(db *gorm.DB, entity *entity.StockOut) error {
	return db.Save(entity).Error
}

func (r *StockOutRepositoryImpl) FindAll(db *gorm.DB, request *model.FindAllStockOutRequest) ([]entity.StockOut, int64, error) {
	var StockOuts []entity.StockOut
	var total int64

	query := db.Model(new(entity.StockOut)).Scopes(r.filterStockOut(request))
	if request.Page > 0 && request.PerPage > 0 {
		query = query.Offset((request.Page - 1) * request.PerPage).Limit(request.PerPage)
	}

	if err := query.Count(&total).Find(&StockOuts).Error; err != nil {
		return nil, 0, err
	}

	return StockOuts, total, nil
}

func (r *StockOutRepositoryImpl) filterStockOut(request *model.FindAllStockOutRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if date := request.Date; date != "" {
			tx = tx.Where("date = ?", date)
		}

		return tx
	}
}

func (r *StockOutRepositoryImpl) Delete(db *gorm.DB, id int) error {
	return db.Delete(new(entity.StockOut), id).Error
}

func (r *StockOutRepositoryImpl) FindById(db *gorm.DB, id int) (*entity.StockOut, error) {
	StockOut := &entity.StockOut{}
	if err := db.Preload("Items").First(&StockOut, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return StockOut, nil
}
