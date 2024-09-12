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

	if request.Role == "teacher" {
		_, err := teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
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
	} else if request.Role == "student" {
		_, err := student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode)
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
		return c.Status(fiber.StatusBadRequest).JSON(TeacherLoginResModel{
			Status:         false,
			DevMessage:     "Invalid role",
			DisplayMessage: "Invalid role specified!",
		})
	}

	if userFound {
		// err = utility.SendSmsTWilio(request.PhoneNumber + "" + request.PhoneNumber)
		// if err != nil {
		// 	return c.Status(fiber.StatusInternalServerError).JSON(TeacherLoginResModel{
		// 		Status:         false,
		// 		DevMessage:     "Error sending OTP: " + err.Error(),
		// 		DisplayMessage: "There's an issue during login!",
		// 	})
		// }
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
