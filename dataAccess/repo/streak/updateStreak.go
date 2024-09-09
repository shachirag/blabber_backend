package streak

import (
	"blabber/dataAccess/dataSource"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpdateStreakInDB(sessCtx mongo.SessionContext, filter bson.M, update bson.M) error {
	collection := dataSource.GetCollection("streak")
	updateOptions := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(sessCtx, filter, update, updateOptions)
	return err
}
