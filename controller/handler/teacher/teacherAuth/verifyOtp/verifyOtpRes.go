package verifyOtp

import commonModels "blabber/controller/handler/commonModel"

// package adminSignupVerifyOtpHandler
type TeacherVerifyResModel struct {
	Status         bool     `json:"status"`
	DevMessage     string   `json:"devMessage"`
	DisplayMessage string   `json:"displayMessage"`
	Response       Response `json:"response"`
	Token          string   `json:"token"`
}
type Response struct {
	TeacherResponse *commonModels.TeacherModel `json:"teacherResponse,omitempty"`
	StudentResponse *commonModels.StudentModel `json:"studentResponse,omitempty"`
}
