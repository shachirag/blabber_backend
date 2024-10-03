package changepassword

type ChangePasswordReqModel struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
	Role            string `json:"role"`
}

type ChangePasswordValidReqModel struct {
	CurrentPassword string `json:"currentPassword"`
	Role            string `json:"role"`
}
