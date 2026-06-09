// Package quiz implements the core quiz engine logic.
package quiz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AskTiba/crucible/internal/db"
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
	Difficulty   string // empty string means no filter
}

// NewEngine creates a quiz engine backed by the given database.
func NewEngine(db *sql.DB) *Engine {
	return &Engine{db: db}
}

// StartSession initialises and begins a new quiz session.
func (e *Engine) StartSession(mode, blueprintVer, profileID string, domains []string, count int, difficulty string) (*Session, error) {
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
	questionIDs, err := e.fetchQuestionIDs(blueprintVer, domainList, count, difficulty)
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
		Difficulty:   difficulty,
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
		createdAt, updatedAt, refID                             string
	)

	err := e.db.QueryRow(`
		SELECT id, fingerprint, exam_family, blueprint_ver, domain,
		       COALESCE(topic_id,''), question_text, question_type, choices,
		       correct_indices, COALESCE(explanation,''), COALESCE(difficulty,'medium'),
		       COALESCE(tags,'[]'),
		       COALESCE(source,'original'), COALESCE(status,'draft'),
		       times_used, times_correct,
		       created_at, updated_at, COALESCE(ref_id,'')
		FROM questions WHERE id = ?`, id).Scan(
		&qID, &fingerprint, &examFamily, &blueprintVer, &domain,
		&topicID, &questionText, &questionType, &choicesStr,
		&correctIndicesStr, &explanation, &difficulty, &tagsStr,
		&source, &status, &timesUsed, &timesCorrect,
		&createdAt, &updatedAt, &refID,
	)
	if err != nil {
		return nil, fmt.Errorf("question %s: %w", id, err)
	}

	q := &db.Question{
		ID:             qID,
		RefID:          refID,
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

// SaveAnswer records a single answer in the session_answers table.
func (e *Engine) SaveAnswer(sessionID, questionID string, selectedIndices []int, isCorrect bool, timeSpentSecs int) error {
	indicesJSON, err := json.Marshal(selectedIndices)
	if err != nil {
		return fmt.Errorf("marshal selected indices: %w", err)
	}
	correct := 0
	if isCorrect {
		correct = 1
	}
	_, err = e.db.Exec(`
		INSERT INTO session_answers (id, session_id, question_id, selected_indices, is_correct, time_spent_secs)
		VALUES (?, ?, ?, ?, ?, ?)`,
		uuid.New().String(), sessionID, questionID, string(indicesJSON), correct, timeSpentSecs)
	if err != nil {
		return fmt.Errorf("insert session_answer: %w", err)
	}
	return nil
}

// CompleteSession finalizes a quiz session with the final score.
func (e *Engine) CompleteSession(sessionID string, correctCount, totalCount, durationSecs int) error {
	score := 0.0
	if totalCount > 0 {
		score = (float64(correctCount) / float64(totalCount)) * 100.0
	}
	_, err := e.db.Exec(`
		UPDATE quiz_sessions
		SET correct_count = ?, score = ?, duration_secs = ?, completed_at = datetime('now'), status = 'completed'
		WHERE id = ?`,
		correctCount, score, durationSecs, sessionID)
	if err != nil {
		return fmt.Errorf("update session: %w", err)
	}
	return nil
}

// UpdateQuestionStats increments times_used and optionally times_correct.
func (e *Engine) UpdateQuestionStats(questionID string, correct bool) error {
	if correct {
		_, err := e.db.Exec(`UPDATE questions SET times_used = times_used + 1, times_correct = times_correct + 1, updated_at = datetime('now') WHERE id = ?`, questionID)
		return err
	}
	_, err := e.db.Exec(`UPDATE questions SET times_used = times_used + 1, updated_at = datetime('now') WHERE id = ?`, questionID)
	return err
}

// UpsertProfileStats updates per-domain stats for a profile.
func (e *Engine) UpsertProfileStats(profileID, domain string, correct bool) error {
	correctInc := 0
	if correct {
		correctInc = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)

	// Check if row exists
	var existing int
	err := e.db.QueryRow(
		`SELECT COUNT(*) FROM profile_stats WHERE profile_id = ? AND domain = ?`,
		profileID, domain,
	).Scan(&existing)

	if err == nil && existing > 0 {
		// Update existing
		_, err = e.db.Exec(`
			UPDATE profile_stats SET
				total_attempted = total_attempted + 1,
				total_correct   = total_correct + ?,
				current_streak  = CASE WHEN ? > 0 THEN current_streak + 1 ELSE 0 END,
				best_streak     = MAX(best_streak, CASE WHEN ? > 0 THEN current_streak + 1 ELSE best_streak END),
				last_practiced  = ?
			WHERE profile_id = ? AND domain = ?`,
			correctInc, correctInc, correctInc, now, profileID, domain)
	} else {
		// Insert new
		streak := 0
		if correct {
			streak = 1
		}
		_, err = e.db.Exec(`
			INSERT INTO profile_stats (profile_id, domain, total_attempted, total_correct, current_streak, best_streak, last_practiced)
			VALUES (?, ?, 1, ?, ?, ?, ?)`,
			profileID, domain, correctInc, streak, streak, now)
	}
	if err != nil {
		return fmt.Errorf("upsert profile_stats: %w", err)
	}
	return nil
}

// InitSessionRecord creates a row in quiz_sessions at start.
func (e *Engine) InitSessionRecord(s *Session) error {
	domainsJSON, err := json.Marshal(s.Domains)
	if err != nil {
		return fmt.Errorf("marshal domains: %w", err)
	}
	_, err = e.db.Exec(`
		INSERT INTO quiz_sessions (id, mode, blueprint_ver, profile_id, domains_selected, question_count, started_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'in_progress')`,
		s.ID, s.Mode, s.BlueprintVer, s.ProfileID, string(domainsJSON), s.TotalCount, s.StartedAt)
	if err != nil {
		return fmt.Errorf("insert quiz_session: %w", err)
	}
	return nil
}

// FetchFailedQuestions returns deduplicated question IDs that the user answered
// incorrectly in past sessions, ordered by most recent failure first.
func (e *Engine) FetchFailedQuestions(profileID string, domains []string, difficulty string) ([]string, error) {
	query := `
		SELECT sa.question_id
		FROM session_answers sa
		JOIN questions q ON q.id = sa.question_id
		WHERE sa.is_correct = 0
		  AND sa.session_id IN (SELECT id FROM quiz_sessions WHERE profile_id = ?)
		  AND q.status = 'published'`

	var args []interface{}
	args = append(args, profileID)

	if len(domains) > 0 {
		placeholders := make([]string, len(domains))
		for i, d := range domains {
			placeholders[i] = "?"
			args = append(args, d)
		}
		query += ` AND q.domain IN (` + strings.Join(placeholders, ",") + `)`
	}

	if difficulty != "" {
		query += ` AND q.difficulty = ?`
		args = append(args, difficulty)
	}

	query += ` GROUP BY sa.question_id ORDER BY MAX(sa.answered_at) DESC`

	rows, err := e.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch failed questions: %w", err)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return nil, nil
	}

	return ids, nil
}

