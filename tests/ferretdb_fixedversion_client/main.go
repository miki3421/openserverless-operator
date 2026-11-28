package main

import (
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"time"
)

func main() {
	if len(os.Args) != 3 {
		panic("usage: client seed|verify key")
	}
	mode, key := os.Args[1], os.Args[2]
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(os.Getenv("FERRET_TEST_URL")))
	if err != nil {
		panic(err)
	}
	defer client.Disconnect(context.Background())
	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}
	coll := client.Database("advsecurity").Collection("retained")
	if mode == "seed" {
		_, err = coll.InsertOne(ctx, bson.M{"key": key, "value": "retained-value"})
		if err != nil {
			panic(err)
		}
	} else if mode != "verify" {
		panic("unknown mode")
	}
	var result bson.M
	if err := coll.FindOne(ctx, bson.M{"key": key}).Decode(&result); err != nil {
		panic(err)
	}
	if result["value"] != "retained-value" {
		panic(fmt.Sprintf("wrong value: %v", result))
	}
	count, err := coll.CountDocuments(ctx, bson.M{"key": key})
	if err != nil || count != 1 {
		panic(fmt.Sprintf("count=%d error=%v", count, err))
	}
	fmt.Printf("%s: ping, find and count passed\n", mode)
}
