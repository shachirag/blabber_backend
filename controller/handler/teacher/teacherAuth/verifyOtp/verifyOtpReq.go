package verifyOtp

import (
	"errors"
)

type TeacherLoginVerifyReqModel struct {
	PhoneNumber string `json:"phoneNumber"`
	DialCode    string `json:"dialCode"`
	Role        string `json:"role"`
	Otp         string `json:"otp"`
}



func (obj *TeacherLoginVerifyReqModel) validation() error {
	if obj.Otp == "" {
		return errors.New("Otp cannot be empty!")
	} else if obj.DialCode == "" {
		return errors.New("dialCode cannot be empty!")

	} else if obj.PhoneNumber == "" {
		return errors.New("phone number cannot be invalid!")

	}
	return nil
}
