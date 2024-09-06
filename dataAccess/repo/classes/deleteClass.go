package classes

import (
	"blabber/dataAccess/dataSource"

	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
)

func DeleteClassInDB(filter bson.M, update bson.M) error {

	_, err := dataSource.GetCollection("classes").UpdateOne(context.Background(), filter, update)
	if err != nil {
		return fmt.Errorf("failed to update class data in MongoDB: %v", err)
	}

	return nil
}
