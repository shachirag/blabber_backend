package teacherAuth

import (
	"blabber/dataAccess/entity/otpEntity"
	"time"
)

type TeacherLoginReqModel struct {
	PhoneNumber string `json:"phoneNumber"`
	DialCode    string `json:"dialCode"`
}

func (obj TeacherLoginReqModel) ConvertTeacherLoginReqModelToEntity(otp string) otpEntity.OtpEntity {
	return otpEntity.OtpEntity{
		Phone: otpEntity.Phone{
			DialCode: obj.DialCode,
			Number:   obj.PhoneNumber,
		},
		OTP:       otp,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}
