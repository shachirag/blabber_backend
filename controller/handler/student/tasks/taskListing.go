package tasks

import (
	taskentity "blabber/dataAccess/entity/taskEntity"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GetTasksRes struct {
	Status         bool         `json:"status"`
	DevMessage     string       `json:"devMessage"`
	DisplayMessage string       `json:"displayMessage"`
	CurrentStreak  int64        `json:"currentStreak"`
	Data           []GetTaskRes `json:"data"`
}

type AddVocabsInDatabaseRes struct {
	Status         bool         `json:"status"`
	DevMessage     string       `json:"devMessage"`
	DisplayMessage string       `json:"displayMessage"`
}


// type TasksPaginationResponse struct {
// 	Total       int          `json:"total"`
// 	PerPage     int          `json:"perPage"`
// 	CurrentPage int          `json:"currentPage"`
// 	TotalPages  int          `json:"totalPages"`
// 	Tasks       []GetTaskRes `json:"tasks"`
// }

type GetTaskRes struct {
	Id        primitive.ObjectID `json:"id"`
	TaskTopic string             `json:"taskTopic"`
	TaskIcon  string             `json:"taskIcon"`
	Name      string             `json:"name"`
	Vocab     []string           `json:"vocab"`
	DueDate   time.Time          `json:"dueDate"`
	Duration  string             `json:"duration"`
}

func TaskEntityToModel(entities []taskentity.Task) []GetTaskRes {
	var taskModels []GetTaskRes
	for _, entity := range entities {
		taskModel := GetTaskRes{
			Id:        entity.ID,
			TaskTopic: entity.TaskTopic,
			TaskIcon:  entity.TaskIcon,
			Vocab:     entity.Vocab,
			Name:      entity.Name,
			DueDate:   entity.DueDate,
			Duration:  entity.Duration,
		}
		taskModels = append(taskModels, taskModel)
	}
	return taskModels
}
