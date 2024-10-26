package ai

type OpenAIRequestInTTS struct {
	Model string `json:"model"`
	Voice string `json:"voice"`
	Input string `json:"input"`
}

type TextToSpeech struct {
	SpeakingDir string
	Counter     int
}

type GetTextToSpeechResDto struct {
	Status         bool               `json:"status"`
	DevMessage     string             `json:"devMessage"`
	DisplayMessage string             `json:"displayMessage"`
	Data           GetTextToSpeechRes `json:"data"`
}

type GetTextToSpeechRes struct {
	TextToSpeech string `json:"textToSpeech"`
}

type TextToSpeechReqDto struct {
	Text string `json:"text"`
}
