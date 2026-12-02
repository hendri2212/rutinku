package main

import (
	"default/internal/models"
	"default/internal/routes"
	"default/internal/seeds"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := normalizeMySQLDSN(os.Getenv("DATABASE_URL"))
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}
	if err := db.Exec("SET time_zone = '+00:00'").Error; err != nil {
		log.Printf("warning: failed to set DB session time zone to UTC: %v", err)
	}
	return db
}

func normalizeMySQLDSN(raw string) string {
	parts := strings.SplitN(raw, "?", 2)
	if len(parts) != 2 {
		return raw + "?parseTime=true&loc=UTC"
	}

	queryValues, err := url.ParseQuery(parts[1])
	if err != nil {
		return raw
	}
	if queryValues.Get("parseTime") == "" {
		queryValues.Set("parseTime", "true")
	}
	if queryValues.Get("loc") == "" {
		queryValues.Set("loc", "UTC")
	}

	return parts[0] + "?" + queryValues.Encode()
}

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, relying on environment variables")
	}

	gin.SetMode(os.Getenv("GIN_MODE"))

	db := InitDB()

	// Auto migrate
	db.AutoMigrate(
		&models.Family{},
		&models.User{},
		&models.Plan{},
		&models.Subscription{},
		&models.Task{},
		&models.TaskSchedule{},
		&models.TaskInstance{},
		&models.TaskClaim{},
		&models.TaskCompletion{},
		&models.TaskAttachment{},
		&models.CompletionAttachment{},
		&models.RewardCatalog{},
		&models.TaskRewardRule{},
		&models.RewardRedemption{},
		&models.DirectRewardGrant{},
		&models.WalletLedger{},
	)

	// Seed data
	seeds.SeedAll(db)

	router := gin.Default()
	routes.SetupRoutes(router, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(router.Run(":" + port))
}
