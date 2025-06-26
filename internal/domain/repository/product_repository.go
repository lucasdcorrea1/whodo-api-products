package repository

import "gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"

type ProductRepository interface {
	FindBySKU(sku string) (*models.Product, error)
	FindAll() ([]models.Product, error)
	FindByID(id uint) (*models.Product, error)
	SearchProducts(search string) ([]models.Product, error)
	SearchProductsWithPagination(search, filterCategory, filterColor, filterSize string, page int, limit int) ([]models.Product, int, error)
	BulkUpdateStockGroup(productIDs []int64, stockGroupID uint) error
	// FindByStockGroupID(stockGroupID uint) ([]models.Product, error)
	Create(product *models.Product) error
	Update(product *models.Product) error
	Delete(id uint) error

	// Métodos para imagens
	CreateProductImage(image *models.ProductImage) error
	UpdateProductImage(image *models.ProductImage) error
	DeleteProductImage(id uint) error

	// Métodos para SEO
	GetProductSEO(productId uint) (*models.ProductSEO, error)
	CreateProductSEO(seo *models.ProductSEO) error
	UpdateProductSEO(seo *models.ProductSEO) error
	GetProductImage(imageID uint) (*models.ProductImage, error)
	// NOVO: Atualizar categorias de um produto (relação N:N)
	UpdateProductCategories(productID uint, categoryIDs []uint) error
	// Outros métodos para variantes, categorias, tags, inventário etc. podem ser adicionados conforme necessário.
	CheckCompanyOwnership(productID uint, companyID uint) (bool, error)
	FindByCompanyID(companyID uint) ([]models.Product, error)
	LinkProductToCompany(productID uint, companyID uint) error
}
