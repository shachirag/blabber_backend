package vocabEntity

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VocabEntity struct {
	ID         primitive.ObjectID `bson:"_id"`
	Topic      string             `bson:"topic"`
	Image      string             `bson:"image"`
	Vocabulary []Vocabulary       `bson:"vocabulary"`
}

type Vocabulary struct {
	Name        string `bson:"name"`
	Description string `bson:"description"`
}
