package main

import (
	"context"
	"log"
	"os"

	"github.com/aldi-ardyansah/wargareport-backend/internal/config"
	"github.com/aldi-ardyansah/wargareport-backend/internal/middleware"
	"github.com/aldi-ardyansah/wargareport-backend/internal/router"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found; using environment variables")
	}

	pool, err := config.DbConn()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("database connection failed:", err)
	}

	server := gin.Default()

	server.Use(middleware.CORS())
	server.Static("/public", "./public")

	// Swagger documentation
	server.StaticFile("/openapi.yaml", "./openapi.yaml")
	server.Static("/documentation", "./docs")

	router.Setup(server, pool)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "9000"
	}

	if err := server.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
