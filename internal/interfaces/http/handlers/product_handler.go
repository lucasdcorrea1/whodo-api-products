package handlers

import (
	"log"
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/permissions"

	"github.com/gin-gonic/gin"
	auth "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gorm.io/gorm"
)

type ProductHandler struct {
	productUseCase        *usecases.ProductsUseCase
	db                    *gorm.DB
	permissionService     *auth.PermissionService
	productStockGroupRepo repository.ProductStockGroupRepository

	importXLSXUseCase *usecases.ImportProductsXLSXUseCase
	exportXLSXUseCase *usecases.ExportProductsXLSXUseCase
}

func NewProductHandler(
	productUseCase *usecases.ProductsUseCase,
	db *gorm.DB,
	permissionService *auth.PermissionService,
	productStockGroupRepo repository.ProductStockGroupRepository,
	importXLSX *usecases.ImportProductsXLSXUseCase,
	exportXLSX *usecases.ExportProductsXLSXUseCase,
) *ProductHandler {
	return &ProductHandler{
		productUseCase:        productUseCase,
		db:                    db,
		permissionService:     permissionService,
		productStockGroupRepo: productStockGroupRepo,
		importXLSXUseCase:     importXLSX,
		exportXLSXUseCase:     exportXLSX,
	}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para criar produto"})
		return
	}

	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := h.db.Begin()
	if err := tx.Create(&product).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar produto"})
		return
	}
	pivot := models.ProductsCompanies{ProductID: product.ID, CompanyID: uint(*sessUser.CompanyID)}
	if err := tx.Create(&pivot).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao vincular produto à empresa"})
		return
	}
	tx.Commit()
	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}
	products, err := h.productUseCase.GetProductsByCompany(uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(id), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	product, err := h.productUseCase.GetProduct(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	log.Printf("Usuário autenticado: ID=%d, CompanyID=%v", sessUser.ID, sessUser.CompanyID)

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)

	log.Printf("Permissão EDIT_PRODUCT para user %d: %v, erro: %v", sessUser.ID, ok, err)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para editar produto"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(id), uint(*sessUser.CompanyID))

	log.Printf("Produto pertence à empresa do usuário? %v (Produto ID=%d, Empresa ID=%d)", belongs, id, *sessUser.CompanyID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	product.ID = uint(id)
	if err := h.productUseCase.UpdateProduct(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para excluir produto"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(id), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	if err := h.productUseCase.DeleteProduct(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Produto excluído com sucesso"})
}

func (h *ProductHandler) CreateProductImage(c *gin.Context) {
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para criar imagem de produto"})
		return
	}

	productIdStr := c.Param("id")
	productId, err := strconv.ParseUint(productIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}

	// Correção aplicada: verificar pertencimento ANTES de operar
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(productId), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	var image models.ProductImage
	if err := c.ShouldBindJSON(&image); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	image.ProductID = uint(productId)
	if err := h.productUseCase.CreateProductImage(&image); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, image)
}

func (h *ProductHandler) UpdateProductImage(c *gin.Context) {
	imageIdStr := c.Param("image_id")
	imageId, err := strconv.ParseUint(imageIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de imagem inválido"})
		return
	}

	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	var image models.ProductImage
	if err := c.ShouldBindJSON(&image); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	image.ID = uint(imageId)

	// Correção aplicada: verificar pertencimento ANTES de operar
	belongs, err := h.productUseCase.ProductBelongsToCompany(image.ProductID, uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	if err := h.productUseCase.UpdateProductImage(&image); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, image)
}

func (h *ProductHandler) DeleteProductImage(c *gin.Context) {
	imageIdStr := c.Param("image_id")
	imageId, err := strconv.ParseUint(imageIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de imagem inválido"})
		return
	}

	// Obter imagem antes de verificar permissões
	image, err := h.productUseCase.GetProductImage(uint(imageId))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Imagem não encontrada"})
		return
	}

	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para excluir imagem de produto"})
		return
	}

	// Correção aplicada: verificar pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(image.ProductID, uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	if err := h.productUseCase.DeleteProductImage(uint(imageId)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Imagem excluída com sucesso"})
}

