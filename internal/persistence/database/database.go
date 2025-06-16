package database

import (
	"log"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/app"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func InitDB() {

	dsn := app.GetDSNDatabase()
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connected successfully (local).")
}

func GetDB() *gorm.DB {
	return db
}
