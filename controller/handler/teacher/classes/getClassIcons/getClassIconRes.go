package getClassIcons

import (
	"blabber/dataAccess/repo/misc"

	"github.com/gofiber/fiber/v2"
)

// Get TaskTopicsHandler handles the API request to get task topics data
// @Summary teacher
// @Tags taskTopics
// @Description Retrieve all class icons
// @Accept  json
// @Produce  json
// @Success 200 {object} ClassIconsResModel "Task topics retrieved successfully"
// @Router /api/get-classIcons [get]
func GetClassIconsHandler(c *fiber.Ctx) error {

	classIconDoc, err := misc.GetClassIconsDocument()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ClassIconsResModel{
			Status:         false,
			DevMessage:     "Failed to retrieve classIcons document: " + err.Error(),
			DisplayMessage: "Unable to retrieve classIcons",
		})
	}

	return c.Status(fiber.StatusOK).JSON(ClassIconsResModel{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "classIcons retrieved successfully",
		Data:           classIconDoc.ClassIcons,
	})
}
