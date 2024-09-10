package student

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/studentEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func FetchStudentsFromDB(page, limit int, serachByName string, teacherId primitive.ObjectID) ([]studentEntity.Student, int64, error) {

	ctx := context.Background()

	skip := (page - 1) * limit
	findOptions := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit)).SetSort(bson.M{"updatedAt": -1})

	filter := bson.M{
		"teacherId": teacherId,
	}

	if serachByName != "" {
		filter["firstName"] = bson.M{"$regex": serachByName, "$options": "i"}
	}

	cursor, err := dataSource.GetCollection("student").Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var students []studentEntity.Student
	for cursor.Next(ctx) {
		var student studentEntity.Student
		if err := cursor.Decode(&student); err != nil {
			return nil, 0, err
		}
		students = append(students, student)
	}

	totalCount, err := dataSource.GetCollection("student").CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return students, totalCount, nil
}
