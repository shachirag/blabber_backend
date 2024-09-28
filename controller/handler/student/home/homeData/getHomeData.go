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

	teacher, err := teacher.GetTeacherById(studentEntity.TeacherId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetHomeResDto{
			Status:         false,
			DevMessage:     "Failed to get teacher: " + err.Error(),
			DisplayMessage: "Failed to get teacher",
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
		TeacherData: TeacherData{
			Id:           teacher.ID,
			FirstName:    teacher.FirstName,
			LastName:     teacher.LastName,
			ProfileImage: teacher.ProfileImage,
		},
		ClassIcon:  "https://cdn-icons-png.flaticon.com/512/3352/3352938.png",
		SchoolName: teacher.Academy,
		Grade:      studentEntity.Grade,
	}

	return c.Status(fiber.StatusOK).JSON(GetHomeResDto{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Data:           homeData,
	})
}
