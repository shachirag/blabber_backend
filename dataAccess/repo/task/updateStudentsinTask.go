package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"blabber/dataAccess/repo/student"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddStudentsToTask(ctx context.Context, taskId primitive.ObjectID, studentIDs []primitive.ObjectID) error {

	studentsData, err := student.GetStudentsByIds(studentIDs)
	if err != nil || len(studentsData) == 0 {
		return err
	}

	var students []taskentity.Students
	for _, studentData := range studentsData {
		students = append(students, taskentity.Students{
			Id:        studentData.ID,
			FirstName: studentData.FirstName,
			LastName:  studentData.LastName,
			Image:     studentData.ProfileImage,
			Status:    "pending",
		})
	}

	filter := bson.M{"_id": taskId}
	update := bson.M{
		"$addToSet": bson.M{
			"students": bson.M{
				"$each": students,
			},
		},
	}

	_, err = dataSource.GetCollection("task").UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
