// Package quiz implements the core quiz engine logic.
package quiz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"github.com/yourusername/cisco-quiz/internal/db"
)

// Engine manages the lifecycle of a quiz session.
type Engine struct {
	db      *sql.DB
	session Session
}

// Session holds the runtime state of an active quiz.
type Session struct {
	ID           string
	Mode         string
	BlueprintVer string
	ProfileID    string
	Domains      []string
	Questions    []string // question IDs in display order
	CurrentIdx   int
	CorrectCount int
	TotalCount   int
	StartedAt    string
}

// NewEngine creates a quiz engine backed by the given database.
func NewEngine(db *sql.DB) *Engine {
	return &Engine{db: db}
}

// StartSession initialises and begins a new quiz session.
func (e *Engine) StartSession(mode, blueprintVer, profileID string, domains []string, count int) (*Session, error) {
	if count < 1 || count > 200 {
		return nil, fmt.Errorf("question count must be between 1 and 200, got %d", count)
	}

	domainList := domains
	if len(domainList) == 0 {
		// Query all available domains
		var err error
		domainList, err = e.availableDomains(blueprintVer)
		if err != nil {
			return nil, fmt.Errorf("failed to get domains: %w", err)
		}
	}

	// Fetch eligible question IDs
	questionIDs, err := e.fetchQuestionIDs(blueprintVer, domainList, count)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch questions: %w", err)
	}

	if len(questionIDs) == 0 {
		return nil, fmt.Errorf("no questions found for domains: %s", strings.Join(domainList, ", "))
	}

	// Shuffle using Fisher-Yates
	rand.Shuffle(len(questionIDs), func(i, j int) {
		questionIDs[i], questionIDs[j] = questionIDs[j], questionIDs[i]
	})

	e.session = Session{
		ID:           newID(),
		Mode:         mode,
		BlueprintVer: blueprintVer,
		ProfileID:    profileID,
		Domains:      domainList,
		Questions:    questionIDs,
		CurrentIdx:   0,
		CorrectCount: 0,
		TotalCount:   len(questionIDs),
		StartedAt:    timestamp(),
	}

	return &e.session, nil
}

// Progress returns the current progress as a fraction (0.0 to 1.0).
func (s *Session) Progress() float64 {
	if s.TotalCount == 0 {
		return 0
	}
	return float64(s.CurrentIdx) / float64(s.TotalCount)
}

// Remaining returns how many questions are left.
func (s *Session) Remaining() int {
	return s.TotalCount - s.CurrentIdx
}

// GetQuestion fetches a full question by its ID.
func (e *Engine) GetQuestion(id string) (*db.Question, error) {
	var (
		qID, fingerprint, examFamily, blueprintVer, domain string
		topicID, questionText, questionType, choicesStr     string
		correctIndicesStr, explanation, difficulty, tagsStr string
		source, status                                      string
		timesUsed, timesCorrect                             int
		createdAt, updatedAt                                string
	)

	err := e.db.QueryRow(`
		SELECT id, fingerprint, exam_family, blueprint_ver, domain,
		       COALESCE(topic_id,''), question_text, question_type, choices,
		       correct_indices, COALESCE(explanation,''), COALESCE(difficulty,'medium'),
		       COALESCE(tags,'[]'),
		       COALESCE(source,'original'), COALESCE(status,'draft'),
		       times_used, times_correct,
		       created_at, updated_at
		FROM questions WHERE id = ?`, id).Scan(
		&qID, &fingerprint, &examFamily, &blueprintVer, &domain,
		&topicID, &questionText, &questionType, &choicesStr,
		&correctIndicesStr, &explanation, &difficulty, &tagsStr,
		&source, &status, &timesUsed, &timesCorrect,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("question %s: %w", id, err)
	}

	q := &db.Question{
		ID:             qID,
		Fingerprint:    fingerprint,
		ExamFamily:     examFamily,
		BlueprintVer:   blueprintVer,
		Domain:         domain,
		TopicID:        topicID,
		QuestionText:   questionText,
		QuestionType:   questionType,
		Explanation:    explanation,
		Difficulty:     difficulty,
		Source:         source,
		Status:         status,
		TimesUsed:      timesUsed,
		TimesCorrect:   timesCorrect,
	}

	// Parse choices JSON (stored as array of strings)
	var plain []string
	if err := json.Unmarshal([]byte(choicesStr), &plain); err == nil {
		for i, t := range plain {
			q.Choices = append(q.Choices, db.Choice{ID: fmt.Sprintf("%c", 'A'+i), Text: t})
		}
	}

	// Parse correct indices
	json.Unmarshal([]byte(correctIndicesStr), &q.CorrectIndices)

	// Parse tags
	json.Unmarshal([]byte(tagsStr), &q.Tags)

	return q, nil
}

// GetCurrentQuestion returns the current question in the session.
func (s *Session) GetCurrentQuestion(engine *Engine) (*db.Question, error) {
	if s.CurrentIdx >= len(s.Questions) {
		return nil, fmt.Errorf("no more questions")
	}
	return engine.GetQuestion(s.Questions[s.CurrentIdx])
}

func (e *Engine) availableDomains(blueprintVer string) ([]string, error) {
	var query string
	switch blueprintVer {
	case "v1.1":
		query = "SELECT DISTINCT domain FROM questions WHERE blueprint_ver = 'v1.1' AND status = 'published'"
	case "v2.0":
		query = "SELECT DISTINCT domain FROM questions WHERE blueprint_ver = 'v2.0' AND status = 'published'"
	default:
		return nil, fmt.Errorf("unknown blueprint version: %s", blueprintVer)
	}

	rows, err := e.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (e *Engine) fetchQuestionIDs(blueprintVer string, domains []string, limit int) ([]string, error) {
	placeholders := make([]string, len(domains))
	args := make([]interface{}, len(domains))
	for i, d := range domains {
		placeholders[i] = "?"
		args[i] = d
	}

	query := fmt.Sprintf(`
		SELECT id FROM questions
		WHERE blueprint_ver = ? AND domain IN (%s) AND status = 'published'
		ORDER BY RANDOM() LIMIT ?
	`, strings.Join(placeholders, ","))

	allArgs := append([]interface{}{blueprintVer}, args...)
	allArgs = append(allArgs, limit)

	rows, err := e.db.Query(query, allArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
