package taskTopicsListing

type TaskTopicsResModel struct {
	Status         bool            `json:"status"`
	DevMessage     string          `json:"devMessage"`
	DisplayMessage string          `json:"displayMessage"`
	Data           []TaskTopicsRes `json:"data"`
}

type TaskTopicsRes struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}
