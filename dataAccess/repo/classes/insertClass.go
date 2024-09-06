package classes

import (
	"blabber/dataAccess/dataSource"
	"blabber/dataAccess/entity/classEntity"
	"context"
)

func InsertClassData(classData classEntity.Class) error {
	ctx := context.Background()
	_, err := dataSource.GetCollection("classes").InsertOne(ctx, classData)
	return err
}
