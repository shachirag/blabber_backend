package getCalenderData

import (
	taskentity "blabber/dataAccess/entity/taskEntity"
	"time"
)

type GetCalenderResDto struct {
	Status         bool             `json:"status"`
	DevMessage     string           `json:"devMessage"`
	DisplayMessage string           `json:"displayMessage"`
	Data           []GetCalenderRes `json:"data"`
}

type GetCalenderRes struct {
	Date time.Time `json:"date"`
}

func TaskEntityToModel(entities []taskentity.Task) []GetCalenderRes {
	var taskModels []GetCalenderRes
	for _, entity := range entities {
		taskModel := GetCalenderRes{
			Date: entity.DueDate,
		}
		taskModels = append(taskModels, taskModel)
	}
	return taskModels
}
