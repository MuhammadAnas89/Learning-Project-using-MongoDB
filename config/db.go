package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectDB() *mongo.Client {

	connectionString := "mongodb+srv://muhammadanaskhalid13_db_user:1234567890@cluster0.39h0jw7.mongodb.net/"
	clientOptions := options.Client().ApplyURI(connectionString)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Connection mein masla aa gaya: ", err)
	}
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Ping fail ho gaya (Internet ya Password check karein): ", err)
	}

	fmt.Println("Zabardast! Golang MongoDB Atlas se connect ho gaya hai!")

	return client
}

func GetCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	return client.Database("Bytes").Collection(collectionName)

}
