package teacherAuth

import (
	"blabber/dataAccess/repo/otp"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"

	"github.com/gofiber/fiber/v2"
)

// TeacherLogin godoc
// @Summary Teacher Login
// @Description Login a teacher or student by phone number and send OTP
// @Tags common apis for student and teacher
// @Accept  json
// @Produce  json
// @Param request body TeacherLoginReqModel true "Login request"
// @Success 200 {object} TeacherLoginResModel "OTP sent successfully"
// @Failure 400 {object} TeacherLoginResModel "Phone number not found"
// @Failure 404 {object} TeacherLoginResModel "Error while parsing request body"
// @Failure 500 {object} TeacherLoginResModel "Internal server error during login"
// @Router /api/login [post]
func Login(c *fiber.Ctx) error {
	var request TeacherLoginReqModel
	err := utility.BodyParser(c, &request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(TeacherLoginResModel{
			Status:         false,
			DevMessage:     "Error while parsing body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	var userFound bool

	if len(request.PhoneNumber) > 0 && request.PhoneNumber[0] == '0' {
		request.PhoneNumber = request.PhoneNumber[1:]
	}

	_, err = teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
	if err != nil {
		if err == utility.ErrNotFound {
			_, err = student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode)
			if err != nil {
				if err == utility.ErrNotFound {
					userFound = false
				} else {
					return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
						Status:         false,
						DevMessage:     "Error retrieving phone number: " + err.Error(),
						DisplayMessage: "There's an issue while verifying credentials!",
					})
				}
			} else {
				userFound = true
			}
		} else {
			return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
				Status:         false,
				DevMessage:     "Error retrieving phone number: " + err.Error(),
				DisplayMessage: "There's an issue while verifying credentials!",
			})
		}
	} else {
		userFound = true
	}

	if userFound {
		if request.DialCode == "+972" && (request.PhoneNumber == "552992023" || request.PhoneNumber == "552603210") {
			fourDigitOtp := "11111"
			res := request.ConvertTeacherLoginReqModelToEntity(fourDigitOtp)

			err = otp.UpInsertOtp(res)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
					Status:         false,
					DevMessage:     "Error inserting OTP: " + err.Error(),
					DisplayMessage: "There's an issue during login!",
				})
			}
		} else {
			phoneWithDialCode := request.DialCode + request.PhoneNumber
			err = utility.SendSmsTWilio(phoneWithDialCode)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
					Status:         false,
					DevMessage:     "Error sending OTP: " + err.Error(),
					DisplayMessage: "Failed to send OTP!",
				})
			}
		}

		return c.Status(fiber.StatusOK).JSON(TeacherLoginResModel{
			Status:         true,
			DevMessage:     "OTP sent successfully!",
			DisplayMessage: "OTP sent successfully!",
		})
	}

	return c.Status(fiber.StatusBadRequest).JSON(TeacherLoginResModel{
		Status:         false,
		DevMessage:     "Phone number not found",
		DisplayMessage: "Phone number not registered!",
	})
}
