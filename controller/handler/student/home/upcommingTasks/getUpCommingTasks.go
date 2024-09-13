package upcommingTasks

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/repo/streak"
	"blabber/dataAccess/repo/task"
	"context"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

// Teacher Login teacher data
// @Summary home page
// @Description teacher data
// @Tags students
// @Accept  json
// @Success 200 {object} GetTasksRes "OTP sent successfully"
// @Router /api/student/get-upcomming-tasks [get]
func GetUpcommingTasks(c *fiber.Ctx) error {

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

	studentData := middleware.GetCustomerMiddlewareData(c)

	tasks, totalCount, err := task.FetchStudentsSideTasksFromDB(page, limit, studentData.CustomerId)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(GetTasksRes{
				Status:         false,
				DevMessage:     "tasks not found",
				DisplayMessage: "tasks not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksRes{
			Status:         false,
			DevMessage:     "Failed to fetch tasks from MongoDB: " + err.Error(),
			DisplayMessage: "Failed to fetch task",
		})
	}

	response := TasksPaginationResponse{
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		TotalPages:  0,
		Tasks:       []GetTaskRes{},
	}

	for _, task := range tasks {
		taskRes := GetTaskRes{
			Id:        task.ID,
			TaskTopic: task.TaskTopic,
			TaskIcon:  task.TaskIcon,
			Name:      task.Name,
			Vocab:     task.Vocab,
			DueDate:   task.DueDate,
			Duration:  task.Duration,
		}
		response.Tasks = append(response.Tasks, taskRes)
	}

	streakEntity, err := streak.GetStreakById(context.Background(), studentData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(GetTasksRes{
			Status:         true,
			DevMessage:     "Sucessfully fetched data",
			DisplayMessage: "Sucessfully fetched data",
			CurrentStreak:  0,
			Data:           response,
		})
	}

	response.Total = int(totalCount)
	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

	finalResponse := GetTasksRes{
		Status:         true,
		DevMessage:     "Sucessfully fetched data",
		DisplayMessage: "Sucessfully fetched data",
		CurrentStreak:  streakEntity.CurrentStreak,
		Data:           response,
	}
	return c.Status(fiber.StatusOK).JSON(finalResponse)
}

// package upcommingTasks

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
// // @Router /api/student/get-upcomming-tasks [get]
// func GetUpcommingTasks(c *fiber.Ctx) error {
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

// 	if len(taskModel) == 0 {
// 		return c.Status(fiber.StatusOK).JSON(GetTasksRes{
// 			Status:         true,
// 			DevMessage:     "No Data Found",
// 			DisplayMessage: "No Data Found",
// 			Data:           []GetTaskRes{},
// 			CurrentStreak:  streakEntity.CurrentStreak,
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(GetTasksRes{
// 		Status:         true,
// 		DevMessage:     "Success",
// 		DisplayMessage: "Data fetched successfully",
// 		Data:           taskModel,
// 		CurrentStreak:  streakEntity.CurrentStreak,
// 	})
// }
