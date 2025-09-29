package config

import (
	"log"
	"os"
	"todo-app/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase initializes the database connection and performs migrations
func InitDatabase() {
	var err error
	
	// Check for DATABASE_URL environment variable first (your connection string)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Fallback to your specific connection details
		dsn = "host=localhost user=postgres password=Murka7171 dbname=postgres port=4002 sslmode=disable"
		
		// You can still override with individual environment variables
		if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
			dsn = "host=" + dbHost
		}
		if dbUser := os.Getenv("DB_USER"); dbUser != "" {
			dsn += " user=" + dbUser
		}
		if dbPassword := os.Getenv("DB_PASSWORD"); dbPassword != "" {
			dsn += " password=" + dbPassword
		}
		if dbName := os.Getenv("DB_NAME"); dbName != "" {
			dsn += " dbname=" + dbName
		}
		if dbPort := os.Getenv("DB_PORT"); dbPort != "" {
			dsn += " port=" + dbPort
		}
		dsn += " sslmode=disable"
	}

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	err = DB.AutoMigrate(&models.Todo{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database connected successfully!")
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}