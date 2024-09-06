package taskDetail

import (
	taskentity "blabber/dataAccess/entity/taskEntity"
	"blabber/dataAccess/repo/task"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Fetch task detail
// @Description Fetch task detail
// @Tags teacher
// @Accept application/json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param taskId query string true "taskId"
// @Produce json
// @Success 200 {object} GetTasksDetailRes
// @Router /api/teacher/task-detail [get]
func FetchTaskDetail(c *fiber.Ctx) error {

	taskId := c.Query("taskId")
	if taskId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "taskId is missing in the request",
			DisplayMessage: "taskId is mandatory",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "Invalid task ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	taskEntity, err := task.GetTaskById(taskObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "No task found: " + err.Error(),
			DisplayMessage: "No task found",
		})
	}

	if taskEntity == nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTasksDetailRes{
			Status:         false,
			DevMessage:     "Task comes nil: " + err.Error(),
			DisplayMessage: "No task found",
		})
	}

	taskDetailResponse := convertTaskEntityToResponse(*taskEntity)

	return c.Status(fiber.StatusOK).JSON(GetTasksDetailRes{
		Status:         true,
		DevMessage:     "Data Fetched Successfully",
		DisplayMessage: "Data Fetched Successfully",
		Data:           taskDetailResponse,
	})
}

func convertTaskEntityToResponse(taskEntity taskentity.Task) TasksDetailResponse {
	return TasksDetailResponse{
		ID:         taskEntity.ID,
		Attributes: taskEntity.Attributes,
		CreatedAt:  taskEntity.CreatedAt,
		DueDate:    taskEntity.DueDate,
		Duration:   taskEntity.Duration,
		Name:       taskEntity.Name,
		UpdatedAt:  taskEntity.UpdatedAt,
		Vocab:      taskEntity.Vocab,
		TaskStatus: taskEntity.TaskStatus,
	}
}
