package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetActiveTaskCountByClassIds(classIds []primitive.ObjectID) (map[primitive.ObjectID]int, error) {
	taskColl := dataSource.GetCollection("task")

	filter := bson.M{
		"classId":    bson.M{"$in": classIds},
		"taskStatus": "active",
	}

	cursor, err := taskColl.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	result := make(map[primitive.ObjectID]int)

	for cursor.Next(context.Background()) {
		var task taskentity.Task

		if err := cursor.Decode(&task); err != nil {
			return nil, err
		}

		classId := task.ClassID
		result[classId]++
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
