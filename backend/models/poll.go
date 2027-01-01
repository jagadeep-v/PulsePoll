package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type PollOption struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int64  `bson:"votes" json:"votes"`
}

type Poll struct {
	ID         bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Question   string        `bson:"question" json:"question"`
	Options    []PollOption  `bson:"options" json:"options"`
	CreatedBy  bson.ObjectID `bson:"createdBy" json:"createdBy"`
	IsActive   bool          `bson:"isActive" json:"isActive"`
	TotalVotes int64         `bson:"totalVotes" json:"totalVotes"`
	CreatedAt  time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type CreatePollRequest struct {
	Question string   `json:"question" binding:"required,min=5,max=300"`
	Options  []string `json:"options" binding:"required,min=2,max=10,dive,required,max=200"`
}

type VoteRequest struct {
	OptionID string `json:"optionId" binding:"required"`
	VoterID  string `json:"voterId" binding:"required,max=128"`
}
