package ai

// // GetTextToSpeechResDto represents the response that includes audio URLs and base64 data for the 0th index.
// type GetTextToSpeechResDto struct {
//     Status         bool                     `json:"status"`          // Status of the operation.
//     DevMessage     string                   `json:"devMessage"`      // Developer-specific message.
//     DisplayMessage string                   `json:"displayMessage"`  // Display message for the user.
//     Data           GetTextToSpeechResData   `json:"data"`            // Data object that includes TTS details.
// }

// // GetTextToSpeechResData represents the data part of the response containing the S3 URLs and base64 data.
// type GetTextToSpeechResData struct {
//     Base64Text  string   `json:"base64Text"`   // Base64 encoding of the text for the 0th index.
//     AudioURLs   []string `json:"audioURLs"`    // List of S3 URLs for the generated audio files for other indexes.
// }


type GetGeneratedTextResDto struct {
	Status         bool                `json:"status"`
	DevMessage     string              `json:"devMessage"`
	DisplayMessage string              `json:"displayMessage"`
	Data           GetGeneratedTextRes `json:"data"`
}

type GetGeneratedTextRes struct {
	GeneratedText string `json:"generatedText"`
}

type GenerateTextReqDto struct {
	Input string `json:"input"`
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
