package task

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func DeleteTaskInDB(filter bson.M, update bson.M) error {

	_, err := dataSource.GetCollection("task").UpdateOne(context.Background(), filter, update)
	if err != nil {
		return fmt.Errorf("failed to update task data in MongoDB: %v", err)
	}

	return nil
}
