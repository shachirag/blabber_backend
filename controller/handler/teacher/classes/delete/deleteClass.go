package deleteClass

import (
	classes "blabber/dataAccess/repo/classes"
	"blabber/dataAccess/repo/task"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary delete class
// @Description delete class
// @Tags teacher
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param id path string true "class ID"
// @Produce json
// @Success 200 {object} DeleteClassResModel
// @Router /api/teacher/delete-class/{id} [delete]
func DeleteClass(c *fiber.Ctx) error {

	classId := c.Params("id")
	if classId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteClassResModel{
			Status:         false,
			DevMessage:     "class ID is missing in the request",
			DisplayMessage: "Invalid request!",
		})
	}

	classObjID, err := primitive.ObjectIDFromHex(classId)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteClassResModel{
			Status:         false,
			DevMessage:     "Invalid class ID format",
			DisplayMessage: "Invalid request!",
		})
	}

	err = task.CheckActivTaskByClassId(classObjID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(DeleteClassResModel{
			Status:         false,
			DevMessage:     "Cannot delete class with active tasks: " + err.Error(),
			DisplayMessage: "You cannot delete this class because there are active tasks.",
		})
	}

	filter := bson.M{"_id": classObjID}

	update := bson.M{
		"$set": bson.M{
			"isDeleted": true,
			"updatedAt": time.Now().UTC(),
		},
	}

	err = classes.DeleteClassInDB(filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(DeleteClassResModel{
			Status:         false,
			DevMessage:     "Failed to delete class: " + err.Error(),
			DisplayMessage: "fialed to delete data",
		})
	}

	return c.Status(fiber.StatusOK).JSON(DeleteClassResModel{
		Status:         true,
		DevMessage:     "Deleted Successfully",
		DisplayMessage: "Deleted Successfully",
	})
}
