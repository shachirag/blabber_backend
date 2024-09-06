package commonModels

import (
	studentEntity "blabber/dataAccess/entity/studentEntity"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StudentModel struct {
	ID           primitive.ObjectID `json:"_id,omitempty"`
	FirstName    string             `json:"firstName"`
	LastName     string             `json:"lastName"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
	ProfileImage string             `json:"profileImage"`
	Email        string             `json:"email"`
	Phone        Phone              `json:"phone"`
	Role         string             `json:"role"`
}

func StudentEntityToModel(entity *studentEntity.Student) *StudentModel {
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
		Role: "student",
	}
}
