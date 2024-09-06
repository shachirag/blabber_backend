package editTask

type EditTaskResModel struct {
	Status         bool   `json:"status"`
	DevMessage     string `json:"devmessage"`
	DisplayMessage string `json:"displayMessage"`
}