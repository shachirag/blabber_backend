package teacher

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func FetchClassesForStudent(studentId primitive.ObjectID) (*classEntity.Class, error) {
	ctx := context.Background()

	filter := bson.M{
		"students": bson.M{
			"$elemMatch": bson.M{
				"id": studentId,
			},
		},
	}

	var class classEntity.Class
	err := dataSource.GetCollection("classes").FindOne(ctx, filter).Decode(&class)
	if err != nil {
		return nil, err
	}

	return &class, nil
}
