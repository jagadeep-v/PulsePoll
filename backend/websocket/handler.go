package websocket

import (
	"context"
	"net/http"
	"os"
	"time"

	"pulsepoll/config"

	"github.com/gin-gonic/gin"
	ws "github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var upgrader = ws.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,

	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		frontendURL := os.Getenv("FRONTEND_URL")

		return origin == "http://localhost:5173" ||
			origin == "http://127.0.0.1:5173" ||
			origin == "http://localhost:4173" ||
			origin == "http://127.0.0.1:4173" ||
			origin == "http://localhost:8081" ||
			origin == "http://127.0.0.1:8081" ||
			(frontendURL != "" && origin == frontendURL)
	},
}

func HandleWebSocket(c *gin.Context) {
	pollID, err := bson.ObjectIDFromHex(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 10*time.Second,
	)
	defer cancel()

	err = config.GetCollection("polls").
		FindOne(ctx, bson.M{"_id": pollID}).Err()

	if err == mongo.ErrNoDocuments {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Poll not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve poll",
		})
		return
	}

	conn, err := upgrader.Upgrade(
		c.Writer, c.Request, nil,
	)

	if err != nil {
		return
	}

	conn.SetReadLimit(1024)

	PollHub.Register(pollID.Hex(), conn)

	defer PollHub.Unregister(pollID.Hex(), conn)

	for {
		_, _, err := conn.ReadMessage()

		if err != nil {
			break
		}
	}
}
