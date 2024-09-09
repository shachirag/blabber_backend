package upcommingTasks

import (
	middleware "blabber/app/router/middleware"
	task "blabber/dataAccess/repo/task"

	"github.com/gofiber/fiber/v2"
)

// Teacher Login teacher data
// @Summary home page
// @Description teacher data
// @Tags students
// @Accept  json
// @Success 200 {object} GetTasksResDto "OTP sent successfully"
// @Router /api/student/get-upcomming-tasks [get]
func GetUpcommingTasks(c *fiber.Ctx) error {
	studentData := middleware.GetCustomerMiddlewareData(c)

	taskEntity, err := task.FetchStudentsSideTasksWithouPaginationFromDB(studentData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTasksResDto{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching class details!",
		})
	}

	taskModel := TaskEntityToModel(taskEntity)

	return c.Status(fiber.StatusOK).JSON(GetTasksResDto{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Data fetched successfully",
		Data:           taskModel,
	})
}
