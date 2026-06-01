package quiz

// ScoreResult holds the scoring breakdown for a finished quiz session.
type ScoreResult struct {
	TotalQuestions  int                `json:"totalQuestions"`
	CorrectCount    int                `json:"correctCount"`
	IncorrectCount  int                `json:"incorrectCount"`
	Score           float64            `json:"score"`      // 0.0 – 100.0
	Passed          bool               `json:"passed"`
	DomainBreakdown map[string]float64 `json:"domainBreakdown"`
	DurationSecs    int                `json:"durationSeconds"`
}

const passThreshold = 82.5 // 825/1000

// CalculateScore computes the final score from a completed session.
func CalculateScore(correct, total int, durationSecs int) ScoreResult {
	if total == 0 {
		return ScoreResult{Score: 0, Passed: false}
	}

	score := (float64(correct) / float64(total)) * 100.0

	return ScoreResult{
		TotalQuestions: total,
		CorrectCount:   correct,
		IncorrectCount: total - correct,
		Score:          score,
		Passed:         score >= passThreshold,
		DurationSecs:   durationSecs,
	}
}
