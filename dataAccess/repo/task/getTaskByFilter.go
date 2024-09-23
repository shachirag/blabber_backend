package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetTaskByFilter(filter bson.M) (*taskentity.Task, error) {
	var task taskentity.Task

	err := dataSource.GetCollection("task").FindOne(context.Background(), filter).Decode(&task)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &task, nil
}
