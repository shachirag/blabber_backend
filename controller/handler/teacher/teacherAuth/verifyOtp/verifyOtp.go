package verifyOtp

import (
	commonModels "blabber/controller/handler/commonModel"
	studentEntity "blabber/dataAccess/entity/studentEntity"
	teacherEntity "blabber/dataAccess/entity/teacher"
	"blabber/dataAccess/repo/otp"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
)

// VerifyOtp verifies OTP for login
// @Summary Verify OTP for login
// @Description Verify OTP for login
// @Tags common apis for student and teacher
// @Accept  json
// @Produce  json
// @Param request body TeacherLoginVerifyReqModel true "Login request"
// @Success 200 {object} TeacherVerifyResModel "OTP verified successfully"
// @Router /api/verifyOtp [post]
func VerifyOtp(c *fiber.Ctx) error {
	var request TeacherLoginVerifyReqModel
	err := utility.BodyParser(c, &request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "Parsing error: " + err.Error(),
			DisplayMessage: "Invalid Request!",
		})
	}

	if err := request.validation(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     err.Error(),
			DisplayMessage: err.Error(),
		})
	}
	if request.DialCode == "+972" && (request.PhoneNumber == "552992023" || request.PhoneNumber == "552603210") {
		otpEntity, err := otp.GetOtpByPhoneNumber(request.DialCode, request.PhoneNumber)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "OTP not found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying OTP!",
			})
		}

		if request.Otp != otpEntity.OTP {
			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "OTP mismatch. Please try again.",
				DisplayMessage: "OTP mismatch. Please try again.",
			})
		}
	} else {
		res, err := utility.VerifyOtpTwilio(request.Otp, request.DialCode+request.PhoneNumber)
		if err != nil || res == "pending" || res == "canceled" {
			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "OTP mismatch, please try again: " + err.Error(),
				DisplayMessage: "OTP mismatch, please try again",
			})
		}
	}

	var (
		finalResponse Response
		role          string
		teacherEntity *teacherEntity.Teacher
		studentEntity *studentEntity.Student
	)

	if teacherEntity, err = teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode); err == nil {
		role = "teacher"
		finalResponse = Response{
			TeacherResponse: commonModels.TeacherEntityToModel(teacherEntity),
			StudentResponse: nil,
		}
	} else if studentEntity, err = student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode); err == nil {
		role = "student"
		studentModel := commonModels.StudentEntityToModel(studentEntity)

		if teacher, err := teacher.GetTeacherById(studentEntity.TeacherId); err == nil && teacher != nil {
			studentModel.AssignedTeacher = commonModels.TeacherEntityToAssignedTeacher(teacher)
		}

		finalResponse = Response{
			TeacherResponse: nil,
			StudentResponse: studentModel,
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "User not found in both teacher and student collections",
			DisplayMessage: "Invalid phone number or OTP",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	claims := jtoken.MapClaims{
		"role": role,
	}

	if role == "teacher" {
		claims["_id"] = teacherEntity.ID
		claims["email"] = teacherEntity.Email
		claims["dialCode"] = teacherEntity.Phone.DialCode
		claims["phoneNumber"] = teacherEntity.Phone.Number
	} else if role == "student" {
		claims["_id"] = studentEntity.ID
		claims["email"] = studentEntity.Email
		claims["dialCode"] = studentEntity.Phone.DialCode
		claims["phoneNumber"] = studentEntity.Phone.Number
	}

	claims["exp"] = time.Now().Add(time.Hour * 24 * 30 * 6).Unix()

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "Token generation failed: " + err.Error(),
			DisplayMessage: "Token generation failed",
		})
	}

	response := TeacherVerifyResModel{
		Status:         true,
		DevMessage:     "OTP verified successfully!",
		DisplayMessage: "Successfully logged in",
		Response:       finalResponse,
		Role:           role,
		Token:          _token,
	}

	return c.Status(fiber.StatusAccepted).JSON(response)
}
