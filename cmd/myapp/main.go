package main

import (
	"log"
	"net/http"

	"GoModuleProducts/internal/app"
	"GoModuleProducts/internal/application/usecases"
	"GoModuleProducts/internal/interfaces/http/handlers/websocket/hub"
	"GoModuleProducts/internal/persistence/database"
	"GoModuleProducts/internal/persistence/repositories"
	v1 "GoModuleProducts/internal/presentation/controllers/v1"

	_ "GoModuleProducts/docs" // Documentação gerada pelo swag

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Carrega as variáveis de ambiente e inicializa o banco de dados
	app.LoadEnv()
	database.InitDB()

	// Cria o router do Gin e configura os middlewares
	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	hubInstance := hub.NewHub()
	go hubInstance.Run()

	productRepo := repositories.NewProductRepository()
	productUseCase := usecases.NewProductsUseCase(productRepo)
	v1.RegisterProductRoutes(r, productUseCase)

	log.Println("API is running on port 8035")
	if err := r.Run(":8035"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
