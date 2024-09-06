package teacher

import (
	"blabber/dataAccess/dataSource"
	teacherEntity "blabber/dataAccess/entity/teacher"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetTeacherById(teacherId primitive.ObjectID) (*teacherEntity.Teacher, error) {

	teacherColl := dataSource.GetCollection("teacher")
	// Define the filter to find the document with the given phone number and dial code
	filter := bson.M{"_id": teacherId}
	teacherData := teacherEntity.Teacher{}
	err := teacherColl.FindOne(context.Background(), filter).Decode(&teacherData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &teacherData, nil
}
