package repositories

import (
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type productStockGroupRepository struct {
	db *gorm.DB
}

func NewProductStockGroupRepository(db *gorm.DB) *productStockGroupRepository {
	return &productStockGroupRepository{db: db}
}

func (r *productStockGroupRepository) Attach(productID, stockGroupID uint) error {
	link := &models.ProductsStockGroups{
		ProductID:    productID,
		StockGroupID: stockGroupID,
	}
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(link).Error
}

func (r *productStockGroupRepository) FindAllWithPreload() ([]models.ProductsStockGroups, error) {
	var links []models.ProductsStockGroups
	err := r.db.
		Preload("Product").
		Preload("StockGroup").
		Find(&links).Error

	return links, err
}

func (r *productStockGroupRepository) FindByProductIDWithPreload(productID uint) ([]models.ProductsStockGroups, error) {
	var links []models.ProductsStockGroups
	err := r.db.
		Preload("Product").
		Preload("StockGroup").
		Where("product_id = ?", productID).
		Find(&links).Error

	return links, err
}
