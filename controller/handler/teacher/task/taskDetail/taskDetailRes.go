package taskDetail

import (
	taskentity "blabber/dataAccess/entity/taskEntity"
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
	ID                    primitive.ObjectID   `json:"id"`
	TaskTopic             string               `json:"taskTopic"`
	TaskIcon              string               `json:"taskIcon"`
	CreatedAt             time.Time            `json:"createdAt"`
	DueDate               time.Time            `json:"dueDate"`
	Duration              string               `json:"duration"`
	Name                  string               `json:"name"`
	UpdatedAt             time.Time            `json:"updatedAt"`
	Vocab                 []string             `json:"vocab"`
	ClassAssignTo         string               `json:"classAssignTo"`
	ClassIcon             string               `json:"classIcon"`
	TaskStatus            string               `json:"taskStatus"`
	TotalStudents         int64                `json:"totalStudents"`
	CompletedTaskStudents int64                `json:"completedTaskStudents"`
	CompletetionStatus    []CompletetionStatus `json:"completetionStatus"`
}

type CompletetionStatus struct {
	ID        primitive.ObjectID `json:"id"`
	FirstName string             `json:"firstName"`
	LastName  string             `json:"lastName"`
	Image     string             `json:"image"`
	Status    string             `json:"status"`
}

func convertTaskEntityToResponse(taskEntity taskentity.Task) TasksDetailResponse {

	return TasksDetailResponse{
		ID:         taskEntity.ID,
		TaskTopic:  taskEntity.TaskTopic,
		TaskIcon:   taskEntity.TaskIcon,
		CreatedAt:  taskEntity.CreatedAt,
		DueDate:    taskEntity.DueDate,
		Duration:   taskEntity.Duration,
		Name:       taskEntity.Name,
		UpdatedAt:  taskEntity.UpdatedAt,
		Vocab:      taskEntity.Vocab,
		TaskStatus: taskEntity.TaskStatus,
	}
}
