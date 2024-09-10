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

// package tasks

// import (
// 	middleware "blabber/app/router/middleware"
// 	"blabber/dataAccess/repo/streak"
// 	"blabber/dataAccess/repo/task"
// 	"context"
// 	"math"
// 	"strconv"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// // @Summary tasks listing
// // @Description tasks listing
// // @Tags students
// // @Accept application/json
// //
// //	@Param Authorization header	string true	"Authentication header"
// //
// // @Param page query int false "Page no. to fetch the products for 1"
// // @Param perPage query int false "Limit of products to fetch is 15"
// // @Produce json
// // @Success 200 {object} GetTasksPaginationRes
// // @Router /api/student/get-tasks [get]
// func FetchTasksListing(c *fiber.Ctx) error {

// 	page, _ := strconv.Atoi(c.Query("page", "1"))
// 	limit, _ := strconv.Atoi(c.Query("perPage", "15"))

// 	studentData := middleware.GetCustomerMiddlewareData(c)

// 	tasks, totalCount, err := task.FetchStudentsSideTasksFromDB(page, limit, studentData.CustomerId)
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return c.Status(fiber.StatusNotFound).JSON(GetTasksPaginationRes{
// 				Status:  false,
// 				Message: "tasks not found",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksPaginationRes{
// 			Status:  false,
// 			Message: "Failed to fetch tasks from MongoDB: " + err.Error(),
// 		})
// 	}

// 	response := TasksPaginationResponse{
// 		Total:       0,
// 		PerPage:     limit,
// 		CurrentPage: page,
// 		TotalPages:  0,
// 		Tasks:       []GetTaskRes{},
// 	}

// 	for _, task := range tasks {
// 		taskRes := GetTaskRes{
// 			Id:         task.ID,
// 			Attributes: task.Attributes,
// 			Name:       task.Name,
// 			Vocab:      task.Vocab,
// 			DueDate:    task.DueDate,
// 			Duration:   task.Duration,
// 		}
// 		response.Tasks = append(response.Tasks, taskRes)
// 	}

// 	streakEntity, err := streak.GetStreakById(context.Background(), studentData.CustomerId)
// 	if err != nil {
// 		return c.Status(fiber.StatusOK).JSON(GetTasksPaginationRes{
// 			Status:        true,
// 			Message:       "Sucessfully fetched data",
// 			CurrentStreak: 0,
// 			Data:          response,
// 		})
// 	}

// 	response.Total = int(totalCount)
// 	response.TotalPages = int(math.Ceil(float64(response.Total) / float64(response.PerPage)))

// 	finalResponse := GetTasksPaginationRes{
// 		Status:        true,
// 		Message:       "Sucessfully fetched data",
// 		CurrentStreak: streakEntity.CurrentStreak,
// 		Data:          response,
// 	}
// 	return c.Status(fiber.StatusOK).JSON(finalResponse)
// }
