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
	var data InitMessageReqDto

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Failed to parse request body: " + err.Error(),
			DisplayMessage: "Invalid Request",
		})
	}

	switch data.Type {
	case "init":
		return InitHandler(c, data)
	case "message":
		return MessageHandler(c, data)
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Invalid Type",
			DisplayMessage: "Invalid Request",
		})
	}
}

func InitHandler(c *fiber.Ctx, data InitMessageReqDto) error {
	studentData := middleware.GetCustomerMiddlewareData(c)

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

	audioBase64Array, err := generateAudioForTextFragments(splitText, tts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Failed to generate speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech generation failed!",
		})
	}

	return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
		Status:         true,
		DevMessage:     "APIs called successfully",
		DisplayMessage: "Success",
		GeneratedText:  content,
		Data:           audioBase64Array,
	})
}

func MessageHandler(c *fiber.Ctx, data InitMessageReqDto) error {
	studentData := middleware.GetCustomerMiddlewareData(c)

	if data.Message == nil || data.PassesSeconds == nil {
		return c.Status(fiber.StatusBadRequest).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Message and PassesSeconds are required for type 'message'",
			DisplayMessage: "Invalid Request",
		})
	}

	message := *data.Message
	encodedMessage := url.QueryEscape(message)
	passedSeconds := *data.PassesSeconds

	generateURL := fmt.Sprintf("%s/generate_response/%s?message=%s&timestamp=%d", os.Getenv("PYTHON_SERVER_URL"), studentData.CustomerId.Hex(), encodedMessage, passedSeconds)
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
			DevMessage:     "Content not found in generate_response API response",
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

	audioBase64Array, err := generateAudioForTextFragments(splitText, tts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(InitMessageResDto{
			Status:         false,
			DevMessage:     "Failed to generate speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech generation failed!",
		})
	}

	return c.Status(fiber.StatusOK).JSON(InitMessageResDto{
		Status:           true,
		DevMessage:       "APIs called successfully",
		DisplayMessage:   "Success",
		GeneratedText:    content,
		ConversationDone: data.ConversationDone,
		Data:             audioBase64Array,
	})
}

func generateAudioForTextFragments(fragments []string, tts *TextToSpeech) ([]string, error) {
	audioBase64Chnl := make(chan *AudioBase64ChannelModel)

	for i1, fragment := range fragments {
		go textToSpeech(i1, fragment, audioBase64Chnl, tts)
	}

	var audioBase64ChannelModelArr = []*AudioBase64ChannelModel{}
	for i := 0; i < len(fragments); i++ {
		audioBase64ChannelModelArr = append(audioBase64ChannelModelArr, <-audioBase64Chnl)
	}

	sort.Slice(audioBase64ChannelModelArr, func(i, j int) bool {
		return audioBase64ChannelModelArr[i].Index < audioBase64ChannelModelArr[j].Index
	})

	var audioBase64Array = []string{}
	for _, audioBase64ChannelModel := range audioBase64ChannelModelArr {
		audioBase64Array = append(audioBase64Array, audioBase64ChannelModel.Base64)
	}

	return audioBase64Array, nil
}

func textToSpeech(i int, fragment string, audioChanl chan *AudioBase64ChannelModel, tts *TextToSpeech) {
	audioData, err := tts.Speak(fragment)
	if err != nil {
		return
	}

	// audioData, err := os.ReadFile(audioFilePath)
	// if err != nil {
	// 	return
	// }

	audioBase64ChannelModel := AudioBase64ChannelModel{
		Base64: base64.StdEncoding.EncodeToString([]byte(audioData)),
		Index:  i,
	}
	audioChanl <- &audioBase64ChannelModel
}

func SplitTextByPunctuation(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '?' || r == '!'
	})
}
