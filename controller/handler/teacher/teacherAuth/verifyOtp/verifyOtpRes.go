package verifyOtp

import commonModels "blabber/controller/handler/commonModel"

// package adminSignupVerifyOtpHandler
type TeacherVerifyResModel struct {
	Status         bool     `json:"status"`
	DevMessage     string   `json:"devMessage"`
	DisplayMessage string   `json:"displayMessage"`
	Response       response `json:"response,omitempty"`
	Token          string   `json:"token"`
}
type response struct {
	TeacherResponse *commonModels.TeacherModel `json:"teacherResponse"`
	StudentResponse *commonModels.StudentModel `json:"studentResponse"`
}
