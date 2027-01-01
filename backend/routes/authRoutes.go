package routes

import (
	"net/http"

	"pulsepoll/controllers"
	"pulsepoll/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(router *gin.Engine) {
	auth := router.Group("/api/auth")

	auth.POST("/signup", controllers.Signup)
	auth.POST("/login", controllers.Login)

	auth.GET("/me", middleware.AuthMiddleware(),
		func(c *gin.Context) {
			userID, _ := c.Get("userID")

			c.JSON(http.StatusOK, gin.H{
				"message": "Authenticated successfully",
				"userId":  userID,
			})
		})
}
