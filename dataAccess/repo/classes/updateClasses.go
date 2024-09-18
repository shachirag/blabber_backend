package classes

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func UpdateClassesInDB(ctx context.Context, filter bson.M, update bson.M) error {

	updateRes, err := dataSource.GetCollection("studentss").UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update class data in MongoDB: %v", err)
	}

	if updateRes.MatchedCount == 0 {
		return fmt.Errorf("no class found")
	}

	return nil
}
