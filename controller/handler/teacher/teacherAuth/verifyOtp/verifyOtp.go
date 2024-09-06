package verifyOtp

import (
	commonModels "blabber/controller/handler/commonModel"
	"blabber/dataAccess/repo/otp"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"

	"github.com/gofiber/fiber/v2"
)

func VerifyTeacherOtp(c *fiber.Ctx) error {
	var request TeacherLoginVerifyReqModel
	// Parsing the request body
	err := utility.BodyParser(c, &request)
	if err != nil {
		return c.Status(400).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "parsing error " + err.Error(),
			DisplayMessage: "Invalid Request!",
		})
	}

	err = request.validation()
	if err != nil {
		return c.Status(500).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     err.Error(),
			DisplayMessage: err.Error(),
		})
	}

	// Fetch otp using phone number
	otpEntity, err := otp.GetOtpByPhoneNumber(request.DialCode, request.PhoneNumber)
	if err != nil {
		return c.Status(400).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "OTP not found " + err.Error(),
			DisplayMessage: "there's an issue while verifying otp!",
		})
	}
	// Check if the provided OTP matches the one in the database
	if request.Otp != otpEntity.OTP {
		return c.Status(400).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "OTP mismatch. Please try again.",
			DisplayMessage: "OTP mismatch. Please try again.",
		})
	}
	var (
		finalResponse response
	)
	if request.Role == "teacher" {
		teacherEntity, err := teacher.GetTeacherByPhoneNumber(request.DialCode, request.PhoneNumber)
		if err != nil {
			return c.Status(400).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "no user found" + err.Error(),
				DisplayMessage: "there's an issue while verifying otp!",
			})
		}
		finalResponse.TeacherResponse = commonModels.TeacherEntityToModel(teacherEntity)
	}

	response := TeacherVerifyResModel{
		Status:         true,
		DevMessage:     "OTP verified successfully!",
		DisplayMessage: "OTP verified successfully!",
		Response:       finalResponse,
		// Token:          &token,
	}
	return c.Status(fiber.StatusAccepted).JSON(response)
}
