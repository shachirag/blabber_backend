package teacherAuth

type TeacherLoginResModel struct {
	Status         bool   `json:"status"`
	DevMessage     string `json:"devmessage"`
	DisplayMessage string `json:"displayMessage"`
	Token          string `json:"token"`
}
