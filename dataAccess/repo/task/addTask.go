package task

import (
	"blabber/dataAccess/dataSource"
	taskentity "blabber/dataAccess/entity/taskEntity"
	"context"
)

func InsertTaskData(ctx context.Context, taskData taskentity.Task) error {
	_, err := dataSource.GetCollection("task").InsertOne(ctx, taskData)
	return err
}
