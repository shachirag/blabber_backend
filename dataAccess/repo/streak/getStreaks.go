package streak

import (
	"blabber/dataAccess/dataSource"
	streakEntity "blabber/dataAccess/entity/streakEntity"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetStreaks(sessCtx mongo.SessionContext, filter bson.M) ([]streakEntity.Streak, error) {
	cursor, err := dataSource.GetCollection("streak").Find(sessCtx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(sessCtx)

	var streaks []streakEntity.Streak
	for cursor.Next(sessCtx) {
		var streak streakEntity.Streak
		if err := cursor.Decode(&streak); err != nil {
			return nil, err
		}
		streaks = append(streaks, streak)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return streaks, nil
}
