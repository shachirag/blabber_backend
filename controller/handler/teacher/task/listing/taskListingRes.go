package taskListing

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetTasksPaginationRes struct {
	Status         bool                    `json:"status"`
	DevMessage     string                  `json:"devMessages"`
	DisplayMessage string                  `json:"displayMessage"`
	Data           TasksPaginationResponse `json:"data"`
}

type TasksPaginationResponse struct {
	Total       int          `json:"total"`
	PerPage     int          `json:"perPage"`
	CurrentPage int          `json:"currentPage"`
	TotalPages  int          `json:"totalPages"`
	Tasks       []GetTaskRes `json:"tasks"`
}

type GetTaskRes struct {
	Id                    primitive.ObjectID `json:"id"`
	TaskTopic             string             `json:"taskTopic"`
	TaskIcon              string             `json:"taskIcon"`
	Name                  string             `json:"name"`
	Vocab                 []string           `json:"vocab"`
	DueDate               time.Time          `json:"dueDate"`
	Duration              string             `json:"duration"`
	TotalStudents         int64              `json:"totalStudents"`
	CompletedTaskStudents int64              `json:"completedTaskStudents"`
}
