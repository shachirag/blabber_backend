package student

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllTasks(teacherId primitive.ObjectID) ([]*taskentity.Task, error) {
	tasksColl := dataSource.GetCollection("tasks")
	filter := bson.M{"teacherId": teacherId}

	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})

	cursor, err := tasksColl.Find(context.Background(), filter, opts)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(context.Background())

	var tasks []*taskentity.Task
	for cursor.Next(context.Background()) {
		var task taskentity.Task
		if err := cursor.Decode(&tasks); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if len(tasks) == 0 {
		return nil, utility.ErrNotFound
	}
	return tasks, nil
}
