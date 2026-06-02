package questions

import "encoding/json"

// QuestionSource represents the JSON structure of an external question source.
type QuestionSource struct {
	Question     string          `json:"question"`
	Options      []string        `json:"options"`
	Correct      json.RawMessage `json:"correct"`
	Category     string          `json:"category"`
	Explanation  string          `json:"explanation,omitempty"`
	QuestionType string          `json:"questionType,omitempty"`
}

// ImportedQuestion is the canonical internal representation after normalisation.
type ImportedQuestion struct {
	Fingerprint    string   `json:"fingerprint"`
	ExamFamily     string   `json:"examFamily"`
	BlueprintVer   string   `json:"blueprintVersion"`
	Domain         string   `json:"domain"`
	QuestionText   string   `json:"questionText"`
	QuestionType   string   `json:"questionType"`
	Choices        []string `json:"choices"`
	CorrectIndices []int    `json:"correctIndices"`
	Explanation    string   `json:"explanation"`
	Difficulty     string   `json:"difficulty"`
	Source         string   `json:"source"`
	RefID          string   `json:"refId"`
}

// ImportResult summarises a question import operation.
type ImportResult struct {
	Total     int      `json:"total"`
	Imported  int      `json:"imported"`
	Skipped   int      `json:"skipped"`   // duplicates
	ErrorCount int      `json:"errorCount"`
	Errors     []string `json:"errors,omitempty"`
}
