package student

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/studentEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetStudentById(studentId primitive.ObjectID) (*studentEntity.Student, error) {

	studentColl := dataSource.GetCollection("student")
	filter := bson.M{"_id": studentId}
	studentData := studentEntity.Student{}
	err := studentColl.FindOne(context.Background(), filter).Decode(&studentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &studentData, nil
}
