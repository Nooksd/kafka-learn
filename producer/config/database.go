package config

import (
	"log"
	"os"

	"producer/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase() error {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN environment variable is required")
	}

	log.Printf("Tentando conectar ao banco com DSN: %s", dsn)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	if err = sqlDB.Ping(); err != nil {
		return err
	}

	log.Println("Database connected successfully")
	
	return runMigrations()
}

func runMigrations() error {
	log.Println("Running database migrations...")
	
	err := DB.AutoMigrate(
		&models.Outbox{},
	)
	
	if err != nil {
		log.Printf("Failed to run migrations: %v", err)
		return err
	}
	
	log.Println("Migrations completed successfully")
	return nil
}