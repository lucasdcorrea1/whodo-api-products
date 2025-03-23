package repositories

import (
	"GoModuleProducts/internal/domain/models"
	"GoModuleProducts/internal/domain/repository"
	"GoModuleProducts/internal/persistence/database"
	"fmt"
	"time"
)

type ProductRepositoryImpl struct{}

func NewProductRepository() repository.ProductRepository {
	return &ProductRepositoryImpl{}
}

// Implementação do FindByID
func (r *ProductRepositoryImpl) FindByID(id uint) (*models.Product, error) {
	db := database.GetDB()
	var product models.Product
	if err := db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepositoryImpl) FindBySKU(sku string) (*models.Product, error) {
	db := database.GetDB()
	var product models.Product
	if err := db.Where("sku = ?", sku).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepositoryImpl) FindAll() ([]models.Product, error) {
	db := database.GetDB()
	var products []models.Product
	err := db.Preload("SEO").Preload("Categories").Preload("Images").Find(&products).Error
	return products, err
}

func (r *ProductRepositoryImpl) SearchProducts(search string) ([]models.Product, error) {
	db := database.GetDB()
	var products []models.Product

	if search == "" {
		if err := db.Find(&products).Error; err != nil {
			return nil, err
		}
		return products, nil
	}

	likeQuery := fmt.Sprintf("%%%s%%", search)
	if err := db.Where("sku LIKE ? OR title LIKE ?", likeQuery, likeQuery).
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepositoryImpl) SearchProductsWithPagination(search, filterCategory, filterColor, filterSize string, page int, limit int) ([]models.Product, int, error) {
	db := database.GetDB()
	var products []models.Product
	var totalCount int64

	query := db.Model(&models.Product{}).Joins("LEFT JOIN stock_groups sg ON sg.id = products.stock_group_id")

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

// PASSAR PARA CAMADA DE APLICATION
func (r *ProductRepositoryImpl) Create(product *models.Product) error {
	if product.PublishedAt == nil {
		product.PublishedAt = new(time.Time)
		*product.PublishedAt = time.Now()
	}
	db := database.GetDB()
	return db.Create(product).Error
}

func (r *ProductRepositoryImpl) Update(product *models.Product) error {
	db := database.GetDB()
	tx := db.Begin()

	// ==========================
	// Atualização das Imagens
	// ==========================
	// 1. Carrega as imagens atuais
	var currentImages []models.ProductImage
	if err := tx.Model(product).Association("Images").Find(&currentImages); err != nil {
		tx.Rollback()
		return err
	}

	// 2. Filtra as imagens válidas do payload (com URL preenchida)
	var validImages []models.ProductImage
	for _, img := range *product.Images {
		if img.URL != "" {
			img.ProductID = product.ID // Garante que o ProductID está definido
			validImages = append(validImages, img)
		}
	}

	// 3. Cria um mapa com os IDs das imagens válidas
	validImageIDs := make(map[uint]bool)
	for _, img := range validImages {
		if img.ID != 0 {
			validImageIDs[img.ID] = true
		}
	}

	// 4. Remove as imagens que estão no banco e não foram enviadas no payload
	for _, curImg := range currentImages {
		if curImg.ID != 0 && !validImageIDs[curImg.ID] {
			if err := tx.Model(product).Association("Images").Delete(&curImg); err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// 5. Atualiza a associação "Images"
	if err := tx.Model(product).Association("Images").Replace(validImages); err != nil {
		tx.Rollback()
		return err
	}

	// ==========================
	// Atualização das Categorias
	// ==========================
	// 1. Carrega as categorias atuais
	var currentCategories []models.Category
	if err := tx.Model(product).Association("Categories").Find(&currentCategories); err != nil {
		tx.Rollback()
		return err
	}

	// 2. Filtra as categorias válidas do payload
	var validCategories []models.Category
	if product.Categories != nil {
		for _, cat := range *product.Categories {
			// Considere válida se tiver ID; se necessário, pode incluir lógica para criação de novas categorias
			if cat.ID != 0 {
				validCategories = append(validCategories, cat)
			}
		}
	}

	// 3. Cria um mapa com os IDs das categorias válidas
	validCatIDs := make(map[int64]bool)
	for _, cat := range validCategories {
		if cat.ID != 0 {
			validCatIDs[cat.ID] = true
		}
	}

	// 4. Remove as categorias atuais que não estão no payload
	for _, curCat := range currentCategories {
		if curCat.ID != 0 && !validCatIDs[curCat.ID] {
			if err := tx.Model(product).Association("Categories").Delete(&curCat); err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// 5. Atualiza a associação "Categories"
	if err := tx.Model(product).Association("Categories").Replace(validCategories); err != nil {
		tx.Rollback()
		return err
	}

	// 6. Salva o produto
	if err := tx.Save(product).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *ProductRepositoryImpl) Delete(id uint) error {
	db := database.GetDB()
	return db.Delete(&models.Product{}, id).Error
}

// ----- Métodos para Imagens -----
func (r *ProductRepositoryImpl) CreateProductImage(image *models.ProductImage) error {
	db := database.GetDB()
	return db.Create(image).Error
}

func (r *ProductRepositoryImpl) UpdateProductImage(image *models.ProductImage) error {
	db := database.GetDB()
	return db.Save(image).Error
}

func (r *ProductRepositoryImpl) DeleteProductImage(id uint) error {
	db := database.GetDB()
	return db.Delete(&models.ProductImage{}, id).Error
}

// ----- Métodos para SEO -----
func (r *ProductRepositoryImpl) GetProductSEO(productId uint) (*models.ProductSEO, error) {
	db := database.GetDB()
	var seo models.ProductSEO
	if err := db.Where("product_id = ?", productId).First(&seo).Error; err != nil {
		return nil, err
	}
	return &seo, nil
}

func (r *ProductRepositoryImpl) CreateProductSEO(seo *models.ProductSEO) error {
	db := database.GetDB()
	return db.Create(seo).Error
}

func (r *ProductRepositoryImpl) UpdateProductSEO(seo *models.ProductSEO) error {
	db := database.GetDB()
	return db.Save(seo).Error
}

// ----- Outros métodos (BulkUpdate, FindByStockGroupID, etc.) permanecem...

func (r *ProductRepositoryImpl) BulkUpdateStockGroup(productIDs []int64, stockGroupID uint) error {
	db := database.GetDB()
	return db.Model(&models.Product{}).Where("id IN ?", productIDs).Update("stock_group_id", stockGroupID).Error
}

func (r *ProductRepositoryImpl) UpdateProductCategories(productID uint, categoryIDs []uint) error {
	db := database.GetDB()

	// Busca o produto
	var product models.Product
	if err := db.First(&product, productID).Error; err != nil {
		return err
	}

	// Busca as categorias correspondentes aos IDs informados
	var categories []models.Category
	if err := db.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
		return err
	}

	// Atualiza a associação (Replace: remove as existentes e adiciona as novas)
	if err := db.Model(&product).Association("Categories").Replace(categories); err != nil {
		return err
	}

	return nil
}
