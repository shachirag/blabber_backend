package getallvocabs

type GetVocabsResModel struct {
	Status         bool         `json:"status"`
	DevMessage     string       `json:"devMessage"`
	DisplayMessage string       `json:"displayMessage"`
	Data           []VocabsData `json:"data"`
}

type VocabsData struct {
	Topic  string   `json:"topic"`
	Image  string   `json:"image"`
	Vocabs []Vocabs `json:"vocabs"`
}

type Vocabs struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
