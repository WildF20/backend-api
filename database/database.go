package database

import (
	"fmt"
	"log"
	"santrikoding/backend-api/config"
	"santrikoding/backend-api/models"

	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {

	dbUser 			:= config.GetEnv("DB_USER", "root")
	dbPass 			:= config.GetEnv("DB_PASS", "")
	dbHost 			:= config.GetEnv("DB_HOST", "localhost")
	dbPort 			:= config.GetEnv("DB_PORT", "3306")
	dbName 			:= config.GetEnv("DB_NAME", "")
	dbConnection 	:= config.GetEnv("DB_CONNECTION", "mysql")

	cfg := config.DBConfig{
		Connection: dbConnection,
		Host:   dbHost,
		Port:   dbPort,
		User:   dbUser,
		Pass:   dbPass,
		Name:   dbName,
	}

	conn := config.BuildConnection(cfg)

	var err error
	DB, err = gorm.Open(conn.Open(conn.DNS), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connected successfully!")

	err = DB.AutoMigrate(&models.User{}) // Tambahkan model lain jika perlu
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	fmt.Println("Database migrated successfully!")
}
