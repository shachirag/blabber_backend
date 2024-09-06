package student

import (
	"blabber/dataAccess/dataSource"
	teacherEntity "blabber/dataAccess/entity/studentEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetStudentByPhoneNumber(phoneNumber, dialCode string) (*teacherEntity.Student, error) {

	studentColl := dataSource.GetCollection("student")
	filter := bson.M{"phone.number": phoneNumber, "phone.dialCode": dialCode}
	studentData := teacherEntity.Student{}
	err := studentColl.FindOne(context.Background(), filter).Decode(&studentData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &studentData, nil
}
