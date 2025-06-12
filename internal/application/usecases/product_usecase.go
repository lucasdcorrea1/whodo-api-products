package usecases

import (
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
)

type ProductsUseCase struct {
	ProductRepo repository.ProductRepository
}

func NewProductsUseCase(repo repository.ProductRepository) *ProductsUseCase {
	return &ProductsUseCase{ProductRepo: repo}
}

// Produto principal
func (uc *ProductsUseCase) CreateProduct(product *models.Product) error {
	return uc.ProductRepo.Create(product)
}

func (uc *ProductsUseCase) GetProducts() ([]models.Product, error) {
	return uc.ProductRepo.FindAll()
}

func (uc *ProductsUseCase) GetProduct(id uint) (*models.Product, error) {
	return uc.ProductRepo.FindByID(id)
}

func (uc *ProductsUseCase) UpdateProduct(product *models.Product) error {
	return uc.ProductRepo.Update(product)
}

func (uc *ProductsUseCase) DeleteProduct(id uint) error {
	return uc.ProductRepo.Delete(id)
}

// Imagens do produto
func (uc *ProductsUseCase) CreateProductImage(image *models.ProductImage) error {
	return uc.ProductRepo.CreateProductImage(image)
}

func (uc *ProductsUseCase) UpdateProductImage(image *models.ProductImage) error {
	return uc.ProductRepo.UpdateProductImage(image)
}

func (uc *ProductsUseCase) DeleteProductImage(id uint) error {
	return uc.ProductRepo.DeleteProductImage(id)
}

// SEO do produto (1:1)
func (uc *ProductsUseCase) GetProductSEO(productId uint) (*models.ProductSEO, error) {
	return uc.ProductRepo.GetProductSEO(productId)
}

func (uc *ProductsUseCase) CreateOrUpdateProductSEO(seo *models.ProductSEO) error {
	existing, err := uc.ProductRepo.GetProductSEO(seo.ProductID)
	if err == nil && existing != nil {
		seo.ID = existing.ID
		return uc.ProductRepo.UpdateProductSEO(seo)
	}
	return uc.ProductRepo.CreateProductSEO(seo)
}

func (uc *ProductsUseCase) UpdateProductCategories(productID uint, categoryIDs []uint) error {
	return uc.ProductRepo.UpdateProductCategories(productID, categoryIDs)
}

func (uc *ProductsUseCase) ProductBelongsToCompany(productID uint, companyID uint) (bool, error) {
	return uc.ProductRepo.CheckCompanyOwnership(productID, companyID)
}

func (uc *ProductsUseCase) GetProductImage(imageID uint) (*models.ProductImage, error) {
	return uc.ProductRepo.GetProductImage(imageID)
}

func (uc *ProductsUseCase) GetProductsByCompany(companyID uint) ([]models.Product, error) {
	return uc.ProductRepo.FindByCompanyID(companyID)
}
