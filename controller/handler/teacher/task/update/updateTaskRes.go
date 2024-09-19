package editTask

type EditTaskResModel struct {
	Status         bool   `json:"status"`
	DevMessage     string `json:"devMessage"`
	DisplayMessage string `json:"displayMessage"`
}