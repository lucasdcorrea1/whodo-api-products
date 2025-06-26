package repositories

import (
	"fmt"
	"time"

	categorymodels "gitlab.com/whodo-projects/saas/whodo-api-categories/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
	"gorm.io/gorm"
)

type ProductRepositoryImpl struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repository.ProductRepository {
	return &ProductRepositoryImpl{db: db}
}

func (r *ProductRepositoryImpl) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	if err := r.db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepositoryImpl) FindBySKU(sku string) (*models.Product, error) {
	var product models.Product
	if err := r.db.Where("sku = ?", sku).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepositoryImpl) FindAll() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Preload("SEO").Preload("Categories").Preload("Images").Find(&products).Error
	return products, err
}

func (r *ProductRepositoryImpl) SearchProducts(search string) ([]models.Product, error) {
	var products []models.Product

	if search == "" {
		if err := r.db.Find(&products).Error; err != nil {
			return nil, err
		}
		return products, nil
	}

	likeQuery := fmt.Sprintf("%%%s%%", search)
	if err := r.db.Where("sku LIKE ? OR title LIKE ?", likeQuery, likeQuery).
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepositoryImpl) SearchProductsWithPagination(search, filterCategory, filterColor, filterSize string, page int, limit int) ([]models.Product, int, error) {
	var products []models.Product
	var totalCount int64

	query := r.db.Model(&models.Product{}).Joins("LEFT JOIN stock_groups sg ON sg.id = products.stock_group_id")

	if search != "" {
		likeQuery := fmt.Sprintf("%%%s%%", search)
		query = query.Where("products.sku LIKE ? OR products.title LIKE ?", likeQuery, likeQuery)
	}

	if filterCategory != "" {
		query = query.Where("sg.category LIKE ?", fmt.Sprintf("%%%s%%", filterCategory))
	}

	if filterColor != "" {
		query = query.Where("sg.color LIKE ?", fmt.Sprintf("%%%s%%", filterColor))
	}

	if filterSize != "" {
		query = query.Where("sg.size LIKE ?", fmt.Sprintf("%%%s%%", filterSize))
	}

	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Preload("SEO").
		Preload("Images").
		Preload("Variants").
		Preload("Categories").
		Preload("Tags").
		Limit(limit).Offset(offset).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, int(totalCount), nil
}

func (r *ProductRepositoryImpl) Create(product *models.Product) error {
	if product.PublishedAt == nil {
		product.PublishedAt = new(time.Time)
		*product.PublishedAt = time.Now()
	}
	return r.db.Create(product).Error
}

func (r *ProductRepositoryImpl) Update(product *models.Product) error {
	tx := r.db.Begin()

	var currentImages []models.ProductImage
	if err := tx.Model(product).Association("Images").Find(&currentImages); err != nil {
		tx.Rollback()
		return err
	}

	var validImages []models.ProductImage
	if product.Images != nil {
		for _, img := range *product.Images {
			if img.URL != "" {
				img.ProductID = product.ID
				validImages = append(validImages, img)
			}
		}
	}

	validImageIDs := make(map[uint]bool)
	for _, img := range validImages {
		if img.ID != 0 {
			validImageIDs[img.ID] = true
		}
	}

	for _, curImg := range currentImages {
		if curImg.ID != 0 && !validImageIDs[curImg.ID] {
			if err := tx.Model(product).Association("Images").Delete(&curImg); err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	if len(validImages) > 0 {
		if err := tx.Model(product).Association("Images").Replace(validImages); err != nil {
			tx.Rollback()
			return err
		}
	} else {
		if err := tx.Model(product).Association("Images").Clear(); err != nil {
			tx.Rollback()
			return err
		}
	}

	var currentCategories []categorymodels.Category
	if err := tx.Model(product).Association("Categories").Find(&currentCategories); err != nil {
		tx.Rollback()
		return err
	}

	var validCategories []categorymodels.Category
	if product.Categories != nil {
		for _, cat := range *product.Categories {
			if cat.ID != 0 {
				validCategories = append(validCategories, cat)
			}
		}
	}

	validCatIDs := make(map[int64]bool)
	for _, cat := range validCategories {
		if cat.ID != 0 {
			validCatIDs[cat.ID] = true
		}
	}

	for _, curCat := range currentCategories {
		if curCat.ID != 0 && !validCatIDs[curCat.ID] {
			if err := tx.Model(product).Association("Categories").Delete(&curCat); err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	if len(validCategories) > 0 {
		if err := tx.Model(product).Association("Categories").Replace(validCategories); err != nil {
			tx.Rollback()
			return err
		}
	} else {
		if err := tx.Model(product).Association("Categories").Clear(); err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Save(product).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *ProductRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *ProductRepositoryImpl) CreateProductImage(image *models.ProductImage) error {
	return r.db.Create(image).Error
}

func (r *ProductRepositoryImpl) UpdateProductImage(image *models.ProductImage) error {
	return r.db.Save(image).Error
}

func (r *ProductRepositoryImpl) DeleteProductImage(id uint) error {
	return r.db.Delete(&models.ProductImage{}, id).Error
}

// ----- Métodos para SEO -----
func (r *ProductRepositoryImpl) GetProductSEO(productId uint) (*models.ProductSEO, error) {
	var seo models.ProductSEO
	if err := r.db.Where("product_id = ?", productId).First(&seo).Error; err != nil {
		return nil, err
	}
	return &seo, nil
}

func (r *ProductRepositoryImpl) CreateProductSEO(seo *models.ProductSEO) error {
	return r.db.Create(seo).Error
}

func (r *ProductRepositoryImpl) UpdateProductSEO(seo *models.ProductSEO) error {
	return r.db.Save(seo).Error
}

func (r *ProductRepositoryImpl) BulkUpdateStockGroup(productIDs []int64, stockGroupID uint) error {
	return r.db.Model(&models.Product{}).Where("id IN ?", productIDs).Update("stock_group_id", stockGroupID).Error
}

func (r *ProductRepositoryImpl) UpdateProductCategories(productID uint, categoryIDs []uint) error {

	var product models.Product
	if err := r.db.First(&product, productID).Error; err != nil {
		return err
	}

	var categories []categorymodels.Category
	if err := r.db.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
		return err
	}

	if err := r.db.Model(&product).Association("Categories").Replace(categories); err != nil {
		return err
	}

	return nil
}

func (r *ProductRepositoryImpl) FindByCompanyID(companyID uint) ([]models.Product, error) {
	var products []models.Product
	if err := r.db.
		Joins("JOIN products_companies pc ON pc.product_id = products.id").
		Where("pc.company_id = ?", companyID).
		Preload("SEO").
		Preload("Images").
		Preload("Variants").
		Preload("Categories").
		Preload("Tags").
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepositoryImpl) CheckCompanyOwnership(productID uint, companyID uint) (bool, error) {
	var count int64
	err := r.db.
		Table("products_companies").
		Where("product_id = ? AND company_id = ?", productID, companyID).
		Count(&count).Error

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ProductRepositoryImpl) GetProductImage(imageID uint) (*models.ProductImage, error) {
	var image models.ProductImage
	if err := r.db.First(&image, imageID).Error; err != nil {
		return nil, err
	}
	return &image, nil
}

func (r *ProductRepositoryImpl) LinkProductToCompany(productID uint, companyID uint) error {
	pivot := models.ProductsCompanies{
		ProductID: productID,
		CompanyID: companyID,
	}
	return r.db.Create(&pivot).Error
}
