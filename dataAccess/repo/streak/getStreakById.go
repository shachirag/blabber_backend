package streak

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/streakEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetStreakById(ctx context.Context, studentId primitive.ObjectID) (*streakEntity.Streak, error) {

	streakColl := dataSource.GetCollection("streak")
	filter := bson.M{"studentId": studentId}
	streakData := streakEntity.Streak{}
	err := streakColl.FindOne(context.Background(), filter).Decode(&streakData)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, utility.ErrNotFound
		}
		return nil, err
	}

	return &streakData, nil
}
