package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"pulsepoll/config"
	"pulsepoll/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file found")
	}

	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("JWT_SECRET is missing or too short")
	}

	client := config.ConnectDB()
	redisClient := config.ConnectRedis()
	defer redisClient.Close()

	defer func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()
		client.Disconnect(ctx)
	}()

	router := gin.Default()

	router.SetTrustedProxies(nil)

	allowedOrigins := []string{
		"http://localhost:5173",
		"http://localhost:4173",
	}

	frontendURL := strings.TrimSpace(
		os.Getenv("FRONTEND_URL"),
	)

	if frontendURL != "" {
		allowedOrigins = append(
			allowedOrigins,
			strings.TrimRight(frontendURL, "/"),
		)
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH",
			"DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin", "Content-Type", "Authorization",
		},
		MaxAge: 12 * time.Hour,
	}))

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to PulsePoll API",
		})
	})

	router.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "PulsePoll backend is running",
		})
	})

	routes.AuthRoutes(router)
	routes.PollRoutes(router)
	routes.VoteRoutes(router)
	routes.WebSocketRoutes(router)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8081"
	}

	log.Println("PulsePoll backend running on port " + port)

	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
