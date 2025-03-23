package v1

import (
	"GoModuleProducts/internal/application/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, productController *usecases.ProductsUseCase) {
	RegisterProductRoutes(router, productController)
}
