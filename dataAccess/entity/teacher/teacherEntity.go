package teacherEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Teacher struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	FirstName    string             `bson:"firstName"`
	LastName     string             `bson:"lastName"`
	Academy      string             `bson:"academy"`
	CreatedAt    time.Time          `bson:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt"`
	Grade        string             `bson:"grade"`
	Password     string             `bson:"password"`
	ProfileImage string             `bson:"profileImage"`
	Email        string             `bson:"email"`
	Phone        Phone              `bson:"phone"`
}
type Phone struct {
	DialCode string `bson:"dialCode"`
	Number   string `bson:"number"`
}
