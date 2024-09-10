package misc

import (
	"blabber/dataAccess/dataSource"
	miscEntity "blabber/dataAccess/entity/misc"
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetTaskTopicDocument() (*miscEntity.TaskTopicsMiscEntity, error) {
	filter := bson.M{
		"_id": "taskTopics",
	}

	collection := dataSource.GetCollection("misc")

	var taskTopicsMisc miscEntity.TaskTopicsMiscEntity

	err := collection.FindOne(context.TODO(), filter).Decode(&taskTopicsMisc)
	if err == mongo.ErrNoDocuments {
		return nil, errors.New("task topics document not found")
	} else if err != nil {
		return nil, err
	}

	return &taskTopicsMisc, nil
}
