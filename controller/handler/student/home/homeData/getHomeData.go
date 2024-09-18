package homeData

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/repo/streak"
	"blabber/dataAccess/repo/student"
	"blabber/dataAccess/repo/teacher"
	"context"

	"github.com/gofiber/fiber/v2"
)

// @Summary Fetch home data
// @Description Fetch home data
// @Tags students
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Produce json
// @Success 200 {object} GetHomeResDto
// @Router /api/student/get-home-data [get]
func FetchHomeData(c *fiber.Ctx) error {

	studentData := middleware.GetCustomerMiddlewareData(c)

	studentEntity, err := student.GetStudentById(studentData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetHomeResDto{
			Status:         false,
			DevMessage:     "No student found: " + err.Error(),
			DisplayMessage: "There's an issue while verifying OTP!",
		})
	}

	assignedClass, err := teacher.FetchClassesForStudent(studentEntity.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetHomeResDto{
			Status:         false,
			DevMessage:     "Error fetching assigned teacher: " + err.Error(),
			DisplayMessage: "Error fetching teacher details",
		})
	}

	teacher, err := teacher.GetTeacherById(assignedClass.TeacherID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetHomeResDto{
			Status:         false,
			DevMessage:     "No Teacher found: " + err.Error(),
			DisplayMessage: "No Teacher found",
		})
	}

	streakEntity, err := streak.GetStreakById(context.Background(), studentData.CustomerId)
	var currentStreak, bestStreak int64
	if err != nil {
		currentStreak = 0
		bestStreak = 0
	} else {
		currentStreak = streakEntity.CurrentStreak
		bestStreak = streakEntity.BestStreak
	}
	homeData := GetHomeRes{
		CurrentStreak: currentStreak,
		BestStreak:    bestStreak,
		Language:      "English",
		TeacherData:   TeacherEntityToAssignedTeacher(teacher),
		ClassIcon:     assignedClass.ClassIcon,
		SchoolName:    teacher.Academy,
		Grade:         studentEntity.Grade,
	}

	return c.Status(fiber.StatusOK).JSON(GetHomeResDto{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Data:           homeData,
	})

}
