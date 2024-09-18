package classes

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	"blabber/utility"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetAllClassesByTeacherId(teacherId primitive.ObjectID) ([]*classEntity.Class, error) {
	classColl := dataSource.GetCollection("classes")
	filter := bson.M{"teacherId": teacherId, "isDeleted": false}

	collation := &options.Collation{
		Locale: "en",  
		Strength: 1,   
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "className", Value: 1}}).
		SetCollation(collation)

	cursor, err := classColl.Find(context.Background(), filter, opts)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(context.Background())

	var classes []*classEntity.Class
	for cursor.Next(context.Background()) {
		var class classEntity.Class
		if err := cursor.Decode(&class); err != nil {
			return nil, err
		}
		classes = append(classes, &class)
	}
	if len(classes) == 0 {
		return nil, utility.ErrNotFound
	}
	return classes, nil
}
