package profileData

import (
	middleware "blabber/app/router/middleware"
	commonModels "blabber/controller/handler/commonModel"
	"blabber/controller/handler/teacher/teacherAuth/verifyOtp"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"

	"github.com/gofiber/fiber/v2"
)

// @Summary Fetch data
// @Description Fetch data
// @Tags common apis for student and teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
// @Param role query string true "role"
// @Produce json
// @Success 200 {object} verifyOtp.TeacherVerifyResModel
// @Router /api/profile/get-profile-data [get]
func FetchProfileData(c *fiber.Ctx) error {

	role := c.Query("role")
	if role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "role is missing in the request",
			DisplayMessage: "role is mandatory",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	var (
		finalResponse verifyOtp.Response
	)

	if role == "teacher" {
		teacherEntity, err := teacher.GetTeacherById(teacherData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No teacher found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying OTP!",
			})
		}
		finalResponse = verifyOtp.Response{
			TeacherResponse: commonModels.TeacherEntityToModel(teacherEntity),
			StudentResponse: nil,
		}
	} else if role == "student" {
		studentEntity, err := student.GetStudentById(teacherData.CustomerId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No student found: " + err.Error(),
				DisplayMessage: "There's an issue while verifying OTP!",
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

		teacher, err := teacher.GetTeacherById(assignedClass.TeacherID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(verifyOtp.TeacherVerifyResModel{
				Status:         false,
				DevMessage:     "No Teacher found: " + err.Error(),
				DisplayMessage: "No Teacher found",
			})
		}

		studentModel := commonModels.StudentEntityToModel(studentEntity)
		if teacher != nil {
			studentModel.AssignedTeacher = commonModels.TeacherEntityToAssignedTeacher(teacher)
		}

		finalResponse = verifyOtp.Response{
			TeacherResponse: nil,
			StudentResponse: studentModel,
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(verifyOtp.TeacherVerifyResModel{
			Status:         false,
			DevMessage:     "Invalid role",
			DisplayMessage: "Invalid role specified!",
		})
	}

	return c.Status(fiber.StatusOK).JSON(verifyOtp.TeacherVerifyResModel{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Response:       finalResponse,
	})
}
