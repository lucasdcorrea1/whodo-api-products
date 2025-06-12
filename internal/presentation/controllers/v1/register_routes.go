package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/websocket/hub"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func RegisterRouters(
	r *gin.Engine,
	productUseCase *usecases.ProductsUseCase,
	h *hub.Hub,
	auth gin.HandlerFunc,
	db *gorm.DB,
	permSvc *permissions.PermissionService,
) {
	RegisterProductRoutes(r, productUseCase, h, auth, db, permSvc)
}
