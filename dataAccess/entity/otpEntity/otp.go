package otpEntity

import (
	"time"
)

type OtpEntity struct {
	Phone     Phone     `bson:"phone"`
	OTP       string    `bson:"otp"`
	CreatedAt time.Time `bson:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt"`
}
type Phone struct {
	DialCode string `bson:"dialCode"`
	Number   string `bson:"number"`
}
