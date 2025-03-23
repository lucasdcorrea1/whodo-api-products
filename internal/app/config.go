package app

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	wd, err := os.Getwd()
	if err != nil {
		log.Println("Erro ao obter diretório de trabalho:", err)
	}
	log.Println("Diretório de trabalho:", wd)

	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found, using system environment variables.")
	} else {
		log.Println(".env file loaded successfully.")
	}
}

func GetAccessToken() string {
	return os.Getenv("ASAAS_ACCESS_TOKEN")
}

func GetShopifyToken() string {
	return os.Getenv("SHOPIFY_TOKEN")
}

func GetSecretToken() string {
	return os.Getenv("JWT_SECRET")
}

func GetSecretTokenURL() string {
	return os.Getenv("JWT_API_VALIDATOR_URL")
}

func GetShopifyURL() string {
	return os.Getenv("SHOPIFY_URL")
}

func GetShopifyAPIVersion() string {
	return os.Getenv("SHOPIFY_API_VERSION")
}

func GetShopifyLimit() int {
	limit := os.Getenv("SHOPIFY_LIMIT")
	if limit == "" {
		return 250
	}
	l, err := strconv.Atoi(limit)
	if err != nil {
		log.Fatalf("Invalid SHOPIFY_LIMIT value: %s", limit)
	}
	return l
}

// GetDBConnectionString retorna a string de conexão com o banco
func GetDBConnectionString() string {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("Database connection string (DB_DSN) is not set in the environment.")
	}
	return dsn
}

func GetCorsOrigin() string {
	return os.Getenv("CORS_ORIGIN")
}

func GetDSNDatabase() string {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	dbname := os.Getenv("DB_NAME")

	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, host, dbname)
}

func GetJwtSecret() string {
	return os.Getenv("JWT_SECRET")
}

func GetJwtIssuer() string {
	return os.Getenv("JWT_ISSUER")
}

func GetJwtAudience() string {
	return os.Getenv("JWT_AUDIENCE")
}
