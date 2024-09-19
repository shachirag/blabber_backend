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

// Teacher Teacher verify otp
// @Summary Teacher verify otp
// @Description verify otp for login
// @Tags common apis for student and teacher
// @Accept  json
// @Produce  json
// @Param request body TeacherLoginVerifyReqModel true "Login request"
// @Success 200 {object} TeacherVerifyResModel "OTP sent successfully"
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

	err = request.validation()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     err.Error(),
			DisplayMessage: err.Error(),
		})
	}
	// phone := request.DialCode + request.PhoneNumber
	// _, err = utility.VerifyOtpTwilio(request.Otp, phone)
	// if err != nil {
	// 	return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
	// 		Status:         false,
	// 		DevMessage:     "OTP verification failed: " + err.Error(),
	// 		DisplayMessage: "OTP verification failed. Please try again.",
	// 	})
	// }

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

	var (
		finalResponse Response
		teacherEntity *teacherEntity.Teacher
		studentEntity *studentEntity.Student
	)

	if request.Role == "teacher" {
		teacherEntity, err = teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No teacher found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying OTP!",
			})
		}
		finalResponse = Response{
			TeacherResponse: commonModels.TeacherEntityToModel(teacherEntity),
			StudentResponse: nil,
		}
	} else if request.Role == "student" {
		studentEntity, err = student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No student found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying OTP!",
			})
		}
		assignedClass, err := teacher.FetchClassesForStudent(studentEntity.ID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "Error fetching assigned teacher: " + err.Error(),
				DisplayMessage: "Error fetching teacher details",
			})
		}
		teacher, err := teacher.GetTeacherById(assignedClass.TeacherID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No Teacher found: " + err.Error(),
				DisplayMessage: "No Teacher found",
			})
		}

		studentModel := commonModels.StudentEntityToModel(studentEntity)
		if teacher != nil {
			studentModel.AssignedTeacher = commonModels.TeacherEntityToAssignedTeacher(teacher)
		}
		finalResponse = Response{
			TeacherResponse: nil,
			StudentResponse: studentModel,
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "Invalid role",
			DisplayMessage: "Invalid role specified!",
		})
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	claims := jtoken.MapClaims{}

	if request.Role == "teacher" {
		claims["_id"] = teacherEntity.ID
		claims["email"] = teacherEntity.Email
		claims["dialCode"] = teacherEntity.Phone.DialCode
		claims["phoneNumber"] = teacherEntity.Phone.Number
		claims["role"] = request.Role
		claims["exp"] = time.Now().Add(month * 6).Unix()
	} else if request.Role == "student" {
		claims["_id"] = studentEntity.ID
		claims["email"] = studentEntity.Email
		claims["dialCode"] = studentEntity.Phone.DialCode
		claims["phoneNumber"] = studentEntity.Phone.Number
		claims["role"] = request.Role
		claims["exp"] = time.Now().Add(month * 6).Unix()
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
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
		Token:          _token,
	}
	return c.Status(fiber.StatusAccepted).JSON(response)
}

// package verifyOtp

// import (
// 	commonModels "blabber/controller/handler/commonModel"
// 	studentEntity "blabber/dataAccess/entity/studentEntity"
// 	teacherEntity "blabber/dataAccess/entity/teacher"
// 	"blabber/dataAccess/repo/otp"
// 	"blabber/dataAccess/repo/student"
// 	"blabber/dataAccess/repo/teacher"
// 	"blabber/utility"
// 	"os"
// 	"time"

// 	"github.com/gofiber/fiber/v2"
// 	jtoken "github.com/golang-jwt/jwt/v4"
// )

// // Teacher Teacher verify otp
// // @Summary Teacher verify otp
// // @Description verify otp for login
// // @Tags common apis for student and teacher
// // @Accept  json
// // @Produce  json
// // @Param request body TeacherLoginVerifyReqModel true "Login request"
// // @Success 200 {object} TeacherVerifyResModel "OTP sent successfully"
// // @Router /api/verifyOtp [post]
// func VerifyOtp(c *fiber.Ctx) error {
// 	var request TeacherLoginVerifyReqModel
// 	err := utility.BodyParser(c, &request)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     "Parsing error: " + err.Error(),
// 			DisplayMessage: "Invalid Request!",
// 		})
// 	}

