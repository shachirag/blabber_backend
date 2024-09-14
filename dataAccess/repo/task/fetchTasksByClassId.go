package task

import (
	"blabber/dataAccess/dataSource"
	"context"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetTasksByClassId(classID primitive.ObjectID) ([]taskentity.Task, error) {
	var tasks []taskentity.Task

	filter := bson.M{"classId": classID, "isDeleted": false, "taskStatus": "active"}

	cursor, err := dataSource.GetCollection("task").Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var task taskentity.Task
		if err := cursor.Decode(&task); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}