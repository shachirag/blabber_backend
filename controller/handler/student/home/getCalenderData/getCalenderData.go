package getCalenderData

import (
	middleware "blabber/app/router/middleware"
	task "blabber/dataAccess/repo/task"

	"github.com/gofiber/fiber/v2"
)

// Teacher get all upcomming task dates
// @Summary home page
// @Description get all upcomming task dates
// @Tags students
// @Accept  json
// @Success 200 {object} GetCalenderResDto "OTP sent successfully"
// @Router /api/student/get-upcomming-tasks-dates [get]
func GetUpcommingTasksDates(c *fiber.Ctx) error {
	studentData := middleware.GetCustomerMiddlewareData(c)

	taskEntity, err := task.FetchStudentsSideTasksWithouPaginationFromDB(studentData.CustomerId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetCalenderResDto{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching class details!",
		})
	}

	upcomingTasks := task.FilterUpcomingTasks(taskEntity)

	taskModel := TaskEntityToModel(upcomingTasks)

	if len(taskModel) == 0 {
		return c.Status(fiber.StatusOK).JSON(GetCalenderResDto{
			Status:         true,
			DevMessage:     "No Data Found",
			DisplayMessage: "No Data Found",
			Data:           []GetCalenderRes{},
		})
	}

	return c.Status(fiber.StatusOK).JSON(GetCalenderResDto{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Data fetched successfully",
		Data:           taskModel,
	})
}
