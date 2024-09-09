package task

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func UpdateTasksInDB(ctx context.Context, filter bson.M, update bson.M) error {

	updateRes, err := dataSource.GetCollection("task").UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update task data in MongoDB: %v", err)
	}

	if updateRes.MatchedCount == 0 {
		return fmt.Errorf("no task found")
	}

	return nil
}
