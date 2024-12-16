package ai

import (
	middleware "blabber/app/router/middleware"
	"blabber/dataAccess/repo/task"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

// @Summary Init Message
// @Tags teacher
// @Description Init Message
// @Accept  json
// @Produce  json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param teacher body InitMessageReqDto true "add class"
// @Produce json
// @Success 200 {object} InitMessageResDto
// @Router /api/student/init-message [post]
func InitOrMessage(c *fiber.Ctx) error {
	var (
		data InitMessageReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	studentData := middleware.GetCustomerMiddlewareData(c)

	if data.Type == "init" {

		if data.TaskId == nil {
			return c.Status(fiber.StatusBadRequest).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Task ID is required for type 'init'",
				DisplayMessage: "Task ID is required",
			})
		}

		taskEntity, err := task.GetTaskById(*data.TaskId)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "No task found: " + err.Error(),
				DisplayMessage: "No task found",
			})
		}

		initURL := fmt.Sprintf("https://r223brnpeg.ap-south-1.awsapprunner.com/init/%s?topic_name=%s", studentData.CustomerId, taskEntity.TaskTopic)
		initPayload := taskEntity.Vocab

		initBody, err := json.Marshal(initPayload)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to marshal init payload: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		initResp, err := http.Post(initURL, "application/json", bytes.NewBuffer(initBody))
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to call init API: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}
		defer initResp.Body.Close()

		initRespBody, err := io.ReadAll(initResp.Body)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to read init API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}
		fmt.Println("Init API Response:", string(initRespBody))

		var initResponse map[string]interface{}
		err = json.Unmarshal(initRespBody, &initResponse)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to unmarshal Init API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		content, ok := initResponse["content"].(string)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Content not found in Init API response",
				DisplayMessage: "Internal Error",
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

		audioFilePath, err := tts.Speak(content)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to generate speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech generation failed!",
			})
		}

		audioData, err := os.ReadFile(audioFilePath)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to generate speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech generation failed!",
			})
		}

		audioBase64 := base64.StdEncoding.EncodeToString(audioData)

		return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
			Status:         true,
			DevMessage:     "APIs called successfully",
			DisplayMessage: "Success",
			Data:           audioBase64,
		})

	} else if data.Type == "message" {

		if data.Message == nil || data.PassesSeconds == nil {
			return c.Status(fiber.StatusBadRequest).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Message and PassesSeconds are required for type 'message'",
				DisplayMessage: "Invalid Request",
			})
		}

		message := ""
		var passedSeconds int64
		if data.Message != nil {
			message = *data.Message
		}

		if data.PassesSeconds != nil {
			passedSeconds = *data.PassesSeconds
		}

		generateURL := fmt.Sprintf("https://r223brnpeg.ap-south-1.awsapprunner.com/generate_response/%s?message=%s&timestamp=%d",
			studentData.CustomerId, message, passedSeconds)

		req, err := http.NewRequest(http.MethodPut, generateURL, nil)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to create generate_response API request: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		generateResp, err := http.DefaultClient.Do(req)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to call generate_response API: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}
		defer generateResp.Body.Close()

		generateRespBody, err := io.ReadAll(generateResp.Body)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to read generate_response API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		var initResponse map[string]interface{}
		err = json.Unmarshal(generateRespBody, &initResponse)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to unmarshal Init API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		content, ok := initResponse["content"].(string)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Content not found in Init API response",
				DisplayMessage: "Internal Error",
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

		audioFilePath, err := tts.Speak(content)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to generate speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech generation failed!",
			})
		}

		audioData, err := os.ReadFile(audioFilePath)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to generate speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech generation failed!",
			})
		}

		audioBase64 := base64.StdEncoding.EncodeToString(audioData)

		return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
			Status:         true,
			DevMessage:     "APIs called successfully",
			DisplayMessage: "Success",
			Data:           audioBase64,
		})

		fmt.Println("Generate Response API Response:", string(generateRespBody))
	}

	return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
		Status:         false,
		DevMessage:     "Failed",
		DisplayMessage: "Failed",
	})
}
