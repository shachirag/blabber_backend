package streakEntity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Streak struct {
	Id            primitive.ObjectID `bson:"_id"`
	StudentId     primitive.ObjectID `bson:"studentId"`
	CurrentStreak int64              `bson:"currentStreak"`
	BestStreak    int64              `bson:"bestStreak"`
	CreatedAt     time.Time          `bson:"createdAt"`
	UpdatedAt     time.Time          `bson:"updatedAt"`
}
