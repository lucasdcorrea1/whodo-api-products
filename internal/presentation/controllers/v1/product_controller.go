package v1

import (
	"GoModuleProducts/internal/application/usecases"
	"GoModuleProducts/internal/interfaces/http/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(router *gin.Engine, productUseCase *usecases.ProductsUseCase) {
	handler := handlers.NewProductHandler(productUseCase)

	api := router.Group("/api/v1")
	{
		api.GET("/products", handler.GetProducts)
		// Endpoints do Produto Principal
		api.POST("/products", handler.CreateProduct)
		api.GET("/products/:id", handler.GetProduct)
		api.PUT("/products/:id", handler.UpdateProduct)
		api.DELETE("/products/:id", handler.DeleteProduct)

		// Endpoints para Imagens
		api.POST("/products/:id/images", handler.CreateProductImage)
		api.PUT("/products/:id/images/:image_id", handler.UpdateProductImage)
		api.DELETE("/products/:id/images/:image_id", handler.DeleteProductImage)

		// Endpoints para SEO
		api.GET("/products/:id/seo", handler.GetProductSEO)
		api.POST("/products/:id/seo", handler.CreateOrUpdateProductSEO)

		api.PUT("/products/:id/categories", handler.UpdateProductCategories)
	}
}