// 	err = request.validation()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     err.Error(),
// 			DisplayMessage: err.Error(),
// 		})
// 	}
// 	// phone := request.DialCode + request.PhoneNumber
// 	// _, err = utility.VerifyOtpTwilio(request.Otp, phone)
// 	// if err != nil {
// 	// 	return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 	// 		Status:         false,
// 	// 		DevMessage:     "OTP verification failed: " + err.Error(),
// 	// 		DisplayMessage: "OTP verification failed. Please try again.",
// 	// 	})
// 	// }

// 	otpEntity, err := otp.GetOtpByPhoneNumber(request.DialCode, request.PhoneNumber)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     "OTP not found: " + err.Error(),
// 			DisplayMessage: "There's an issue while verifying OTP!",
// 		})
// 	}

// 	if request.Otp != otpEntity.OTP {
// 		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     "OTP mismatch. Please try again.",
// 			DisplayMessage: "OTP mismatch. Please try again.",
// 		})
// 	}

// 	var (
// 		finalResponse Response
// 		teacherEntity *teacherEntity.Teacher
// 		studentEntity *studentEntity.Student
// 	)

// 	if request.Role == "teacher" {
// 		teacherEntity, err = teacher.GetTeacherByPhoneNumber(request.PhoneNumber, request.DialCode)
// 		if err != nil {
// 			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 				Status:         false,
// 				DevMessage:     "No teacher found: " + err.Error(),
// 				DisplayMessage: "There's an issue while verifying OTP!",
// 			})
// 		}
// 		finalResponse = Response{
// 			TeacherResponse: commonModels.TeacherEntityToModel(teacherEntity),
// 			StudentResponse: nil,
// 		}
// 	} else if request.Role == "student" {
// 		studentEntity, err = student.GetStudentByPhoneNumber(request.PhoneNumber, request.DialCode)
// 		if err != nil {
// 			return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 				Status:         false,
// 				DevMessage:     "No student found: " + err.Error(),
// 				DisplayMessage: "There's an issue while verifying OTP!",
// 			})
// 		}
// 		assignedClass, err := teacher.FetchClassesForStudent(studentEntity.ID)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
// 				Status:         false,
// 				DevMessage:     "Error fetching assigned teacher: " + err.Error(),
// 				DisplayMessage: "Error fetching teacher details",
// 			})
// 		}
// 		teacher, err := teacher.GetTeacherById(assignedClass.TeacherID)
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(TeacherVerifyResModel{
// 				Status:         false,
// 				DevMessage:     "No Teacher found: " + err.Error(),
// 				DisplayMessage: "No Teacher found",
// 			})
// 		}

// 		studentModel := commonModels.StudentEntityToModel(studentEntity)
// 		if teacher != nil {
// 			studentModel.AssignedTeacher = commonModels.TeacherEntityToAssignedTeacher(teacher)
// 		}
// 		finalResponse = Response{
// 			TeacherResponse: nil,
// 			StudentResponse: studentModel,
// 		}
// 	} else {
// 		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     "Invalid role",
// 			DisplayMessage: "Invalid role specified!",
// 		})
// 	}

// 	_secret := os.Getenv("JWT_SECRET_KEY")
// 	month := (time.Hour * 24) * 30
// 	claims := jtoken.MapClaims{}

// 	if request.Role == "teacher" {
// 		claims["_id"] = teacherEntity.ID
// 		claims["email"] = teacherEntity.Email
// 		claims["dialCode"] = teacherEntity.Phone.DialCode
// 		claims["phoneNumber"] = teacherEntity.Phone.Number
// 		claims["role"] = request.Role
// 		claims["exp"] = time.Now().Add(month * 6).Unix()
// 	} else if request.Role == "student" {
// 		claims["_id"] = studentEntity.ID
// 		claims["email"] = studentEntity.Email
// 		claims["dialCode"] = studentEntity.Phone.DialCode
// 		claims["phoneNumber"] = studentEntity.Phone.Number
// 		claims["role"] = request.Role
// 		claims["exp"] = time.Now().Add(month * 6).Unix()
// 	}

// 	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
// 	_token, err := token.SignedString([]byte(_secret))
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(TeacherVerifyResModel{
// 			Status:         false,
// 			DevMessage:     "Token generation failed: " + err.Error(),
// 			DisplayMessage: "Token generation failed",
// 		})
// 	}

// 	response := TeacherVerifyResModel{
// 		Status:         true,
// 		DevMessage:     "OTP verified successfully!",
// 		DisplayMessage: "Successfully logged in",
// 		Response:       finalResponse,
// 		Token:          _token,
// 	}
// 	return c.Status(fiber.StatusAccepted).JSON(response)
// }
