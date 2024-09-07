package teacher

import (
	"blabber/dataAccess/dataSource"
	teacherEntity "blabber/dataAccess/entity/teacher"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetTeacherByPhoneNumber(phoneNumber, dialCode string) (*teacherEntity.Teacher, error) {

	teacherColl := dataSource.GetCollection("teacher")
	filter := bson.M{"phone.number": phoneNumber, "phone.dialCode": dialCode}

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
