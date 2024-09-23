package editTask

import (
	task "blabber/dataAccess/repo/task"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary Update task
// @Description Update task
// @Tags teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "task ID"
// @Param teacher body EditTaskReqModel true "Update task"
// @Produce json
// @Success 200 {object} EditTaskResModel
// @Router /api/teacher/update-task/{id} [put]
func UpdateTask(c *fiber.Ctx) error {

	var (
		data EditTaskReqModel
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	taskId := c.Params("id")
	if taskId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "task ID is missing in the request",
			DisplayMessage: "Invalid request!",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "Invalid task ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	existingTaskFilter := bson.M{
		"name":       data.TaskName,
		"classId":    data.ClassId,
		"taskStatus": "active",
	}

	existingTask, err := task.GetTaskByFilter(existingTaskFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     fmt.Sprintf("Failed to check existing tasks: %v", err),
			DisplayMessage: "Failed to check existing tasks",
		})
	}

	if existingTask != nil && existingTask.ID != taskObjID {
		return c.Status(fiber.StatusBadRequest).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "This group already has an existing task with this name",
			DisplayMessage: "This group already has an existing task with this name",
		})
	}

	var dueDate time.Time
	if data.DueDate != "" {
		dueDate, err = time.Parse(time.DateTime, data.DueDate)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(EditTaskResModel{
				Status:         false,
				DevMessage:     "Failed to parse dueDate date: " + err.Error(),
				DisplayMessage: "Failed to parse dueDate date",
			})
		}
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "dueDate is mandatory",
			DisplayMessage: "dueDate is mandatory",
		})
	}

	filter := bson.M{"_id": taskObjID}

	update := bson.M{
		"$set": bson.M{
			"taskTopic": data.TaskTopic,
			"taskIcon":  data.TaskIcon,
			"dueDate":   dueDate,
			"duration":  data.Duration,
			"name":      data.TaskName,
			"vocab":     data.Vocabulary,
			"updatedAt": time.Now().UTC(),
		},
	}

	err = task.UpdateTaskInDB(context.Background(), filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(EditTaskResModel{
			Status:         false,
			DevMessage:     "Failed to update task: " + err.Error(),
			DisplayMessage: "fialed to update data",
		})
	}

	return c.Status(fiber.StatusOK).JSON(EditTaskResModel{
		Status:         true,
		DevMessage:     "Data Updated Successfully",
		DisplayMessage: "Data Updated Successfully",
	})
}
