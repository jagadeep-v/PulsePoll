package routes

import (
	"pulsepoll/controllers"

	"github.com/gin-gonic/gin"
)

func VoteRoutes(router *gin.Engine) {
	public := router.Group("/api/public")

	public.GET("/polls/:id", controllers.GetPublicPoll)
	public.POST("/polls/:id/vote", controllers.SubmitVote)
}
