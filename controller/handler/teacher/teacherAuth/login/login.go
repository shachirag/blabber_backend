package teacherAuth

import (
	"blabber/dataAccess/repo/otp"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"

	"github.com/gofiber/fiber/v2"
)

// TeacherLogin godoc
// @Summary Teacher Login
// @Description Login a teacher by phone number and send OTP
// @Tags teacher
// @Accept  json
// @Produce  json
// @Param request body TeacherLoginReqModel true "Teacher login request"
// @Success 200 {object} TeacherLoginResModel "OTP sent successfully"
// @Failure 400 {object} TeacherLoginResModel "Phone number already taken"
// @Failure 404 {object} TeacherLoginResModel "Error while parsing request body"
// @Failure 500 {object} TeacherLoginResModel "Internal server error during login"
// @Router /api/teacher/login [post]
func TeacherLogin(c *fiber.Ctx) error {
	var request TeacherLoginReqModel
	err := utility.BodyParser(c, &request)
	if err != nil {
		return c.Status(404).JSON(TeacherLoginResModel{
			Status:         false,
			DevMessage:     "error while https://h2r3dnuica.us-east-1.awsapprunner.comparsing body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	if request.Role == "teacher" {

		phoneExists, err := teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
				Status:         false,
				DevMessage:     "Error retrieving hashed password: " + err.Error(),
				DisplayMessage: "there's an issue while verifying credentials!",
			})
		}
		if phoneExists != nil {

			if phoneExists.Phone.DialCode == request.DialCode && phoneExists.Phone.Number == request.PhoneNumber {
				return c.Status(fiber.StatusBadRequest).JSON(TeacherLoginResModel{
					Status:         false,
					DevMessage:     "Phone number: " + request.DialCode + " is already taken",
					DisplayMessage: "Phone number: " + request.PhoneNumber + " is already taken",
				})
			}
		}
		fourDigitotp := "1111"
		res := request.ConvertTeacherLoginReqModelToEntity(fourDigitotp)

		err = otp.UpInsertOtp(res)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
				Status:         false,
				DevMessage:     "Error inserting user: " + err.Error(),
				DisplayMessage: "there's an issue while login!",
			})
		}

	}

	return c.Status(fiber.StatusOK).JSON(TeacherLoginResModel{
		Status:         true,
		DevMessage:     "Otp sent successfully!",
		DisplayMessage: "Otp sent successfully!",
	})
}
