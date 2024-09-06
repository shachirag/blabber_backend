package classEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Class struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ClassName string             `bson:"className"`
	Grade     string             `bson:"grade"`
	Students  []Students         `bson:"students" `
	TeacherID primitive.ObjectID `bson:"teacherId"`
	ClassIcon string             `bson:"classIcon"`
	CreatedAt time.Time          `bson:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}
type Students struct {
	Id   primitive.ObjectID `json:"id"`
	Name string             `json:"name"`
}
