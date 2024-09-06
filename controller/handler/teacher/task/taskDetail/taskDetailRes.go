package taskDetail

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetTasksDetailRes struct {
	Status         bool                `json:"status"`
	DevMessage     string              `json:"devMessage"`
	DisplayMessage string              `json:"displayMessage"`
	Data           TasksDetailResponse `json:"data"`
}

type TasksDetailResponse struct {
	ID         primitive.ObjectID `json:"id"`
	Attributes string             `json:"attributes"`
	CreatedAt  time.Time          `json:"createdAt"`
	DueDate    time.Time          `json:"dueDate"`
	Duration   string             `json:"duration"`
	Name       string             `json:"name"`
	UpdatedAt  time.Time          `json:"updatedAt"`
	Vocab      []string           `json:"vocab"`
	TaskStatus string             `json:"taskStatus"`
}
