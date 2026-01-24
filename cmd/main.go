package main

import (
	"federus/cv-ekajayateknologi/internal/config"
	"federus/cv-ekajayateknologi/internal/model"
	"federus/cv-ekajayateknologi/internal/route"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	router := gin.Default()
	router.Use(gin.Recovery())

	// --- LOAD .ENV IF DEVELOPMENT ---
	if os.Getenv("ENV") != "production" {
		_ = godotenv.Load()
	}

	// --- INIT DB ---
	db, err := config.ConnectDB()
	if err != nil {
		log.Println("Failed to connect to database\nCause: ", err.Error())
		return
	}
	defer db.Close()

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, model.ResponSuccess{
			Success: true,
			Message: "Backend is running boy",
		})
	})

	route.InitRouter(router, db)
	router.Run("localhost:8011")
}
