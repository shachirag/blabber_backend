package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func FetchTasksFromDB(page, limit int, classId primitive.ObjectID, taskStatus string) ([]taskentity.Task, int64, error) {

	ctx := context.Background()

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"updatedAt": -1})

	filter := bson.M{
		"classId":   classId,
		"isDeleted": false,
	}

	currentTime := time.Now().UTC()
	if taskStatus == "active" {
		filter["taskStatus"] = "active"
		filter["dueDate"] = bson.M{"$gt": currentTime}
	} else if taskStatus == "ended" {
		filter["$or"] = []bson.M{
			{"taskStatus": "ended"},
			{
				"taskStatus": "active",
				"dueDate":    bson.M{"$lte": currentTime},
			},
		}
	}

	cursor, err := dataSource.GetCollection("task").Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var tasks []taskentity.Task
	for cursor.Next(ctx) {
		var task taskentity.Task
		if err := cursor.Decode(&task); err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, task)
	}

	totalCount, err := dataSource.GetCollection("task").CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, totalCount, nil
}
