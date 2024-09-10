package editProfile

type EditProfileReqModel struct {
	Role        string `json:"role" form:"role"`
	OldImageUrl string `json:"oldImageUrl" form:"oldImageUrl"`
}
