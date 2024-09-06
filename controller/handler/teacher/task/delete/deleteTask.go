package deleteTask

import (
	"blabber/dataAccess/repo/task"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete task
// @Description delete task
// @Tags teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "task ID"
// @Produce json
// @Success 200 {object} DeleteTaskResModel
// @Router /api/teacher/delete-task/{id} [delete]
func DeleteTask(c *fiber.Ctx) error {

	taskId := c.Params("id")
	if taskId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteTaskResModel{
			Status:         false,
			DevMessage:     "task ID is missing in the request",
			DisplayMessage: "Invalid request!",
		})
	}

	taskObjID, err := primitive.ObjectIDFromHex(taskId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteTaskResModel{
			Status:         false,
			DevMessage:     "Invalid task ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	err = task.CheckActivTaskByTaskId(taskObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteTaskResModel{
			Status:         false,
			DevMessage:     "Cannot delete task as it is currently active: " + err.Error(),
			DisplayMessage: "You cannot delete this task because it is currently active.",
		})
	}

	filter := bson.M{"_id": taskObjID}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	err = task.DeleteTaskInDB(filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(DeleteTaskResModel{
			Status:         false,
			DevMessage:     "Failed to delete task: " + err.Error(),
			DisplayMessage: "fialed to delete data",
		})
	}

	return c.Status(fiber.StatusOK).JSON(DeleteTaskResModel{
		Status:         true,
		DevMessage:     "Deleted Successfully",
		DisplayMessage: "Deleted Successfully",
	})
}
