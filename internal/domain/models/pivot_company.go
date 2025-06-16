// internal/domain/models/pivot_company.go
package models

import companymodels "gitlab.com/whodo-projects/saas/whodo-api-companies/shared/models"

type ProductsCompanies struct {
	ID        uint `gorm:"primaryKey;autoIncrement"`
	ProductID uint `gorm:"not null;index"`
	CompanyID uint `gorm:"not null;index"`

	Product *Product               `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;" json:"-"`
	Company *companymodels.Company `gorm:"foreignKey:CompanyID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;" json:"-"`
}
