package taskTopicsListing

import (
	"blabber/dataAccess/repo/misc"

	"github.com/gofiber/fiber/v2"
)

// GetTaskTopicsHandler handles the API request to get task topics data
// @Summary teacher
// @Tags teacher
// @Description Retrieve all task topics data
// @Accept  json
// @Produce  json
// @Success 200 {object} TaskTopicsResModel "Task topics retrieved successfully"
// @Router /api/task-topics [get]
func GetTaskTopicsHandler(c *fiber.Ctx) error {
	taskTopicDoc, err := misc.GetTaskTopicDocument()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(TaskTopicsResModel{
			Status:         false,
			DevMessage:     "Failed to retrieve task topics document: " + err.Error(),
			DisplayMessage: "Unable to retrieve task topics",
		})
	}

	taskTopics := make([]TaskTopicsRes, len(taskTopicDoc.TaskTopics))
	for i, topic := range taskTopicDoc.TaskTopics {
		taskTopics[i] = TaskTopicsRes{
			Name: topic.Name,
			Icon: topic.Icon,
		}
	}

	return c.Status(fiber.StatusOK).JSON(TaskTopicsResModel{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Task topics retrieved successfully",
		Data:           taskTopics,
	})
}
