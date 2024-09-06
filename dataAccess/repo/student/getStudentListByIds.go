package student

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/studentEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetStudentsByIds(studentIds []primitive.ObjectID) ([]*studentEntity.Student, error) {
	studentColl := dataSource.GetCollection("student")
	filter := bson.M{"_id": bson.M{"$in": studentIds}}

	cursor, err := studentColl.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var students []*studentEntity.Student

	for cursor.Next(context.Background()) {
		var student studentEntity.Student
		if err := cursor.Decode(&student); err != nil {
			return nil, err
		}
		students = append(students, &student)
	}

	if len(students) == 0 {
		return nil, utility.ErrNotFound
	}

	return students, nil
}
