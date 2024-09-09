package classes

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetStudentCountByClassIds(classIds []primitive.ObjectID) (map[primitive.ObjectID]int64, error) {
	classColl := dataSource.GetCollection("classes")

	filter := bson.M{
		"_id":       bson.M{"$in": classIds},
		"isDeleted": false,
	}

	cursor, err := classColl.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	result := make(map[primitive.ObjectID]int64)

	for cursor.Next(context.Background()) {
		var class classEntity.Class
		if err := cursor.Decode(&class); err != nil {
			return nil, err
		}

		result[class.ID] = int64(len(class.Students))
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
