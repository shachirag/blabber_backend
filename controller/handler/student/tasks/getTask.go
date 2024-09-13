package tasks

// import (
// 	middleware "blabber/app/router/middleware"
// 	"blabber/dataAccess/repo/streak"
// 	task "blabber/dataAccess/repo/task"
// 	"context"

// 	"github.com/gofiber/fiber/v2"
// )

// // Teacher Login teacher data
// // @Summary home page
// // @Description teacher data
// // @Tags students
// // @Accept  json
// // @Success 200 {object} GetTasksRes "OTP sent successfully"
// // @Router /api/student/get-tasks [get]
// func FetchTasksListing(c *fiber.Ctx) error {
// 	studentData := middleware.GetCustomerMiddlewareData(c)

// 	taskEntity, err := task.FetchStudentsSideTasksWithouPaginationFromDB(studentData.CustomerId)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksRes{
// 			Status:         false,
// 			DevMessage:     "Internal server error: " + err.Error(),
// 			DisplayMessage: "There's an issue while fetching class details!",
// 		})
// 	}

// 	taskModel := TaskEntityToModel(taskEntity)

// 	streakEntity, err := streak.GetStreakById(context.Background(), studentData.CustomerId)
// 	if err != nil {
// 		return c.Status(fiber.StatusOK).JSON(GetTasksRes{
// 			Status:         true,
// 			DevMessage:     "Success",
// 			DisplayMessage: "Data fetched successfully",
// 			CurrentStreak:  0,
// 			Data:           taskModel,
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(GetTasksRes{
// 		Status:         true,
// 		DevMessage:     "Success",
// 		DisplayMessage: "Data fetched successfully",
// 		CurrentStreak:  streakEntity.CurrentStreak,
// 		Data:           taskModel,
// 	})
// }

