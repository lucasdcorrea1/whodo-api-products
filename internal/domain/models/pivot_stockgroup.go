package models

import stockgroupmodels "gitlab.com/whodo-projects/saas/whodo-api-stock_group/shared/models"

type ProductsStockGroups struct {
	ID           uint `gorm:"primaryKey;autoIncrement"`
	ProductID    uint `gorm:"not null;index"`
	StockGroupID uint `gorm:"not null;index"`

	Product    *Product                     `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;" json:"-"`
	StockGroup *stockgroupmodels.StockGroup `gorm:"foreignKey:StockGroupID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;" json:"-"`
}
