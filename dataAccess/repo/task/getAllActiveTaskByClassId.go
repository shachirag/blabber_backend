package task

import (
	taskentity "blabber/dataAccess/entity/taskEntity"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetAllActiveTaskByClassId(classId primitive.ObjectID) ([]*taskentity.Task, error) {

	// teacherColl := dataSource.GetCollection("task")
	// // Define the filter to find the document with the given phone number and dial code
	// filter := bson.M{"classId": classId,status:"active"}
	// taskData := taskentity.Task{}
	// err := teacherColl.Find(context.Background(), filter).Decode(&taskData)
	// if err != nil {
	// 	if err == mongo.ErrNoDocuments {
	// 		return nil, utility.ErrNotFound
	// 	}
	// 	return nil, err
	// }

	return nil, nil
}
