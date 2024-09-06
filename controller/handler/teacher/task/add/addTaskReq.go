package addTask

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddTaskReqModel struct {
	TaskName   string             `json:"taskName"`
	Attributes string             `json:"attributes"`
	Vocabulary []string           `json:"vocabulary"`
	Duration   string             `json:"duration"`
	DueDate    string             `json:"dueDate"`
	ClassId    primitive.ObjectID `json:"classId"`
}
