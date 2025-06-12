package main

import (
	"log"
	"net/http"

	databaseHandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/middleware"
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	authrepositories "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/repositories"
	authusecases "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/app"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/websocket/hub"
	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/persistence/repositories"
	v1 "gitlab.com/whodo-projects/saas/whodo-api/products/internal/presentation/controllers/v1"

	_ "gitlab.com/whodo-projects/saas/whodo-api/products/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	app.LoadEnv()

	// 🔌 Inicializa DB compartilhado
	databaseHandler.InitDB()
	db := databaseHandler.GetDB()
	db.Config.DisableForeignKeyConstraintWhenMigrating = true

	// 🔨 Migrações
	migrator := db.Migrator()
	migrator.CreateTable(&models.Product{})
	migrator.CreateTable(&models.ProductSEO{})
	migrator.CreateTable(&models.ProductImage{})
	migrator.CreateTable(&models.Variant{})
	migrator.CreateTable(&models.ProductCategory{})
	migrator.CreateTable(&models.Tag{})
	migrator.CreateTable(&models.ProductTag{})
	migrator.CreateTable(&models.Inventory{})
	migrator.CreateTable(&models.ProductsCompanies{}) // ⬅️ nova tabela pivô

	migrator.CreateIndex(&models.Product{}, "idx_product_name")
	migrator.CreateIndex(&models.Variant{}, "idx_variant_product_id")
	migrator.CreateIndex(&models.ProductCategory{}, "idx_product_category_product_id")
	migrator.CreateIndex(&models.ProductCategory{}, "idx_product_category_category_id")
	migrator.CreateIndex(&models.ProductTag{}, "idx_product_tag_product_id")
	migrator.CreateIndex(&models.ProductTag{}, "idx_product_tag_tag_id")
	migrator.CreateIndex(&models.Inventory{}, "idx_inventory_stock_group_id")
	migrator.CreateIndex(&models.ProductsCompanies{}, "idx_products_companies_product_id") // ⬅️ novo index
	migrator.CreateIndex(&models.ProductsCompanies{}, "idx_products_companies_company_id") // ⬅️ novo index

	// 🌐 Router + Middleware
	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 🧠 Repositórios e use cases do AUTH (usado no PermissionService)
	userRepo := authrepositories.NewUserRepository()
	roleRepo := authrepositories.NewRoleRepository()
	userUC := authusecases.NewUserUseCase(userRepo)
	roleUC := authusecases.NewRoleUseCase(roleRepo)
	permissionService := permissions.NewPermissionService(userUC, roleUC)

	// 🧠 Product UseCase
	productRepo := repositories.NewProductRepository(db)
	productUseCase := usecases.NewProductsUseCase(productRepo)

	// 🔐 Auth
	authMiddleware := middleware.AuthMiddleware(app.GetJwtSecret(), zap.NewExample())

	// 📡 WebSocket
	h := hub.NewHub()
	go h.Run()

	// 🚀 Rotas
	v1.RegisterProductRoutes(r, productUseCase, h, authMiddleware, db, permissionService)

	// 🏁 Start server
	log.Println("API is running on port 8035")
	if err := r.Run(":8035"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
