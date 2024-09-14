package task

import (
	"blabber/dataAccess/dataSource"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func RemoveStudentFromTask(ctx context.Context, taskId, studentId primitive.ObjectID) error {
	filter := bson.M{"_id": taskId}
	update := bson.M{
		"$pull": bson.M{
			"students": bson.M{"id": studentId},
		},
	}

	_, err := dataSource.GetCollection("task").UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
