package getTeacherDetailsByIdHandler

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/dataSource"
	class "blabber/dataAccess/repo/classes"
	task "blabber/dataAccess/repo/task"
	"blabber/dataAccess/repo/teacher"
	"context"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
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

	filter := bson.M{
		"teacherId": teacherData.CustomerId,
	}

	totalStudentsCount, err := dataSource.GetCollection("student").CountDocuments(context.Background(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "Failed to count students: " + err.Error(),
			DisplayMessage: "Failed to count students!",
		})
	}

	var classIDs []primitive.ObjectID
	for _, class := range classDetails {
		classIDs = append(classIDs, class.ID)
	}

	var activeTaskMap map[primitive.ObjectID]int
	if len(classIDs) > 0 {
		activeTaskMap, err = task.GetActiveTaskCountByClassIds(classIDs)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTeacherDetailsByIdRes{
				Status:         false,
				DevMessage:     "Internal server error: " + err.Error(),
				DisplayMessage: "There's an issue while fetching active task details!",
			})
		}
	}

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

		for j, student := range class.Students {
			response.ClassDetails[i].StudentDetails[j] = StudentDetails{
				Id:        student.Id,
				FisrtName: student.FirstName,
				LastName:  student.LastName,
				Image:     student.Image,
			}
		}
	}

	response.TotalStudents = totalStudentsCount

	return c.Status(fiber.StatusOK).JSON(GetTeacherDetailsByIdRes{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Data fetched successfully",
		Response:       &response,
	})
}
