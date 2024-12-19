package ai

import "go.mongodb.org/mongo-driver/bson/primitive"

type InitMessageReqDto struct {
	Type             string              `json:"type"`
	TaskId           *primitive.ObjectID `json:"task_id"`
	Message          *string             `json:"message"`
	PassesSeconds    *int64              `json:"passesSeconds"`
	ConversationDone *bool               `json:"conversationDone"`
}

type InitMessageResDto struct {
	Status           bool     `json:"status"`
	DevMessage       string   `json:"devMessage"`
	DisplayMessage   string   `json:"displayMessage"`
	GeneratedText    string   `json:"generatedText"`
	ConversationDone *bool    `json:"conversationDone,omitempty"`
	Data             []string `json:"data"`
}

type InitMessageModel struct {
	Type string `json:"type"`
}
