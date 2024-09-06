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

	teacherColl := dataSource.GetCollection("student")
	// Define the filter to find the document with the given phone number and dial code
	filter := bson.M{"_id": studentId}
	studentData := studentEntity.Student{}
	err := teacherColl.FindOne(context.Background(), filter).Decode(&studentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &studentData, nil
}
