package commonModels

import (
	teacherEntity "blabber/dataAccess/entity/teacher"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TeacherModel struct {
	ID                     primitive.ObjectID `json:"_id,omitempty"`
	FirstName              string             `json:"firstName"`
	LastName               string             `json:"lastName"`
	Academy                string             `json:"academy"`
	CreatedAt              time.Time          `json:"createdAt"`
	UpdatedAt              time.Time          `json:"updatedAt"`
	ProfileImage           string             `json:"profileImage"`
	Email                  string             `json:"email"`
	Phone                  Phone              `json:"phone"`
	Role                   string             `json:"role"`
	IsImagePasswordPresent bool               `json:"isImagePasswordPresent"`
}
type Phone struct {
	DialCode string `json:"dialCode"`
	Number   string `json:"number"`
}

func TeacherEntityToModel(entity *teacherEntity.Teacher) *TeacherModel {

	isImagePasswordPresent := false
	if entity.ProfileImage != "" && entity.Password != "" {
		isImagePasswordPresent = true
	}

	return &TeacherModel{
		ID:           entity.ID,
		FirstName:    entity.FirstName,
		LastName:     entity.LastName,
		Academy:      entity.Academy,
		CreatedAt:    entity.CreatedAt,
		UpdatedAt:    entity.UpdatedAt,
		ProfileImage: entity.ProfileImage,
		Email:        entity.Email,
		Phone: Phone{
			DialCode: entity.Phone.DialCode,
			Number:   entity.Phone.Number,
		},
		Role:                   "teacher",
		IsImagePasswordPresent: isImagePasswordPresent,
	}
}
