package getClassIcons

type ClassIconsResModel struct {
	Status         bool     `json:"status"`
	DevMessage     string   `json:"devMessage"`
	DisplayMessage string   `json:"displayMessage"`
	Data           []string `json:"data"`
}
