package tasks

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// TextToSpeechReqDto represents the request structure for text-to-speech.
type TextToSpeechReqDto struct {
	Input string `json:"input"`
}

// GetTextToSpeechResDto represents the response structure for text-to-speech.
type GetTextToSpeechResDto struct {
	Status         bool     `json:"status"`
	DevMessage     string   `json:"dev_message"`
	DisplayMessage string   `json:"display_message"`
	GeneratedText  string   `json:"generated_text"`
	Data           []string `json:"data"`
}

// Generate generates text based on the input (placeholder function).
// func Generate(input string) (string, error) {
// 	// Simulate text generation (replace with actual implementation)
// 	time.Sleep(100 * time.Millisecond) // Simulate delay
// 	return fmt.Sprintf("Generated text for: %s", input), nil
// }

// NewTextToSpeech initializes a new Text-to-Speech service (placeholder function).
// func NewTextToSpeech() (*TextToSpeech, error) {
// 	// Simulate TTS service initialization (replace with actual implementation)
// 	time.Sleep(50 * time.Millisecond) // Simulate delay
// 	return &TextToSpeech{}, nil
// }

// TextToSpeech represents a Text-to-Speech service.
type TextToSpeech struct{}

// Speak converts the provided text to speech (placeholder function).
// func (tts *TextToSpeech) Speak(text string) ([]byte, error) {
// 	// Simulate audio generation (replace with actual implementation)
// 	time.Sleep(150 * time.Millisecond) // Simulate delay
// 	return []byte("audio data"), nil
// }

// splitTextByPunctuation splits the text by punctuation (simple implementation).
// func splitTextByPunctuation(text string) []string {
// 	// Simple split by periods, commas, and exclamation marks
// 	return strings.FieldsFunc(text, func(r rune) bool {
// 		return r == '.' || r == ',' || r == '!'
// 	})
// }

// GenerateTextAndSpeech generates text and converts the first part to speech.
func GenerateTextAndSpeech(c *fiber.Ctx) error {
	start := time.Now()

	var data TextToSpeechReqDto
	if err := c.BodyParser(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "failed to parse data: " + err.Error(),
			DisplayMessage: "failed to parse data!",
		})
	}
	fmt.Printf("Body Parsing Time: %s\n", time.Since(start))

	// Generate text using the input
	textGenStart := time.Now()
	generatedText, err := Generate(data.Input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to generate text: " + err.Error(),
			DisplayMessage: "Text generation failed!",
		})
	}
	fmt.Printf("Text Generation Time: %s\n", time.Since(textGenStart))

	// Split the generated text by punctuation
	splitTextStart := time.Now()
	splitText := splitTextByPunctuation(generatedText)
	fmt.Printf("Text Splitting Time: %s\n", time.Since(splitTextStart))

	if len(splitText) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "No text generated to convert to speech",
			DisplayMessage: "No text to process!",
		})
	}

	// Only process the first part (0th index)
	firstTextPart := splitText[0]

	// Initialize Text-to-Speech service
	ttsInitStart := time.Now()
	tts, err := NewTextToSpeech()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
			DisplayMessage: "Text-to-Speech initialization failed!",
		})
	}
	fmt.Printf("TTS Initialization Time: %s\n", time.Since(ttsInitStart))

	// Generate audio for the first text part
	audioGenStart := time.Now()
	audioBytes, err := tts.Speak(firstTextPart)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
			Status:         false,
			DevMessage:     "Failed to convert text to speech: " + err.Error(),
			DisplayMessage: "Audio generation failed!",
		})
	}
	fmt.Printf("Audio Generation Time: %s\n", time.Since(audioGenStart))

	// Return audio as a base64 encoded string
	base64Audio := base64.StdEncoding.EncodeToString(audioBytes)

	response := GetTextToSpeechResDto{
		Status:         true,
		DevMessage:     "Audio generated successfully!",
		DisplayMessage: "Audio generation succeeded!",
		GeneratedText:  generatedText,
		Data:           []string{base64Audio},
	}
	c.Status(fiber.StatusOK).JSON(response)

	fmt.Printf("Total Processing Time: %s\n", time.Since(start))
	return nil
}

// Other supporting functions remain unchanged...

func (tts *TextToSpeech) Speak(text string) ([]byte, error) {
	requestBody, err := json.Marshal(OpenAIRequestInTTS{
		Model: "tts-1",
		Voice: "nova",
		Input: text,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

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
			return nil, fmt.Errorf("received non-200 response: %v", resp.Status)
		}

		return nil, fmt.Errorf("received non-200 response: %v body:%s", resp.Status, string(bodyBytes))
	}

	audioBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read audio response: %v", err)
	}
	time.Sleep(150 * time.Millisecond) // Simulate delay
	return audioBytes, nil
}

type ByteReader struct {
	*bytes.Reader
}

// Close is a no-op method to satisfy the multipart.File interface.
func (b *ByteReader) Close() error {
	// No resources to close for a bytes.Reader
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

	fmt.Println("API Response:", string(body))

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
	time.Sleep(100 * time.Millisecond) // Simulate delay
	return openAIResponse.Choices[0].Message.Content, nil
}

func NewTextToSpeech() (*TextToSpeech, error) {
	return &TextToSpeech{}, nil
}

// type GetTextToSpeechResDto struct {
// 	Status         bool     `json:"status"`         // Status of the operation.
// 	DevMessage     string   `json:"devMessage"`     // Developer-specific message.
// 	DisplayMessage string   `json:"displayMessage"` // Display message for the user.
// 	GeneratedText  string   `json:"generatedText"`  // Display message for the user.
// 	Data           []string `json:"data"`           // Data object that includes TTS details.
// }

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

// type TextToSpeech struct {
// 	SpeakingDir string
// 	Counter     int
// }

// type TextToSpeechReqDto struct {
// 	Input string `json:"input"`
// }
