package getTeacherDetailsByIdHandler

import (
	middleware "blabber/app/router/middleware"
	class "blabber/dataAccess/repo/classes"
	task "blabber/dataAccess/repo/task"
	"blabber/dataAccess/repo/teacher"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TeacherLogin teacher data
// @Summary home page
// @Description teacher data
// @Tags teacher
// @Accept  json
// @Success 200 {object} GetTeacherDetailsByIdRes "OTP sent successfully"
// @Router /api/teacher/get-teacher-data [get]
func GetTeacherDetailById(c *fiber.Ctx) error {
	teacherData := middleware.GetCustomerMiddlewareData(c)

	teacherDetails, err := teacher.GetTeacherById(teacherData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching teacher details!",
		})
	}

	classDetails, err := class.GetAllClassesByTeacherId(teacherData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching class details!",
		})
	}

	var classIDs []primitive.ObjectID
	for _, class := range classDetails {
		classIDs = append(classIDs, class.ID)
	}

	activeTaskMap, err := task.GetActiveTaskCountByClassIds(classIDs)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching active task details!",
		})
	}

	totalStudents := 0
	response := TeacherResModel{
		AcademyName:  teacherDetails.Academy,
		TotalClasses: len(classDetails),
		ClassDetails: make([]ClassDetails, len(classDetails)),
	}

	for i, class := range classDetails {
		activeTaskCount := activeTaskMap[class.ID]

		response.ClassDetails[i] = ClassDetails{
			Id:         class.ID,
			ClassName:  class.ClassName,
			ClassImage: class.ClassIcon,
			ActiveTask: activeTaskCount,
			Grade:      class.Grade,
		}

		response.ClassDetails[i].StudentDetails = make([]StudentDetails, len(class.Students))
		totalStudents += len(class.Students)

		for j, student := range class.Students {
			response.ClassDetails[i].StudentDetails[j] = StudentDetails{
				Id:        student.Id,
				FisrtName: student.FirstName,
				LastName:  student.LastName,
			}
		}
	}

	response.TotalStudents = totalStudents

	return c.Status(fiber.StatusOK).JSON(GetTeacherDetailsByIdRes{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Data fetched successfully",
		Response:       &response,
	})
}
