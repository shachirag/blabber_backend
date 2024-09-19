package loginwithpassword

type LoginWithPasswordReqDto struct {
	DialCode    string `json:"dialCode" bson:"dialCode"`
	PhoneNumber string `json:"phoneNumber" bson:"phoneNumber"`
	Password    string `json:"password" bson:"password"`
	Role        string `json:"role" bson:"role"`
}
