package ai

import (
	"github.com/gofiber/fiber/v2"
)

// @Summary generate text
// @Description generate text
// @Tags students
// @Accept json
// @Param student body GenerateTextReqDto true "generate text"
// @Produce json
// @Success 200 {object} GetGeneratedTextResDto
// @Router /api/generate-text [post]
func GenerateText(c *fiber.Ctx) error {

	var (
		data GenerateTextReqDto
	)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetGeneratedTextResDto{
			Status:         false,
			DevMessage:     "failed to parse data: " + err.Error(),
			DisplayMessage: "failed to parse data!",
		})
	}

	response, err := Generate(data.Input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetGeneratedTextResDto{
			Status:         false,
			DevMessage:     "Internal server error: " + err.Error(),
			DisplayMessage: "There's an issue while fetching text!",
		})
	}

	return c.Status(fiber.StatusOK).JSON(GetGeneratedTextResDto{
		Status:         true,
		DevMessage:     "Text generation successful",
		DisplayMessage: "Text generated successfully!",
		Data: GetGeneratedTextRes{
			GeneratedText: response,
		},
	})
}
