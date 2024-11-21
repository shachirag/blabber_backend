package completeTask

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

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

	tts, err := NewTextToSpeech()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech initialization failed!",
		})
	}

	var wg sync.WaitGroup
	audioChan := make(chan struct {
		index int
		audio string
		err   error
	}, len(nonEmptyTextParts))

	for i, text := range nonEmptyTextParts {
		wg.Add(1)
		go func(index int, text string) {
			defer wg.Done()
			audioBytes, err := tts.Speak(text)
			if err != nil {
				audioChan <- struct {
					index int
					audio string
					err   error
				}{index, "", err}
				return
			}
			audioChan <- struct {
				index int
				audio string
				err   error
			}{index, base64.StdEncoding.EncodeToString(audioBytes), nil}
		}(i, text)
	}

	go func() {
		wg.Wait()
		close(audioChan)
	}()

	audioBase64 := make([]string, len(nonEmptyTextParts))
	var hasError bool

	for result := range audioChan {
		if result.err != nil {
			hasError = true
			audioBase64[result.index] = fmt.Sprintf("Error: %v", result.err)
		} else {
			audioBase64[result.index] = result.audio
		}
	}

	if hasError {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "One or more audio generations failed!",
			DisplayMessage: "Some audio generations failed!",
			GeneratedText:  generatedText,
			Data:           audioBase64,
		})
	}

	response := GetTextToSpeechResDto{
		Status:         true,
		DevMessage:     "Text-to-Speech generation completed successfully!",
		DisplayMessage: "Text-to-Speech generation completed!",
		GeneratedText:  generatedText,
		Data:           audioBase64,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}

type ByteReader struct {
	*bytes.Reader
}

func (b *ByteReader) Close() error {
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

	client := &http.Client{
		Timeout: 15 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	// fmt.Println("API Response:", string(body))

	var openAIResponse OpenAIResponse
	err = json.Unmarshal(body, &openAIResponse)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %v", err)
	}

	// if len(openAIResponse.Choices) > 0 {
	// 	return openAIResponse.Choices[0].Message.Content, nil
	// }

	if len(openAIResponse.Choices) == 0 {
		return "", fmt.Errorf("OpenAI did not return a response")
	}

	return openAIResponse.Choices[0].Message.Content, nil
}

func NewTextToSpeech() (*TextToSpeech, error) {
	return &TextToSpeech{}, nil
}

func (tts *TextToSpeech) Speak(text string) ([]byte, error) {

	requestBody, err := json.Marshal(OpenAIRequestInTTS{
		Model: "tts-1",
		Voice: "nova",
		Input: text,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}
	// fmt.Printf("Requesting speech generation for text: %s\n", text)
	req, err := http.NewRequest("POST", "https://api.openai.com/v1/audio/speech", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENAI_API_KEY"))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("received non-200 response: %v, body: %s", resp.Status, string(bodyBytes))
		}

		return nil, fmt.Errorf("received non-200 response: %v body:%s", resp.Status, string(bodyBytes))
	}

	audioBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read audio response: %v", err)
	}

	return audioBytes, nil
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
