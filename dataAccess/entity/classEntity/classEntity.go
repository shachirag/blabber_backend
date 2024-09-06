package classEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Class struct {
	ID        primitive.ObjectID `bson:"_id"`
	ClassName string             `bson:"className"`
	Grade     string             `bson:"grade"`
	Students  []Students         `bson:"students" `
	TeacherID primitive.ObjectID `bson:"teacherId"`
	ClassIcon string             `bson:"classIcon"`
	IsDeleted bool               `bson:"isDeleted"`
	CreatedAt time.Time          `bson:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}
type Students struct {
	Id        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Image     string             `json:"image"`
}
