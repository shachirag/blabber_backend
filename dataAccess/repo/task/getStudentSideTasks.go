package task

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func FetchStudentsSideTasksFromDB(page, limit int, studentId primitive.ObjectID) ([]taskentity.Task, int64, error) {

	ctx := context.Background()

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"updatedAt": -1})

	// classIds, err := GetClassIdsByStudentId(studentId)
	// if err != nil {
	// 	return nil, 0, err
	// }

	// if len(classIds) == 0 {
	// 	return []taskentity.Task{}, 0, nil
	// }

	// currentTime := time.Now().UTC()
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
		// "dueDate":   bson.M{"$gt": currentTime},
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

func GetClassIdsByStudentId(studentId primitive.ObjectID) ([]primitive.ObjectID, error) {
	classColl := dataSource.GetCollection("classes")

	filter := bson.M{
		"students": bson.M{
			"$elemMatch": bson.M{
				"id": studentId,
			},
		},
		"isDeleted": false,
	}

	cursor, err := classColl.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var classIds []primitive.ObjectID

	for cursor.Next(context.Background()) {
		var class classEntity.Class
		if err := cursor.Decode(&class); err != nil {
			return nil, err
		}

		classIds = append(classIds, class.ID)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return classIds, nil
}
