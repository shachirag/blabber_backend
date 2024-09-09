package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchStudentsSideTasksWithouPaginationFromDB(studentId primitive.ObjectID) ([]taskentity.Task, error) {

	ctx := context.Background()

	// classIds, err := GetClassIdsByStudentId(studentId)
	// if err != nil {
	// 	return nil, err
	// }

	// if len(classIds) == 0 {
	// 	return []taskentity.Task{}, nil
	// }

	currentTime := time.Now().UTC()
	filter := bson.M{
		// "classId":    bson.M{"$in": classIds},
		// "taskStatus":    "active",
		"students": bson.M{
			"$elemMatch": bson.M{
				"id":     studentId,
				"status": "pending",
			},
		},
		"isDeleted": false,
		"dueDate":   bson.M{"$gt": currentTime},
	}

	cursor, err := dataSource.GetCollection("task").Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var tasks []taskentity.Task
	for cursor.Next(ctx) {
		var task taskentity.Task
		if err := cursor.Decode(&task); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}
