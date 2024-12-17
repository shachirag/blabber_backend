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
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"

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

		encodedTaskTopics := url.QueryEscape(taskEntity.TaskTopic)
		initURL := fmt.Sprintf("%s/init/%s?topic_name=%s", os.Getenv("PYTHON_SERVER_URL"), studentData.CustomerId.Hex(), encodedTaskTopics)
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

		splitText := SplitTextByPunctuation(content)

		tts, err := NewTextToSpeech()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech initialization failed!",
			})
		}

		type ttsResult struct {
			sequence    int
			audioBase64 string
			err         error
		}

		resultChan := make(chan ttsResult, len(splitText))
		var wg sync.WaitGroup

		for index, fragment := range splitText {
			wg.Add(1)
			go func(index int, text string) {
				defer wg.Done()

				audioFilePath, err := tts.Speak(text)
				if err != nil {
					resultChan <- ttsResult{sequence: index, err: err}
					return
				}

				audioData, err := os.ReadFile(audioFilePath)
				if err != nil {
					resultChan <- ttsResult{sequence: index, err: err}
					return
				}

				audioBase64 := base64.StdEncoding.EncodeToString(audioData)
				resultChan <- ttsResult{sequence: index, audioBase64: audioBase64}
			}(index, fragment)
		}

		go func() {
			wg.Wait()
			close(resultChan)
		}()

		var audioResults []ttsResult
		for result := range resultChan {
			if result.err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
					Status:         false,
					DevMessage:     "Failed to generate speech: " + result.err.Error(),
					DisplayMessage: "Text-to-Speech generation failed!",
				})
			}
			audioResults = append(audioResults, result)
		}

		// Sort results by sequence
		sort.Slice(audioResults, func(i, j int) bool {
			return audioResults[i].sequence < audioResults[j].sequence
		})

		// Extract base64 audio into an ordered array
		var audioBase64Array []string
		for _, result := range audioResults {
			audioBase64Array = append(audioBase64Array, result.audioBase64)
		}

		return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
			Status:         true,
			DevMessage:     "APIs called successfully",
			DisplayMessage: "Success",
			GeneratedText:  content,
			Data:           audioBase64Array,
		})

	} else if data.Type == "message" {

		// startTime := time.Now()

		if data.Message == nil || data.PassesSeconds == nil {
			return c.Status(fiber.StatusBadRequest).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Message and PassesSeconds are required for type 'message'",
				DisplayMessage: "Invalid Request",
			})
		}

		// Measure time to generate API URL
		// apiStartTime := time.Now()

		message := ""
		var passedSeconds int64
		if data.Message != nil {
			message = *data.Message
		}

		encodedMessage := url.QueryEscape(message)

		if data.PassesSeconds != nil {
			passedSeconds = *data.PassesSeconds
		}

		generateURL := fmt.Sprintf("%s/generate_response/%s?message=%s&timestamp=%d", os.Getenv("PYTHON_SERVER_URL"), studentData.CustomerId.Hex(), encodedMessage, passedSeconds)
		req, err := http.NewRequest(http.MethodPut, generateURL, nil)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to create generate_response API request: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		fmt.Println(generateURL)

		// Measure time to complete HTTP request
		// generateRespStartTime := time.Now()
		generateResp, err := http.DefaultClient.Do(req)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to call generate_response API: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}
		defer generateResp.Body.Close()

		// Log time taken for the HTTP request
		// fmt.Printf("Time taken for HTTP request: %s\n", time.Since(generateRespStartTime))

		generateRespBody, err := io.ReadAll(generateResp.Body)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to read generate_response API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		var generateResponse map[string]interface{}
		err = json.Unmarshal(generateRespBody, &generateResponse)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Failed to unmarshal generate_response API response: " + err.Error(),
				DisplayMessage: "Internal Error",
			})
		}

		content, ok := generateResponse["content"].(string)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
				Status:         false,
				DevMessage:     "Content not found in Init API response",
				DisplayMessage: "Internal Error",
			})
		}

		splitText := SplitTextByPunctuation(content)
		tts, err := NewTextToSpeech()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
				Status:         false,
				DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
				DisplayMessage: "Text-to-Speech initialization failed!",
			})
		}

		// Start Text-to-Speech generation timer
		// ttsStartTime := time.Now()

		type ttsResult struct {
			sequence    int
			audioBase64 string
			err         error
		}

		resultChan := make(chan ttsResult, len(splitText))
		var wg sync.WaitGroup

		for index, fragment := range splitText {
			wg.Add(1)
			go func(index int, text string) {
				defer wg.Done()

				audioFilePath, err := tts.Speak(text)
				if err != nil {
					resultChan <- ttsResult{sequence: index, err: err}
					return
				}

				audioData, err := os.ReadFile(audioFilePath)
				if err != nil {
					resultChan <- ttsResult{sequence: index, err: err}
					return
				}

				audioBase64 := base64.StdEncoding.EncodeToString(audioData)
				resultChan <- ttsResult{sequence: index, audioBase64: audioBase64}
			}(index, fragment)
		}

		go func() {
			wg.Wait()
			close(resultChan)
		}()

		var audioResults []ttsResult
		for result := range resultChan {
			if result.err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
					Status:         false,
					DevMessage:     "Failed to generate speech: " + result.err.Error(),
					DisplayMessage: "Text-to-Speech generation failed!",
				})
			}
			audioResults = append(audioResults, result)
		}

		// Sort results by sequence
		sort.Slice(audioResults, func(i, j int) bool {
			return audioResults[i].sequence < audioResults[j].sequence
		})

		// Extract base64 audio into an ordered array
		var audioBase64Array []string
		for _, result := range audioResults {
			audioBase64Array = append(audioBase64Array, result.audioBase64)
		}
		return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
			Status:         true,
			DevMessage:     "APIs called successfully",
			DisplayMessage: "Success",
			GeneratedText:  content,
			Data:           audioBase64Array,
		})
	}
	return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
		Status:         false,
		DevMessage:     "Invalid Type",
		DisplayMessage: "Invalid Request",
	})
}

func SplitTextByPunctuation(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '?' || r == '!'
	})
}
