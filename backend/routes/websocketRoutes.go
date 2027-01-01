package routes

import (
	"pulsepoll/websocket"

	"github.com/gin-gonic/gin"
)

func WebSocketRoutes(router *gin.Engine) {
	router.GET("/ws/polls/:id", websocket.HandleWebSocket)
}
