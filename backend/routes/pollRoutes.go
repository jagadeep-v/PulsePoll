package routes

import (
	"pulsepoll/controllers"
	"pulsepoll/middleware"

	"github.com/gin-gonic/gin"
)

func PollRoutes(router *gin.Engine) {
	polls := router.Group("/api/polls")

	polls.Use(middleware.AuthMiddleware())

	{
		polls.POST("", controllers.CreatePoll)
		polls.GET("", controllers.GetMyPolls)
		polls.GET("/:id", controllers.GetPollByID)
		polls.DELETE("/:id", controllers.DeletePoll)
	}
}
