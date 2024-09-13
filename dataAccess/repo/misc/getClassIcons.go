package misc

import (
	"blabber/dataAccess/dataSource"
	miscEntity "blabber/dataAccess/entity/misc"
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetClassIconsDocument() (*miscEntity.ClassIconsMiscEntity, error) {
	filter := bson.M{
		"_id": "classIcons",
	}

	collection := dataSource.GetCollection("misc")

	var classIconsMisc miscEntity.ClassIconsMiscEntity

	err := collection.FindOne(context.TODO(), filter).Decode(&classIconsMisc)
	if err == mongo.ErrNoDocuments {
		return nil, errors.New("classIconsMisc document not found")
	} else if err != nil {
		return nil, err
	}

	return &classIconsMisc, nil
}
