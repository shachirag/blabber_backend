package task

import (
	taskentity "blabber/dataAccess/entity/taskEntity"
	"time"
)

func FilterUpcomingTasks(entities []taskentity.Task) []taskentity.Task {
	var upcomingTasks []taskentity.Task
	currentTime := time.Now().UTC()

	for _, entity := range entities {
		if entity.DueDate.After(currentTime) {
			upcomingTasks = append(upcomingTasks, entity)
		}
	}
	return upcomingTasks
}