func (h *ProductHandler) GetProductSEO(c *gin.Context) {
	productIdStr := c.Param("id")
	productId, err := strconv.ParseUint(productIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(productId), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	seo, err := h.productUseCase.GetProductSEO(uint(productId))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, seo)
}

func (h *ProductHandler) CreateOrUpdateProductSEO(c *gin.Context) {
	productIdStr := c.Param("id")
	productId, err := strconv.ParseUint(productIdStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(productId), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	var seo models.ProductSEO
	if err := c.ShouldBindJSON(&seo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	seo.ProductID = uint(productId)
	if err := h.productUseCase.CreateOrUpdateProductSEO(&seo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, seo)
}

func (h *ProductHandler) UpdateProductCategories(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de produto inválido"})
		return
	}
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	// Correção aplicada: tratar erro da verificação de permissão
	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.EDIT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para atualizar categorias"})
		return
	}

	// Correção aplicada: tratar erro da verificação de pertencimento
	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(id), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar empresa do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	var payload struct {
		CategoryIDs []uint `json:"category_ids"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.productUseCase.UpdateProductCategories(uint(id), payload.CategoryIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Categorias do produto atualizadas com sucesso"})
}

func (h *ProductHandler) GetProductStockGroups(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	belongs, err := h.productUseCase.ProductBelongsToCompany(uint(id), uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar vínculo do produto"})
		return
	}
	if !belongs {
		c.JSON(http.StatusForbidden, gin.H{"error": "Produto não pertence à empresa"})
		return
	}

	links, err := h.productStockGroupRepo.FindByProductIDWithPreload(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar vínculos de estoque"})
		return
	}

	var stockGroups []any
	for _, link := range links {
		if link.StockGroup != nil {
			stockGroups = append(stockGroups, link.StockGroup)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"product_id":   id,
		"stock_groups": stockGroups,
	})
}

func (h *ProductHandler) ExportProductsXLSX(c *gin.Context) {
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.VIEW_REPORT_PRODUCT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para exportar produtos XLSX"})
		return
	}

	data, filename, err := h.exportXLSXUseCase.Execute(uint(*sessUser.CompanyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao exportar produtos: " + err.Error()})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (h *ProductHandler) ImportProductsXLSX(c *gin.Context) {
	sessUser, err := h.permissionService.GetUser(c)
	if err != nil || sessUser.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado ou sem empresa"})
		return
	}

	ok, err := h.permissionService.HasPermission(sessUser.ID, permissions.PRODUCT_XLSX)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para importar produtos XLSX"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo não enviado"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao abrir arquivo"})
		return
	}
	defer src.Close()

	tempPath := "/tmp/" + file.Filename
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar temporário"})
		return
	}

	overwriteStr := c.PostForm("overwrite")
	overwrite := overwriteStr == "true"

	result, execErr := h.importXLSXUseCase.Execute(tempPath, uint(*sessUser.CompanyID), overwrite)

	if execErr != nil {
		// ⚠️ Importação falhou por erros críticos — mas ainda assim queremos exibir os erros detalhados
		c.JSON(http.StatusBadRequest, gin.H{
			"error":          "Erros críticos impedem a importação",
			"details":        execErr.Error(),
			"errors":         result.Errors,
			"inserted":       result.Inserted,
			"updated":        result.Updated,
			"insertedTitles": result.InsertedTitles,
			"updatedDetails": result.UpdatedDetails,
			"newCategories":  result.NewCategories,
			"imagesUploaded": result.ImagesUploaded,
			"imagesMissing":  result.ImagesMissing,
		})
		return
	}

	// ✅ Importação bem-sucedida
	c.JSON(http.StatusOK, gin.H{
		"message":        "Importação finalizada",
		"inserted":       result.Inserted,
		"updated":        result.Updated,
		"errors":         result.Errors,
		"insertedTitles": result.InsertedTitles,
		"updatedDetails": result.UpdatedDetails,
		"newCategories":  result.NewCategories,
		"imagesUploaded": result.ImagesUploaded,
		"imagesMissing":  result.ImagesMissing,
	})
}
