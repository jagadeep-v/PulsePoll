package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var DB *mongo.Database

func ConnectDB() *mongo.Client {
	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")

	if uri == "" || dbName == "" {
		log.Fatal("MongoDB environment variables are missing")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))

	if err != nil {
		log.Fatal("MongoDB connection failed: ", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 15*time.Second,
	)
	defer cancel()

	err = client.Ping(ctx, readpref.Primary())

	if err != nil {
		log.Fatal("MongoDB ping failed: ", err)
	}

	DB = client.Database(dbName)

	log.Println("MongoDB connected successfully!")

	CreateIndexes()

	return client
}

func CreateIndexes() {
	ctx, cancel := context.WithTimeout(
		context.Background(), 15*time.Second,
	)
	defer cancel()

	userIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "email", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	_, err := DB.Collection("users").Indexes().CreateOne(ctx, userIndex)

	if err != nil {
		log.Fatal("Failed to create email index: ", err)
	}

	voteIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "pollId", Value: 1},
			{Key: "voterId", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	_, err = DB.Collection("votes").Indexes().CreateOne(ctx, voteIndex)

	if err != nil {
		log.Fatal("Failed to create voting index: ", err)
	}

	log.Println("Database indexes created successfully!")
	log.Println("Unique voting index created successfully!")
}

func GetCollection(collectionName string) *mongo.Collection {
	return DB.Collection(collectionName)
}
