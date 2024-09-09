package streak

import (
	"blabber/dataAccess/dataSource"
	streakEntity "blabber/dataAccess/entity/streakEntity"

	"go.mongodb.org/mongo-driver/mongo"
)

func InsertManyStreakData(sessCtx mongo.SessionContext, streaks []streakEntity.Streak) (*mongo.InsertManyResult, error) {

	docs := make([]interface{}, len(streaks))
	for i, streak := range streaks {
		docs[i] = streak
	}

	return dataSource.GetCollection("streak").InsertMany(sessCtx, docs)
}
