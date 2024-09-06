package getTeacherDetailsByIdHandler

import (
	class "blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetTeacherDetailById(c *fiber.Ctx) error {
	teacherId := c.Params("teacherId")
	if teacherId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "teacher ID is missing in the request",
			DisplayMessage: "Invalid request!",
		})
	}
	teacherObjID, err := primitive.ObjectIDFromHex(teacherId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "Invalid teacher ID format",
			DisplayMessage: "Invalid request!",
		})
	}
	var response TeacherResModel
	teacherDetails, err := teacher.GetTeacherById(teacherObjID)
	if err != nil {
		return c.Status(500).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "internal server error" + err.Error(),
			DisplayMessage: "there's an issue while fetching details!",
		})
	}
	classDetails, err := class.GetAllClassesByTeacherId(teacherObjID)
	if err != nil {
		return c.Status(500).JSON(GetTeacherDetailsByIdRes{
			Status:         false,
			DevMessage:     "internal server error" + err.Error(),
			DisplayMessage: "there's an issue while fetching details!",
		})
	}
	

	return nil
}
