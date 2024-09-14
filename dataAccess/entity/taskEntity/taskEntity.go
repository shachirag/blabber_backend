package taskentity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Task struct {
	ID         primitive.ObjectID `bson:"_id"`
	TaskTopic  string             `bson:"taskTopic"`
	TaskIcon   string             `bson:"taskIcon"`
	ClassID    primitive.ObjectID `bson:"classId"`
	CreatedAt  time.Time          `bson:"createdAt"`
	DueDate    time.Time          `bson:"dueDate"`
	TeacherId  primitive.ObjectID `bson:"teacherId"`
	Duration   string             `bson:"duration"`
	Name       string             `bson:"name"`
	Students   []Students         `bson:"students"`
	IsDeleted  bool               `bson:"isDeleted"`
	UpdatedAt  time.Time          `bson:"updatedAt"`
	Vocab      []string           `bson:"vocab"`
	TaskStatus string             `bson:"taskStatus"`
}

type Students struct {
	Id          primitive.ObjectID `bson:"id"`
	FirstName   string             `bson:"firstName"`
	LastName    string             `bson:"lastName"`
	Image       string             `bson:"image"`
	Status      string             `bson:"status"`
	CompletedAt *time.Time         `bson:"completedAt,omitempty"`
	TaskDetail  *TaskDetail        `bson:"taskDetail,omitempty"`
}

type TaskDetail struct {
	TaskTopic string    `bson:"taskTopic"`
	TaskIcon  string    `bson:"taskIcon"`
	DueDate   time.Time `bson:"dueDate"`
	Duration  string    `bson:"duration"`
	Name      string    `bson:"name"`
	Vocab     []string  `bson:"vocab"`
	UpdatedAt time.Time `bson:"updatedAt"`
}
