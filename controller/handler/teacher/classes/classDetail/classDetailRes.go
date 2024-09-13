package classDetail

import (
	classEntity "blabber/dataAccess/entity/classEntity"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetClassDetailRes struct {
	Status         bool                `json:"status"`
	DevMessage     string              `json:"devMessage"`
	DisplayMessage string              `json:"displayMessage"`
	Data           ClassDetailResponse `json:"data"`
}

type ClassDetailResponse struct {
	ID        primitive.ObjectID `json:"_id"`
	ClassName string             `json:"className"`
	Grade     string             `json:"grade"`
	Students  []Students         `json:"students" `
	ClassIcon string             `json:"classIcon"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
}

type Students struct {
	Id        primitive.ObjectID `bson:"id"`
	FirstName string             `bson:"firstName"`
	LastName  string             `bson:"lastName"`
	Image     string             `bson:"image"`
}

func convertTaskEntityToResponse(classEntity classEntity.Class) ClassDetailResponse {

	var studentsList []Students
	for _, student := range classEntity.Students {

		studentData := Students{
			Id:        student.Id,
			FirstName: student.FirstName,
			LastName:  student.LastName,
			Image:     student.Image,
		}
		studentsList = append(studentsList, studentData)
	}

	return ClassDetailResponse{
		ID:        classEntity.ID,
		ClassName: classEntity.ClassName,
		ClassIcon: classEntity.ClassIcon,
		CreatedAt: classEntity.CreatedAt,
		Grade:     classEntity.Grade,
		Students:  studentsList,
		UpdatedAt: classEntity.UpdatedAt,
	}
}
