package task

import (
	"blabber/dataAccess/dataSource"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CheckActivTaskByTaskId(taskId primitive.ObjectID) error {

	taskColl := dataSource.GetCollection("task")

	filter := bson.M{
		"_id": taskId,
	}

	count, err := taskColl.CountDocuments(context.Background(), filter)
	if err != nil {
		return err
	}

	if count > 0 {
		return err
	}

	return nil
}
