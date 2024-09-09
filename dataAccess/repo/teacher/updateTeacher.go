package teacher

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func UpdateTeacherInDB(ctx context.Context, filter bson.M, update bson.M) error {

	updateRes, err := dataSource.GetCollection("teacher").UpdateOne(context.Background(), filter, update)
	if err != nil {
		return fmt.Errorf("failed to update teacher data in MongoDB: %v", err)
	}

	if updateRes.MatchedCount == 0 {
		return fmt.Errorf("no teacher found")
	}

	return nil
}
