package task

import (
	"blabber/dataAccess/dataSource"
	taskEntity "blabber/dataAccess/entity/taskEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetTaskById(taskId primitive.ObjectID) (*taskEntity.Task, error) {

	taskColl := dataSource.GetCollection("task")
	// Define the filter to find the document with the given phone number and dial code
	filter := bson.M{"_id": taskId}
	taskData := taskEntity.Task{}
	err := taskColl.FindOne(context.Background(), filter).Decode(&taskData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &taskData, nil
}
