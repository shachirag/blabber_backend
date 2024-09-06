package editProfile

type EditProfileReqModel struct {
	Role        string  `json:"role"`
	FirstName   string  `json:"firstName"`
	LastName    string  `json:"lastName"`
	PhoneNumber string  `json:"phoneNumber"`
	DialCode    string  `json:"dialCode"`
	OldImageUrl string  `json:"oldImageUrl"`
	Academy     *string `json:"academy"`
}
