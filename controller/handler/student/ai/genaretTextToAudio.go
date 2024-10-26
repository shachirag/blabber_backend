package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// import (
// 	"blabber/utility"
// 	"bytes"
// 	"encoding/base64"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"net/http"
// 	"os"
// 	"path/filepath"
// 	"strings"
// 	"sync"

// 	"github.com/gofiber/fiber/v2"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// // @Summary generate text and convert to speech
// // @Description generate text and convert to speech
// // @Tags students
// // @Accept json
// // @Param student body GenerateTextAndSpeechReqDto true "generate text and convert to speech"
// // @Produce json
// // @Success 200 {object} GetTextToSpeechResDto
// // @Router /api/generate-text-and-speech [post]
// func GenerateTextAndSpeech(c *fiber.Ctx) error {
// 	var data TextToSpeechReqDto

// 	if err := c.BodyParser(&data); err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(GetTextToSpeechResDto{
// 			Status:         false,
// 			DevMessage:     "failed to parse data: " + err.Error(),
// 			DisplayMessage: "failed to parse data!",
// 		})
// 	}

// 	// Generate the text
// 	generatedText, err := Generate(data.Text)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
// 			Status:         false,
// 			DevMessage:     "Failed to generate text: " + err.Error(),
// 			DisplayMessage: "Text generation failed!",
// 		})
// 	}

// 	// Split text into smaller parts based on punctuation
// 	splitText := splitTextByPunctuation(generatedText)

// 	tts, err := NewTextToSpeech()
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
// 			Status:         false,
// 			DevMessage:     "Failed to initialize Text-to-Speech: " + err.Error(),
// 			DisplayMessage: "Text-to-Speech initialization failed!",
// 		})
// 	}

// 	var wg sync.WaitGroup
// 	audioURLs := make([]string, len(splitText))
// 	errors := make([]error, len(splitText))

// 	// Process the 0th index to base64 directly
// 	wg.Add(1)
// 	go func(index int, text string) {
// 		defer wg.Done()
// 		audioFilePath, err := tts.Speak(text)
// 		if err != nil {
// 			errors[index] = err
// 			return
// 		}
// 		audioBytes, err := os.ReadFile(audioFilePath)
// 		if err != nil {
// 			errors[index] = err
// 			return
// 		}
// 		// Convert the audio file to base64
// 		audioURLs[index] = base64.StdEncoding.EncodeToString(audioBytes)
// 	}(0, splitText[0])

// 	// Process the remaining text parts and upload them to S3 concurrently
// 	for i := 1; i < len(splitText); i++ {
// 		wg.Add(1)
// 		go func(index int, text string) {
// 			defer wg.Done()

// 			audioFilePath, err := tts.Speak(text)
// 			if err != nil {
// 				errors[index] = err
// 				return
// 			}

// 			fileName := fmt.Sprintf("%s_%s", primitive.NewObjectID(), filepath.Base(audioFilePath))
// 			s3Path := fmt.Sprintf("audio/%s", fileName)

// 			file, err := os.Open(audioFilePath)
// 			if err != nil {
// 				errors[index] = err
// 				return
// 			}
// 			defer file.Close()

// 			audioFileURL, err := utility.UploadToS3(s3Path, file)
// 			if err != nil {
// 				errors[index] = err
// 				return
// 			}

// 			audioURLs[index] = audioFileURL
// 		}(i, splitText[i])
// 	}

// 	wg.Wait()

// 	// Check for any errors during audio generation or S3 upload
// 	for _, err := range errors {
// 		if err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(GetTextToSpeechResDto{
// 				Status:         false,
// 				DevMessage:     "Failed during audio processing: " + err.Error(),
// 				DisplayMessage: "Audio processing failed!",
// 			})
// 		}
// 	}

// 	return c.Status(fiber.StatusOK).JSON(GetTextToSpeechResDto{
// 		Status:         true,
// 		DevMessage:     "Text-to-Speech generation successful",
// 		DisplayMessage: "Text has been successfully converted to speech!",
// 		Data: GetTextToSpeechResData{
// 			AudioURLs: audioURLs, // First index contains base64, rest contain S3 URLs
// 		},
// 	})
// }

func splitTextByPunctuation(text string) []string {
	delimiters := []string{".", "?", "!"}
	for _, delimiter := range delimiters {
		text = strings.ReplaceAll(text, delimiter, delimiter+"|")
	}
	return strings.Split(text, "|")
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
		return "", fmt.Errorf("received non-200 response: %v", resp.Status)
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
