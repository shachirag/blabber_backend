package student

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func UpdateStudentInDB(ctx context.Context, filter bson.M, update bson.M) error {

	updateRes, err := dataSource.GetCollection("student").UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update student data in MongoDB: %v", err)
	}

	if updateRes.MatchedCount == 0 {
		return fmt.Errorf("no student found")
	}

	return nil
}
