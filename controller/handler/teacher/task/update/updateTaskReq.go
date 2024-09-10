package editTask

import "go.mongodb.org/mongo-driver/bson/primitive"

type EditTaskReqModel struct {
	TaskName   string             `json:"taskName"`
	TaskTopic  string             `json:"taskTopic"`
	TaskIcon   string             `json:"taskIcon"`
	Vocabulary []string           `json:"vocabulary"`
	Duration   string             `json:"duration"`
	DueDate    string             `json:"dueDate"`
	ClassId    primitive.ObjectID `json:"classId"`
}
