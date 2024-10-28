package aiData

import (
	"blabber/utility"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
)

// @Summary generate text and convert to speech
// @Description generate text and convert to speech
// @Tags students
// @Accept json
// @Param student body GenerateTextAndSpeechReqDto true "generate text and convert to speech"
// @Produce json
// @Success 200 {object} GetTextToSpeechResDto
// @Router /api/generate-text-and-speech [post]
func GenerateTextAndSpeech(c *fiber.Ctx) error {
	var data TextToSpeechReqDto

	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "failed to parse data: " + err.Error(),
			DisplayMessage: "failed to parse data!",
		})
	}

	generatedText, err := Generate(data.Input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to generate text: " + err.Error(),
			DisplayMessage: "Text generation failed!",
		})
	}

	splitText := splitTextByPunctuation(generatedText)
	var nonEmptyTextParts []string
	for _, text := range splitText {
		if strings.TrimSpace(text) != "" {
			nonEmptyTextParts = append(nonEmptyTextParts, text)
		}
	}

	abc, _ := json.Marshal(splitText)
	fmt.Println(string(abc))

	tts, err := NewTextToSpeech()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech initialization failed!",
		})
	}

	// errors := make([]error, len(nonEmptyTextParts))
	// wg.Add(1)
	// go func(index int, text string) {
	// 	defer wg.Done()
	// 	audioFilePath, err := tts.Speak(text)
	// 	if err != nil {
	// 		errors[index] = err
	// 		return
	// 	}
	// 	audioBytes, err := os.ReadFile(audioFilePath)
	// 	if err != nil {
	// 		errors[index] = err
	// 		return
	// 	}
	// 	audioURLs[index] = base64.StdEncoding.EncodeToString(audioBytes)
	// }(0, nonEmptyTextParts[0])

	// for _, err := range errors {
	// 	if err != nil {
	// 		fmt.Println("Error generating audio:", err)
	// 	}
	// }

	audioURLs := make([]string, len(nonEmptyTextParts))
	audioFilePath, err := tts.Speak(nonEmptyTextParts[0])
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Error generating audio for first text part: " + err.Error(),
			DisplayMessage: "Audio generation failed!",
		})
	}

	audioBytes, err := os.ReadFile(audioFilePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Error reading audio file: " + err.Error(),
			DisplayMessage: "Audio generation failed!",
		})
	}
	audioURLs[0] = base64.StdEncoding.EncodeToString(audioBytes)

	for i := 1; i < len(nonEmptyTextParts); i++ {
		fileName := fmt.Sprintf("audio/audio_%d.mp3", i)
		audioURLs[i] = fmt.Sprintf("%s/%s", os.Getenv("S3_BUCKET_URL"), fileName)
	}

	response := GetTextToSpeechResDto{
		Status:         true,
		DevMessage:     "Text-to-Speech generation in progress",
		DisplayMessage: "Text-to-Speech generation started successfully!",
		GeneratedText:  generatedText,
		Data:           audioURLs,
	}
	c.Status(fiber.StatusOK).JSON(response)

	var wg sync.WaitGroup
	for i := 1; i < len(nonEmptyTextParts); i++ {
		wg.Add(1)
		go func(index int, text string) {
			defer wg.Done()
			audioFilePath, err := tts.Speak(text)
			if err != nil {
				fmt.Println("Error generating audio for index:", index, err)
				return
			}
			fileName := fmt.Sprintf("audio_%d.mp3", index)
			s3Path := fmt.Sprintf("audio/%s", fileName)

			file, err := os.Open(audioFilePath)
			if err != nil {
				fmt.Println("Error opening audio file for index:", index, err)
				return
			}
			defer file.Close()

			if _, err := utility.UploadToS3(s3Path, file); err != nil {
				fmt.Println("Error uploading audio to S3 for index:", index, err)
			}
		}(i, nonEmptyTextParts[i])
	}

	wg.Wait()

	return nil
}

func splitTextByPunctuation(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return r == '.' || r == '?' || r == '!'
	})
}

func Generate(input string) (string, error) {
	messages := []Message{
		{
			Role:    "user",
			Content: input,
		},
	}

	reqBody, err := json.Marshal(OpenAIRequest{
		Model:    "gpt-3.5-turbo",
		Messages: messages,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENAI_API_KEY"))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	var openAIResponse OpenAIResponse
	err = json.Unmarshal(body, &openAIResponse)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %v", err)
	}

	if len(openAIResponse.Choices) > 0 {
		return openAIResponse.Choices[0].Message.Content, nil
	}

	return "", fmt.Errorf("no response from OpenAI")
}

func NewTextToSpeech() (*TextToSpeech, error) {
	speakingDir := filepath.Join(".", "speaking_dir")

	if _, err := os.Stat(speakingDir); os.IsNotExist(err) {
		err := os.Mkdir(speakingDir, os.ModePerm)
		if err != nil {
			return nil, fmt.Errorf("failed to create directory: %v", err)
		}
	}

	return &TextToSpeech{
		SpeakingDir: speakingDir,
		Counter:     0,
	}, nil
}

func (tts *TextToSpeech) Speak(text string) (string, error) {

	requestBody, err := json.Marshal(OpenAIRequestInTTS{
		Model: "tts-1",
		Voice: "nova",
		Input: text,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}
	fmt.Printf("Requesting speech generation for text: %s\n", text)
	req, err := http.NewRequest("POST", "https://api.openai.com/v1/audio/speech", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENAI_API_KEY"))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("received non-200 response: %v, failed to read body: %v", resp.Status, err)
		}

		defer resp.Body.Close()
		return "", fmt.Errorf("received non-200 response: %v body:%s", resp.Status, string(bodyBytes))
	}

	audioFilePath := filepath.Join(tts.SpeakingDir, fmt.Sprintf("output_%d.mp3", tts.Counter))

	file, err := os.Create(audioFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to save audio file: %v", err)
	}

	tts.Counter++

	return audioFilePath, nil
}

type GetTextToSpeechResDto struct {
	Status         bool     `json:"status"`         // Status of the operation.
	DevMessage     string   `json:"devMessage"`     // Developer-specific message.
	DisplayMessage string   `json:"displayMessage"` // Display message for the user.
	GeneratedText  string   `json:"generatedText"`  // Display message for the user.
	Data           []string `json:"data"`           // Data object that includes TTS details.
}

type GetTextToSpeechResData struct {
	AudioURLs []string `json:"audioURLs"`
}

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Choice struct {
	Message Message `json:"message"`
}

type OpenAIResponse struct {
	Choices []Choice `json:"choices"`
}

type OpenAIRequestInTTS struct {
	Model string `json:"model"`
	Voice string `json:"voice"`
	Input string `json:"input"`
}

type TextToSpeech struct {
	SpeakingDir string
	Counter     int
}

type TextToSpeechReqDto struct {
	Input string `json:"input"`
}
