package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"
)

func InsertTaskData(taskData taskentity.Task) error {
	ctx := context.Background()
	_, err := dataSource.GetCollection("task").InsertOne(ctx, taskData)
	return err
}
