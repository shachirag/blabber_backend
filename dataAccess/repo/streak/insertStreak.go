package streak

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/streakEntity"
	"context"
)

func InsertNewStreakInDB(ctx context.Context, newStreak streakEntity.Streak) error {

	streakCollection := dataSource.GetCollection("streak")

	_, err := streakCollection.InsertOne(ctx, newStreak)
	if err != nil {
		return err
	}

	return nil
}
