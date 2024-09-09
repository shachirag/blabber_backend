package task

import (
	"blabber/dataAccess/dataSource"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpdateTaskInDBWithFilters(sessCtx mongo.SessionContext, filter bson.M, update bson.M, arrayFilters []bson.M) error {
	collection := dataSource.GetCollection("task")
	arrayFiltersInterface := make([]interface{}, len(arrayFilters))
	for i, filter := range arrayFilters {
		arrayFiltersInterface[i] = filter
	}
	updateOptions := options.Update().SetArrayFilters(options.ArrayFilters{
		Filters: arrayFiltersInterface,
	}).SetUpsert(true)

	_, err := collection.UpdateOne(sessCtx, filter, update, updateOptions)
	return err
}
