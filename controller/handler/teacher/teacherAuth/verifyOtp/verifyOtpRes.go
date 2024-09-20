package verifyOtp

import commonModels "blabber/controller/handler/commonModel"

type TeacherVerifyResModel struct {
	Status         bool     `json:"status"`
	DevMessage     string   `json:"devMessage"`
	DisplayMessage string   `json:"displayMessage"`
	Response       Response `json:"response"`
	Role           string   `json:"role"`
	Token          string   `json:"token"`
}
type Response struct {
	TeacherResponse *commonModels.TeacherModel `json:"teacherResponse,omitempty"`
	StudentResponse *commonModels.StudentModel `json:"studentResponse,omitempty"`
}
