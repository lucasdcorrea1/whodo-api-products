package repository

import (
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
)

type ProductStockGroupRepository interface {
	Attach(productID, stockGroupID uint) error
	FindByProductIDWithPreload(productID uint) ([]models.ProductsStockGroups, error)
}
