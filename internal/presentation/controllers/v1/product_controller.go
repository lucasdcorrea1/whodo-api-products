package v1

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/websocket/hub"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/persistence/repositories"
	"gorm.io/gorm"
)

func RegisterProductRoutes(
	r *gin.Engine,
	productUseCase *usecases.ProductsUseCase,
	h *hub.Hub,
	auth gin.HandlerFunc,
	db *gorm.DB,
	permissionService *permissions.PermissionService,

) {
	productStockGroupRepo := repositories.NewProductStockGroupRepository(db)
	productRepo := repositories.NewProductRepository(db)
	categoryRepo := repositories.NewCategoryRepository()
	importXLSXUseCase := usecases.NewImportProductsXLSXUseCase(productRepo, categoryRepo)
	exportXLSXUseCase := usecases.NewExportProductsXLSXUseCase(productRepo)

	handler := handlers.NewProductHandler(productUseCase, db, permissionService, productStockGroupRepo, importXLSXUseCase, exportXLSXUseCase)

	api := r.Group("/api/v1")
	api.Use(auth)

	api.GET("/products", handler.GetProducts)
	api.POST("/products", handler.CreateProduct)
	api.GET("/products/:id", handler.GetProduct)
	api.PUT("/products/:id", handler.UpdateProduct)
	api.DELETE("/products/:id", handler.DeleteProduct)
	api.POST("/products/:id/images", handler.CreateProductImage)
	api.PUT("/products/:id/images/:image_id", handler.UpdateProductImage)
	api.DELETE("/products/:id/images/:image_id", handler.DeleteProductImage)
	api.GET("/products/:id/seo", handler.GetProductSEO)
	api.POST("/products/:id/seo", handler.CreateOrUpdateProductSEO)
	api.PUT("/products/:id/categories", handler.UpdateProductCategories)
	api.POST("/products/import-xlsx", handler.ImportProductsXLSX)
	api.GET("/products/export-xlsx", handler.ExportProductsXLSX)
}
