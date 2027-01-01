package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"pulsepoll/config"
	"pulsepoll/models"
	"pulsepoll/websocket"

	"pulsepoll/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	errPollNotFound  = errors.New("poll not found")
	errPollClosed    = errors.New("poll is closed")
	errInvalidOption = errors.New("invalid voting option")
	errDuplicateVote = errors.New("already voted")
)

func GetPublicPoll(c *gin.Context) {
	pollID, err := bson.ObjectIDFromHex(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	// Check Redis cache first
	if cachedPoll, found := services.GetCachedPoll(
		pollID.Hex(),
	); found {

		c.JSON(http.StatusOK, gin.H{
			"poll": gin.H{
				"id":         cachedPoll.ID,
				"question":   cachedPoll.Question,
				"options":    cachedPoll.Options,
				"isActive":   cachedPoll.IsActive,
				"totalVotes": cachedPoll.TotalVotes,
				"createdAt":  cachedPoll.CreatedAt,
			},
		})
		return
	}

	// Fetch from MongoDB on cache miss
	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 10*time.Second,
	)
	defer cancel()

	var poll models.Poll

	err = config.GetCollection("polls").FindOne(
		ctx,
		bson.M{"_id": pollID},
	).Decode(&poll)

	if errors.Is(err, mongo.ErrNoDocuments) {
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

	// Store results in Redis
	services.CachePoll(poll)

	c.JSON(http.StatusOK, gin.H{
		"poll": gin.H{
			"id":         poll.ID,
			"question":   poll.Question,
			"options":    poll.Options,
			"isActive":   poll.IsActive,
			"totalVotes": poll.TotalVotes,
			"createdAt":  poll.CreatedAt,
		},
	})
}

func SubmitVote(c *gin.Context) {
	pollID, err := bson.ObjectIDFromHex(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid poll ID",
		})
		return
	}

	var request models.VoteRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Option ID and voter ID are required",
		})
		return
	}

	request.OptionID = strings.TrimSpace(request.OptionID)
	request.VoterID = strings.TrimSpace(request.VoterID)

	if request.OptionID == "" || request.VoterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid voting details",
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 20*time.Second,
	)
	defer cancel()

	pollCollection := config.GetCollection("polls")
	voteCollection := config.GetCollection("votes")

	session, err := config.DB.Client().StartSession()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to start voting session",
		})
		return
	}

	defer session.EndSession(context.Background())

	_, err = session.WithTransaction(
		ctx,
		func(txCtx context.Context) (interface{}, error) {

			var poll models.Poll

			err := pollCollection.FindOne(
				txCtx,
				bson.M{"_id": pollID},
			).Decode(&poll)

			if errors.Is(err, mongo.ErrNoDocuments) {
				return nil, errPollNotFound
			}

			if err != nil {
				return nil, err
			}

			if !poll.IsActive {
				return nil, errPollClosed
			}

			validOption := false

			for _, option := range poll.Options {
				if option.ID == request.OptionID {
					validOption = true
					break
				}
			}

			if !validOption {
				return nil, errInvalidOption
			}

			vote := models.Vote{
				ID:        bson.NewObjectID(),
				PollID:    pollID,
				OptionID:  request.OptionID,
				VoterID:   request.VoterID,
				CreatedAt: time.Now().UTC(),
			}

			_, err = voteCollection.InsertOne(txCtx, vote)

			if mongo.IsDuplicateKeyError(err) {
				return nil, errDuplicateVote
			}

			if err != nil {
				return nil, err
			}

			result, err := pollCollection.UpdateOne(
				txCtx,
				bson.M{
					"_id":        pollID,
					"isActive":   true,
					"options.id": request.OptionID,
				},
				bson.M{
					"$inc": bson.M{
						"options.$.votes": 1,
						"totalVotes":      1,
					},
					"$set": bson.M{
						"updatedAt": time.Now().UTC(),
					},
				},
			)

			if err != nil {
				return nil, err
			}

			if result.ModifiedCount == 0 {
				return nil, errors.New("poll update failed")
			}

			return nil, nil
		},
	)

	switch {
	case errors.Is(err, errPollNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Poll not found",
		})

	case errors.Is(err, errPollClosed):
		c.JSON(http.StatusConflict, gin.H{
			"error": "This poll is closed",
		})

	case errors.Is(err, errInvalidOption):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid voting option",
		})

	case errors.Is(err, errDuplicateVote):
		c.JSON(http.StatusConflict, gin.H{
			"error": "You have already voted in this poll",
		})

	case err != nil:
		log.Println("Vote transaction failed:", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to submit vote",
		})

	default:

		// Remove outdated Redis cache
		services.InvalidatePollCache(pollID.Hex())

		// Broadcast updated results
		BroadcastPollResults(pollID)

		c.JSON(http.StatusOK, gin.H{
			"message": "Vote submitted successfully",
		})
	}
}

// Retrieve and broadcast updated poll results
func BroadcastPollResults(pollID bson.ObjectID) {

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	var poll models.Poll

	err := config.GetCollection("polls").FindOne(
		ctx,
		bson.M{"_id": pollID},
	).Decode(&poll)

	if err != nil {
		log.Println("Failed to retrieve broadcast results:", err)
		return
	}

	message := gin.H{
		"type":       "poll_update",
		"pollId":     poll.ID.Hex(),
		"question":   poll.Question,
		"options":    poll.Options,
		"totalVotes": poll.TotalVotes,
		"isActive":   poll.IsActive,
		"updatedAt":  poll.UpdatedAt,
	}

	websocket.PollHub.Broadcast(
		pollID.Hex(),
		message,
	)

	log.Printf(
		"Poll results broadcast: %s | Total votes: %d",
		pollID.Hex(),
		poll.TotalVotes,
	)
}
