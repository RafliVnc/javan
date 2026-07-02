package repository

import (
	"errors"
	"javan/internal/entity"
	"javan/internal/model"
	"strings"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(db *gorm.DB, entity *entity.Product) error
	Update(db *gorm.DB, entity *entity.Product) error
	FindAll(db *gorm.DB, request *model.FindAllProductRequest) ([]entity.Product, int64, error)
	Delete(db *gorm.DB, id int) error
	FindById(db *gorm.DB, id int) (*entity.Product, error)
	BatchFindById(db *gorm.DB, ids []int) ([]entity.Product, error)
	BatchUpdateAvailableStock(db *gorm.DB, updates map[int]int) error
	FindAllWithMutation(db *gorm.DB, request *model.FindAllProductWithMutationRequest) ([]entity.Product, int64, error)
}

type ProductRepositoryImpl struct {
	Log *logrus.Logger
}

func NewProductRepository(log *logrus.Logger) *ProductRepositoryImpl {
	return &ProductRepositoryImpl{
		Log: log,
	}
}

func (r *ProductRepositoryImpl) Create(db *gorm.DB, entity *entity.Product) error {
	return db.Create(entity).Error
}

func (r *ProductRepositoryImpl) Update(db *gorm.DB, entity *entity.Product) error {
	return db.Save(entity).Error
}

func (r *ProductRepositoryImpl) FindAll(db *gorm.DB, request *model.FindAllProductRequest) ([]entity.Product, int64, error) {
	var Products []entity.Product
	var total int64

	query := db.Model(new(entity.Product)).Scopes(r.filterProduct(request))
	if request.Page > 0 && request.PerPage > 0 {
		query = query.Offset((request.Page - 1) * request.PerPage).Limit(request.PerPage)
	}

	if err := query.Count(&total).Find(&Products).Error; err != nil {
		return nil, 0, err
	}

	return Products, total, nil
}

func (r *ProductRepositoryImpl) filterProduct(request *model.FindAllProductRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if name := request.Name; name != "" {
			name = "%" + name + "%"
			tx = tx.Where("name LIKE ?", name)
		}

		return tx
	}
}

func (r *ProductRepositoryImpl) Delete(db *gorm.DB, id int) error {
	return db.Delete(new(entity.Product), id).Error
}

func (r *ProductRepositoryImpl) FindById(db *gorm.DB, id int) (*entity.Product, error) {
	Product := &entity.Product{}
	if err := db.First(&Product, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return Product, nil
}

func (r *ProductRepositoryImpl) BatchFindById(db *gorm.DB, ids []int) ([]entity.Product, error) {
	var Products []entity.Product
	if err := db.Where("id IN ?", ids).Find(&Products).Error; err != nil {
		return nil, err
	}
	return Products, nil
}

func (r *ProductRepositoryImpl) BatchUpdateAvailableStock(db *gorm.DB, updates map[int]int) error {
	if len(updates) == 0 {
		return nil
	}

	var caseStmt strings.Builder
	caseStmt.WriteString("CASE id ")

	args := make([]interface{}, 0, len(updates)*2)
	ids := make([]int, 0, len(updates))

	for id, qty := range updates {
		caseStmt.WriteString(`WHEN ? THEN "availableStock" + ? `)
		args = append(args, id, qty)
		ids = append(ids, id)
	}
	caseStmt.WriteString(`ELSE "availableStock" END`)

	return db.Model(&entity.Product{}).
		Where("id IN ?", ids).
		Update("availableStock", gorm.Expr(caseStmt.String(), args...)).Error
}

func (r *ProductRepositoryImpl) FindAllWithMutation(db *gorm.DB, request *model.FindAllProductWithMutationRequest) ([]entity.Product, int64, error) {
	var Products []entity.Product
	var total int64

	query := db.Model(new(entity.Product)).Scopes(r.filterProduct(&model.FindAllProductRequest{
		Name:    request.Name,
		Page:    request.Page,
		PerPage: request.PerPage,
	}))

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := db.Model(new(entity.Product)).
		Preload("Mutations", func(tx *gorm.DB) *gorm.DB {
			if request.StartDate != "" {
				tx = tx.Where(`"date" >= ?`, request.StartDate)
			}
			if request.EndDate != "" {
				tx = tx.Where(`"date" <= ?`, request.EndDate)
			}
			return tx.Order(`"date" DESC`)
		}).
		Scopes(r.filterProduct(&model.FindAllProductRequest{
			Name:    request.Name,
			Page:    request.Page,
			PerPage: request.PerPage,
		}))

	if request.Page > 0 && request.PerPage > 0 {
		dataQuery = dataQuery.Offset((request.Page - 1) * request.PerPage).Limit(request.PerPage)
	}

	if err := dataQuery.Find(&Products).Error; err != nil {
		return nil, 0, err
	}

	return Products, total, nil
}
