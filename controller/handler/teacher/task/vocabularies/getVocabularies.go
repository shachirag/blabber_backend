package vocabularies

import (
	"blabber/dataAccess/repo/misc"

	"github.com/gofiber/fiber/v2"
)

// Get TaskTopicsHandler handles the API request to get task topics data
// @Summary teacher
// @Tags taskTopics
// @Description Retrieve all task topics data
// @Param search query string false "search"
// @Accept  json
// @Produce  json
// @Success 200 {object} VocabulriesResModel "Task topics retrieved successfully"
// @Router /api/get-vocabularies [get]
func GetTaskTopicsHandler(c *fiber.Ctx) error {

	searchByName := c.Query("search", "")

	vocabulriesDoc, err := misc.GetVocabulriesDocument(searchByName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(VocabulriesResModel{
			Status:         false,
			DevMessage:     "Failed to retrieve vocabulries document: " + err.Error(),
			DisplayMessage: "Unable to retrieve vocabulries",
		})
	}

	return c.Status(fiber.StatusOK).JSON(VocabulriesResModel{
		Status:         true,
		DevMessage:     "Success",
		DisplayMessage: "Vocabulries retrieved successfully",
		Data:           vocabulriesDoc.Vocabulries,
	})
}
