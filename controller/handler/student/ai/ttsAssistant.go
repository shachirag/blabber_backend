package ai

import (
	"blabber/utility"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary text to speech
// @Description text to speech
// @Tags students
// @Accept json
// @Param student body TextToSpeechReqDto true "text to speech"
// @Produce json
// @Success 200 {object} GetTextToSpeechResDto
// @Router /api/text-to-speech [post]
func GetTextToSpeech(c *fiber.Ctx) error {

	var (
		data TextToSpeechReqDto
	)

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "failed to parse data: " + err.Error(),
			DisplayMessage: "failed to parse data!",
		})
	}

	tts, err := NewTextToSpeech()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech initialization failed!",
		})
	}

	audioFilePath, err := tts.Speak(data.Text)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to generate speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech generation failed!",
		})
	}

	fileName := fmt.Sprintf("%s_%s", primitive.NewObjectID(), filepath.Base(audioFilePath))
	s3Path := fmt.Sprintf("audio/%s", fileName)

	file, err := os.Open(audioFilePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to open audio file for upload: " + err.Error(),
			DisplayMessage: "Failed to upload audio file!",
		})
	}
	defer file.Close()

	audioFileURL, err := utility.UploadToS3(s3Path, file)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to upload audio file to S3: " + err.Error(),
			DisplayMessage: "Failed to upload audio file!",
		})
	}

	return c.Status(fiber.StatusOK).JSON(GetTextToSpeechResDto{
		Status:         true,
		DevMessage:     "Text-to-Speech generation successful",
		DisplayMessage: "Text has been successfully converted to speech!",
		Data: GetTextToSpeechRes{
			TextToSpeech: audioFileURL,
		},
	})
}
