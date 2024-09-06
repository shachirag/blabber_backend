package addTask

import (
	middleware "blabber/app/router/middleware"
	taskentity "blabber/dataAccess/entity/taskEntity"
	task "blabber/dataAccess/repo/task"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Add task
// @Tags add task
// @Description Add Classes
// @Accept  json
// @Produce  json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body AddTaskReqModel true "add task"
// @Produce json
// @Success 200 {object} AddTaskResModel
// @Router /api/teacher/add-task [post]
func AddTask(c *fiber.Ctx) error {

	var (
		data AddTaskReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	teacherData := middleware.GetCustomerMiddlewareData(c)

	var dueDate time.Time
	if data.DueDate != "" {
		dueDate, err = time.Parse(time.DateTime, data.DueDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
				Status:         false,
				DevMessage:     "Failed to parse dueDate date: " + err.Error(),
				DisplayMessage: "Failed to parse dueDate date",
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "dueDate is mandatory",
			DisplayMessage: "dueDate is mandatory",
		})
	}

	taskData := taskentity.Task{
		ID:         primitive.NewObjectID(),
		TeacherId:  teacherData.CustomerId,
		Attributes: data.Attributes,
		Duration:   data.Duration,
		ClassID:    data.ClassId,
		DueDate:    dueDate,
		IsDeleted:  false,
		Vocab:      data.Vocabulary,
		TaskStatus: "active",
		UpdatedAt:  time.Now().UTC(),
		CreatedAt:  time.Now().UTC(),
	}

	err = task.InsertTaskData(taskData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AddTaskResModel{
			Status:         false,
			DevMessage:     "Failed to add task: " + err.Error(),
			DisplayMessage: "Failed to insert task data",
		})
	}

	response := AddTaskResModel{
		Status:         true,
		DevMessage:     "Task added successfully",
		DisplayMessage: "Task added successfully",
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
