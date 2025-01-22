package complaintEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ComplaintEntity struct {
	ID        primitive.ObjectID `bson:"_id"`
	Complaint string             `bson:"complaint"`
	UserId    primitive.ObjectID `bson:"userId"`
	TaskId    primitive.ObjectID `bson:"taskId"`
	CreatedAt time.Time          `bson:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}
