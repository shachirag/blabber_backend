package resendOtp

type ResendOtpReqDto struct {
	PhoneNumber string `json:"phoneNumber"`
	DialCode    string `json:"dialCode"`
}
