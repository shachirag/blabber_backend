package taskentity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Task struct {
	ID         primitive.ObjectID `bson:"_id,omitempty"`
	Attributes []string           `bson:"attributes"`
	ClassID    primitive.ObjectID `bson:"classId"`
	CreatedAt  time.Time          `bson:"createdAt"`
	DueDate    time.Time          `bson:"dueDate"`
	Duration   string             `bson:"duration"`
	Name       string             `bson:"name"`
	UpdatedAt  time.Time          `bson:"updatedAt"`
	Vocab      []string           `bson:"vocab"`
	TaskStatus string             `bson:"taskStatus"`
}
