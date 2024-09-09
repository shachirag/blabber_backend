package classes

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetClassById(classId primitive.ObjectID) (*classEntity.Class, error) {
	classesColl := dataSource.GetCollection("classes")
	filter := bson.M{"_id": classId}
	classData := classEntity.Class{}
	err := classesColl.FindOne(context.Background(), filter).Decode(&classData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &classData, nil
}
