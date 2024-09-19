package studentEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Phone struct {
	DialCode string `bson:"dialCode"`
	Number   string `bson:"number"`
}

type Student struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Email        string             `bson:"email"`
	FirstName    string             `bson:"firstName"`
	LastName     string             `bson:"lastName"`
	Phone        Phone              `bson:"phone"`
	TeacherId    primitive.ObjectID `bson:"teacherId"`
	Grade        string             `bson:"grade"`
	Password     string             `bson:"password"`
	ProfileImage string             `bson:"profileImage"`
	CreatedAt    time.Time          `bson:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt"`
}
