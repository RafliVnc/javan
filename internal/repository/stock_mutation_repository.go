package repository

import (
	"javan/internal/entity"
	"javan/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StockMutationRepository interface {
	Create(db *gorm.DB, entity *entity.StockMutation) error
	FindAll(db *gorm.DB, request *model.FindAllStockMutationRequest) ([]entity.StockMutation, int64, error)
}

type StockMutationRepositoryImpl struct {
	Log *logrus.Logger
}

func NewStockMutationRepository(log *logrus.Logger) *StockMutationRepositoryImpl {
	return &StockMutationRepositoryImpl{
		Log: log,
	}
}

func (r *StockMutationRepositoryImpl) Create(db *gorm.DB, entity *entity.StockMutation) error {
	return db.Create(entity).Error
}

func (r *StockMutationRepositoryImpl) FindAll(db *gorm.DB, request *model.FindAllStockMutationRequest) ([]entity.StockMutation, int64, error) {
	var StockMutations []entity.StockMutation
	var total int64

	query := db.Model(new(entity.StockMutation)).Scopes(r.filterStockMutation(request))
	if request.Page > 0 && request.PerPage > 0 {
		query = query.Offset((request.Page - 1) * request.PerPage).Limit(request.PerPage)
	}

	if err := query.Count(&total).Find(&StockMutations).Error; err != nil {
		return nil, 0, err
	}

	return StockMutations, total, nil
}

func (r *StockMutationRepositoryImpl) filterStockMutation(request *model.FindAllStockMutationRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if date := request.Date; date != "" {
			tx = tx.Where("date = ?", date)
		}

		return tx
	}
}
