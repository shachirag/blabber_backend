package tasks

import "go.mongodb.org/mongo-driver/bson/primitive"

type AddComplaintReq struct {
	TaskId    primitive.ObjectID `json:"taskId"`
	Complaint string             `json:"complaint"`
}

type AddComplaintRes struct {
	Status         bool   `json:"status"`
	DevMessage     string `json:"devMessage"`
	DisplayMessage string `json:"displayMessage"`
}
