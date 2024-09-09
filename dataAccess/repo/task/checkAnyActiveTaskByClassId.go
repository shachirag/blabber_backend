package task

import (
	"blabber/dataAccess/dataSource"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CheckActivTaskByClassId(classId primitive.ObjectID) error {

	taskColl := dataSource.GetCollection("task")

	filter := bson.M{
		"classId":    classId,
		"isDeleted":  false,
		"taskStatus": "active",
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
