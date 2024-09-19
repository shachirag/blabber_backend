package commonModels

import (
	studentEntity "blabber/dataAccess/entity/studentEntity"
	teacherEntity "blabber/dataAccess/entity/teacher"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StudentModel struct {
	ID                     primitive.ObjectID `json:"_id,omitempty"`
	FirstName              string             `json:"firstName"`
	LastName               string             `json:"lastName"`
	CreatedAt              time.Time          `json:"createdAt"`
	UpdatedAt              time.Time          `json:"updatedAt"`
	ProfileImage           string             `json:"profileImage"`
	Email                  string             `json:"email"`
	Phone                  Phone              `json:"phone"`
	Role                   string             `json:"role"`
	AssignedTeacher        *AssignedTeacher   `json:"assignedTeacher"`
	IsImagePasswordPresent bool               `json:"isImagePasswordPresent"`
}

type AssignedTeacher struct {
	ID           primitive.ObjectID `json:"id"`
	FirstName    string             `json:"firstName"`
	LastName     string             `json:"lastName"`
	ProfileImage string             `json:"profileImage"`
}

func StudentEntityToModel(entity *studentEntity.Student) *StudentModel {

	isImagePasswordPresent := false
	if entity.ProfileImage != "" && entity.Password != "" {
		isImagePasswordPresent = true
	}

	return &StudentModel{
		ID:        entity.ID,
		FirstName: entity.FirstName,
		LastName:  entity.LastName,
		CreatedAt: entity.CreatedAt,

		UpdatedAt:    entity.UpdatedAt,
		ProfileImage: entity.ProfileImage,
		Email:        entity.Email,
		Phone: Phone{
			DialCode: entity.Phone.DialCode,
			Number:   entity.Phone.Number,
		},
		Role:                   "student",
		IsImagePasswordPresent: isImagePasswordPresent,
	}
}

func TeacherEntityToAssignedTeacher(teacher *teacherEntity.Teacher) *AssignedTeacher {
	if teacher == nil {
		return nil
	}
	return &AssignedTeacher{
		ID:           teacher.ID,
		FirstName:    teacher.FirstName,
		LastName:     teacher.LastName,
		ProfileImage: teacher.ProfileImage,
	}
}