// SessionSummary holds aggregate stats across all sessions for a profile.
type SessionSummary struct {
	TotalSessions  int
	TotalQuestions int
	TotalCorrect   int
	TotalDuration  int // seconds
	AvgScore       float64
}

// DomainStats returns per-domain statistics from profile_stats.
func (e *Engine) DomainStats(profileID string) ([]db.ProfileStats, error) {
	rows, err := e.db.Query(`
		SELECT profile_id, domain, total_attempted, total_correct,
		       current_streak, best_streak, COALESCE(last_practiced, '')
		FROM profile_stats WHERE profile_id = ? ORDER BY total_attempted DESC`, profileID)
	if err != nil {
		return nil, fmt.Errorf("query domain stats: %w", err)
	}
	defer rows.Close()

	var stats []db.ProfileStats
	for rows.Next() {
		var s db.ProfileStats
		if err := rows.Scan(&s.ProfileID, &s.Domain, &s.TotalAttempted, &s.TotalCorrect,
			&s.CurrentStreak, &s.BestStreak, &s.LastPracticed); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// SessionSummary returns aggregate stats from quiz_sessions.
func (e *Engine) SessionSummary(profileID string) (*SessionSummary, error) {
	row := e.db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(question_count), 0), COALESCE(SUM(correct_count), 0),
		       COALESCE(SUM(duration_secs), 0), COALESCE(AVG(score), 0)
		FROM quiz_sessions WHERE profile_id = ? AND status = 'completed'`, profileID)

	s := &SessionSummary{}
	if err := row.Scan(&s.TotalSessions, &s.TotalQuestions, &s.TotalCorrect, &s.TotalDuration, &s.AvgScore); err != nil {
		return nil, fmt.Errorf("query session summary: %w", err)
	}
	return s, nil
}

// ResumeData holds the serialisable state for session resume.
type ResumeData struct {
	SessionID    string `json:"sessionId"`
	CurrentIdx   int    `json:"currentIdx"`
	CorrectCount int    `json:"correctCount"`
	TotalCount   int    `json:"totalCount"`
	TimeSpent    int    `json:"timeSpent"`
	Mode         string `json:"mode"`
	Difficulty   string `json:"difficulty"`
}

// SaveResumeState stores the resume state for a session.
func (e *Engine) SaveResumeState(sessionID string, data *ResumeData) error {
	j, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal resume state: %w", err)
	}
	_, err = e.db.Exec(`UPDATE quiz_sessions SET resume_state = ? WHERE id = ?`, string(j), sessionID)
	return err
}

// ClearResumeState removes the resume state for a session.
func (e *Engine) ClearResumeState(sessionID string) error {
	_, err := e.db.Exec(`UPDATE quiz_sessions SET resume_state = NULL WHERE id = ?`, sessionID)
	return err
}

// FindResumableSession checks for an in-progress session with resume state.
// Returns the session ID and resume data if found, or nil if none.
func (e *Engine) FindResumableSession(profileID string) (*ResumeData, error) {
	var id, stateJSON string
	err := e.db.QueryRow(`
		SELECT id, resume_state FROM quiz_sessions
		WHERE profile_id = ? AND status = 'in_progress' AND resume_state IS NOT NULL
		ORDER BY started_at DESC LIMIT 1`, profileID).Scan(&id, &stateJSON)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find resumable session: %w", err)
	}

	var data ResumeData
	if err := json.Unmarshal([]byte(stateJSON), &data); err != nil {
		return nil, fmt.Errorf("unmarshal resume state: %w", err)
	}
	data.SessionID = id
	return &data, nil
}

// LoadResumedSession restores a session from saved resume data and returns
// the session and current question ready for display.
func (e *Engine) LoadResumedSession(data *ResumeData) (*Session, *db.Question, error) {
	var (
		mode, bpVer, profileID, domainsStr string
		qCount                             int
	)
	err := e.db.QueryRow(`
		SELECT mode, blueprint_ver, profile_id, domains_selected, question_count
		FROM quiz_sessions WHERE id = ?`, data.SessionID).Scan(&mode, &bpVer, &profileID, &domainsStr, &qCount)
	if err != nil {
		return nil, nil, fmt.Errorf("load session: %w", err)
	}

	var domains []string
	json.Unmarshal([]byte(domainsStr), &domains)

	// Fetch all question IDs for this session
	rows, err := e.db.Query(`
		SELECT question_id FROM session_answers
		WHERE session_id = ? ORDER BY answered_at`, data.SessionID)
	if err != nil {
		return nil, nil, err
	}

	answered := make(map[string]bool)
	for rows.Next() {
		var qID string
		rows.Scan(&qID)
		answered[qID] = true
	}
	rows.Close()

	// Get all question IDs that were in the session
	// Since we don't store the full list, re-query from domains
	// But the original session's question set is lost — we approximate
	questionIDs, err := e.fetchQuestionIDs(bpVer, domains, qCount, data.Difficulty)
	if err != nil {
		return nil, nil, err
	}

	// Find the index to resume at
	currentIdx := 0
	for i, id := range questionIDs {
		if !answered[id] {
			currentIdx = i
			break
		}
		currentIdx = i + 1
	}
	if currentIdx >= len(questionIDs) {
		currentIdx = len(questionIDs) - 1
	}

	e.session = Session{
		ID:           data.SessionID,
		Mode:         mode,
		BlueprintVer: bpVer,
		ProfileID:    profileID,
		Domains:      domains,
		Questions:    questionIDs,
		CurrentIdx:   currentIdx,
		CorrectCount: data.CorrectCount,
		TotalCount:   data.TotalCount,
		StartedAt:    "",
	}

	if currentIdx >= len(questionIDs) {
		return &e.session, nil, nil
	}

	q, err := e.GetQuestion(questionIDs[currentIdx])
	if err != nil {
		return nil, nil, err
	}

	return &e.session, q, nil
}

// AvailableDomains returns the distinct domains for a given blueprint version.
func (e *Engine) AvailableDomains(blueprintVer string) ([]string, error) {
	return e.availableDomains(blueprintVer)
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

func (e *Engine) fetchQuestionIDs(blueprintVer string, domains []string, limit int, difficulty string) ([]string, error) {
	if limit <= 0 || len(domains) == 0 {
		return nil, nil
	}

	// Select weight map based on blueprint version
	var weights map[string]float64
	switch blueprintVer {
	case "v1.1":
		weights = db.DomainWeightsV1
	case "v2.0":
		weights = db.DomainWeightsV2
	default:
		weights = db.DomainWeightsV1
	}

	// Calculate per-domain question counts using weighted distribution
	type domainCount struct {
		domain string
		count  int
	}

	// Normalise weights to the selected domains
	selectedWeight := 0.0
	hasWeights := false
	for _, d := range domains {
		w := weights[d]
		selectedWeight += w
		if w > 0 {
			hasWeights = true
		}
	}
	if !hasWeights {
		selectedWeight = float64(len(domains))
	}

	// Allocate counts using largest-remainder method
	allocated := 0
	var counts []domainCount
	remainders := make([]float64, len(domains))

	for i, d := range domains {
		var raw float64
		if hasWeights {
			raw = float64(limit) * weights[d] / selectedWeight
		} else {
			raw = float64(limit) / selectedWeight // equal distribution
		}
		base := int(raw)
		counts = append(counts, domainCount{domain: d, count: base})
		remainders[i] = raw - float64(base)
		allocated += base
	}

	// Distribute remaining slots (largest remainder first)
	remaining := limit - allocated
	for remaining > 0 {
		bestIdx := 0
		bestRem := -1.0
		for i, r := range remainders {
			if r > bestRem {
				bestRem = r
				bestIdx = i
			}
		}
		counts[bestIdx].count++
		remainders[bestIdx] = -1 // used
		remaining--
	}

	// Fetch all eligible IDs in a single query, shuffle in Go
	placeholders := make([]string, len(domains))
	args := []interface{}{blueprintVer}
	for i, d := range domains {
		placeholders[i] = "?"
		args = append(args, d)
	}
	query := fmt.Sprintf(
		`SELECT id, domain FROM questions
		 WHERE blueprint_ver = ? AND domain IN (%s) AND status = 'published'`,
		strings.Join(placeholders, ","))
	if difficulty != "" {
		query += " AND difficulty = ?"
		args = append(args, difficulty)
	}

	rows, err := e.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pool := make(map[string][]string)
	for rows.Next() {
		var id, domain string
		if err := rows.Scan(&id, &domain); err != nil {
			return nil, err
		}
		pool[domain] = append(pool[domain], id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var allIDs []string
	for _, dc := range counts {
		ids := pool[dc.domain]
		// Fisher-Yates shuffle in Go (cheaper than ORDER BY RANDOM() per domain)
		rand.Shuffle(len(ids), func(i, j int) {
			ids[i], ids[j] = ids[j], ids[i]
		})
		n := dc.count
		if n > len(ids) {
			n = len(ids)
		}
		allIDs = append(allIDs, ids[:n]...)
	}

	return allIDs, nil
}
