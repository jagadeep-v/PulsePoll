package controllers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"pulsepoll/config"
	"pulsepoll/models"
	"pulsepoll/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreatePoll(c *gin.Context) {
	var request models.CreatePollRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll question or options",
		})
		return
	}

	userID := c.MustGet("userID").(bson.ObjectID)

	question := strings.TrimSpace(request.Question)

	if len([]rune(question)) < 5 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Question is too short",
		})
		return
	}

	pollOptions := make([]models.PollOption, 0)
	seen := make(map[string]bool)

	for _, option := range request.Options {
		text := strings.TrimSpace(option)
		key := strings.ToLower(text)

		if text == "" || seen[key] {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Options must be non-empty and unique",
			})
			return
		}

		seen[key] = true

		pollOptions = append(pollOptions, models.PollOption{
			ID:    bson.NewObjectID().Hex(),
			Text:  text,
			Votes: 0,
		})
	}

	now := time.Now().UTC()

	poll := models.Poll{
		ID:         bson.NewObjectID(),
		Question:   question,
		Options:    pollOptions,
		CreatedBy:  userID,
		IsActive:   true,
		TotalVotes: 0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("polls")

	_, err := collection.InsertOne(ctx, poll)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create poll",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Poll created successfully",
		"poll":    poll,
	})
}

func GetMyPolls(c *gin.Context) {
	userID := c.MustGet("userID").(bson.ObjectID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("polls")

	cursor, err := collection.Find(
		ctx,
		bson.M{"createdBy": userID},
		options.Find().SetSort(bson.D{
			{Key: "createdAt", Value: -1},
		}),
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve polls",
		})
		return
	}

	defer cursor.Close(ctx)

	polls := make([]models.Poll, 0)

	if err := cursor.All(ctx, &polls); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to decode polls",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"polls": polls,
		"total": len(polls),
	})
}

func GetPollByID(c *gin.Context) {
	pollID, err := bson.ObjectIDFromHex(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	userID := c.MustGet("userID").(bson.ObjectID)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := config.GetCollection("polls")

	var poll models.Poll

	err = collection.FindOne(ctx, bson.M{
		"_id":       pollID,
		"createdBy": userID,
	}).Decode(&poll)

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

	c.JSON(http.StatusOK, gin.H{
		"poll": poll,
	})
}

func DeletePoll(c *gin.Context) {
	pollID, err := bson.ObjectIDFromHex(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	userID := c.MustGet("userID").(bson.ObjectID)

	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 10*time.Second,
	)
	defer cancel()

	collection := config.GetCollection("polls")

	result, err := collection.DeleteOne(ctx, bson.M{
		"_id":       pollID,
		"createdBy": userID,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete poll",
		})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Poll not found or access denied",
		})
		return
	}

	// Remove deleted poll from Redis cache
	services.InvalidatePollCache(pollID.Hex())

	c.JSON(http.StatusOK, gin.H{
		"message": "Poll deleted successfully",
	})
}
