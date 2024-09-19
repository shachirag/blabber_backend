package loginwithpassword

import (
	commonModels "blabber/controller/handler/commonModel"
	"blabber/controller/handler/teacher/teacherAuth/verifyOtp"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"blabber/utility"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	jtoken "github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// LoginWithPassword handles login for both teacher and student based on role
// @Summary login with password
// @Description login with password
// @Tags common apis for student and teacher
// @Accept  json
// @Produce  json
// @Param request body LoginWithPasswordReqDto true "Login request"
// @Success 200 {object} verifyOtp.TeacherVerifyResModel "Login successful"
// @Router /api/student-teacher-login [post]
func LoginWithPassword(c *fiber.Ctx) error {
	var request LoginWithPasswordReqDto
	err := utility.BodyParser(c, &request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "Parsing error: " + err.Error(),
			DisplayMessage: "Invalid Request!",
		})
	}

	var passwordHash string

	if request.Role == "teacher" {
		teacherEntity, err := teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No teacher found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying the credentials!",
			})
		}

		// Compare the password
		passwordHash = teacherEntity.Password
		err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(strings.TrimSpace(request.Password)))
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Invalid Credentials",
				DisplayMessage: "Invalid Credentials",
			})
		}

		finalResponse := verifyOtp.Response{
			TeacherResponse: commonModels.TeacherEntityToModel(teacherEntity),
			StudentResponse: nil,
		}

		_token, err := generateToken(teacherEntity.ID.Hex(), teacherEntity.Email, teacherEntity.Phone.DialCode, teacherEntity.Phone.Number, request.Role)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Token generation failed: " + err.Error(),
				DisplayMessage: "Token generation failed",
			})
		}

		return c.Status(fiber.StatusAccepted).JSON(verifyOtp.TeacherVerifyResModel{
			Status:         true,
			DevMessage:     "Successfully logged in!",
			DisplayMessage: "Successfully logged in",
			Response:       finalResponse,
			Token:          _token,
		})

	} else if request.Role == "student" {
		studentEntity, err := student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No student found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying the credentials!",
			})
		}

		passwordHash = studentEntity.Password
		err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(strings.TrimSpace(request.Password)))
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Invalid Credentials",
				DisplayMessage: "Invalid Credentials",
			})
		}

		assignedClass, err := teacher.FetchClassesForStudent(studentEntity.ID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Error fetching assigned teacher: " + err.Error(),
				DisplayMessage: "Error fetching teacher details",
			})
		}

		assignedTeacher, err := teacher.GetTeacherById(assignedClass.TeacherID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No Teacher found: " + err.Error(),
				DisplayMessage: "No Teacher found",
			})
		}

		studentModel := commonModels.StudentEntityToModel(studentEntity)
		if assignedTeacher != nil {
			studentModel.AssignedTeacher = commonModels.TeacherEntityToAssignedTeacher(assignedTeacher)
		}

		finalResponse := verifyOtp.Response{
			TeacherResponse: nil,
			StudentResponse: studentModel,
		}

		_token, err := generateToken(studentEntity.ID.Hex(), studentEntity.Email, studentEntity.Phone.DialCode, studentEntity.Phone.Number, request.Role)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Token generation failed: " + err.Error(),
				DisplayMessage: "Token generation failed",
			})
		}

		return c.Status(fiber.StatusAccepted).JSON(verifyOtp.TeacherVerifyResModel{
			Status:         true,
			DevMessage:     "Successfully logged in!",
			DisplayMessage: "Successfully logged in",
			Response:       finalResponse,
			Token:          _token,
		})
	}

	return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
		Status:         false,
		DevMessage:     "Invalid role",
		DisplayMessage: "Invalid role specified!",
	})
}

func generateToken(id, email, dialCode, phoneNumber, role string) (string, error) {
	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{
		"_id":         id,
		"email":       email,
		"dialCode":    dialCode,
		"phoneNumber": phoneNumber,
		"role":        role,
		"exp":         time.Now().Add(month * 6).Unix(),
	}
	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	return token.SignedString([]byte(_secret))
}
