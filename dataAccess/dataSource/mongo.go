package dataSource

import (
	"context"
	"errors"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/gridfs"
	"go.mongodb.org/mongo-driver/mongo/options"
	// "go.mongodb.org/mongo-driver/mongo/gridfs"
	// "go.mongodb.org/mongo-driver/mongo/options"
	// "go.mongodb.org/mongo-driver/mongo/gridfs"
)

var (
	mongoClient *mongo.Client
	Ctx         = context.Background()
	dbName      string
)

func StartMongoDB() error {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		return errors.New("Must set 'MONGODB_URI' environment variable")
	}

	database := os.Getenv("DATABASE")
	if database == "" {
		return errors.New("Must set 'DATABASE' environment variable")
	} else {
		dbName = database
	}

	var err error
	mongoClient, err = mongo.Connect(Ctx, options.Client().ApplyURI(uri))

	if err != nil {
		panic(err)
	}
	return nil
}

func CloseMongoDB() {
	err := mongoClient.Disconnect(Ctx)
	if err != nil {
		panic(err)
	}
}

func GetBucket() *gridfs.Bucket {
	bucket, err := gridfs.NewBucket(mongoClient.Database(dbName))
	if err != nil {
		panic(err)
	}
	return bucket
}

func GetCollection(col string) *mongo.Collection {
	return mongoClient.Database(dbName).Collection(col)
}

func GetMongoClient() *mongo.Client {
	return mongoClient
}
