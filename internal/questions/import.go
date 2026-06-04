package questions

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/AskTiba/crucible/internal/db"
	"github.com/AskTiba/crucible/internal/fingerprint"
)

// domainRefCounters tracks the next ref_id number per domain.
var domainRefCounters map[string]int

// InitRefCounters queries the DB for the current max ref_id per domain
// so new imports pick up where the last backfill left off.
func InitRefCounters(d *sql.DB) error {
	domainRefCounters = make(map[string]int)
	rows, err := d.Query(`SELECT domain, MAX(CAST(SUBSTR(ref_id, 5) AS INTEGER)) FROM questions WHERE ref_id IS NOT NULL GROUP BY domain`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var domain string
		var maxID *int
		if err := rows.Scan(&domain, &maxID); err != nil {
			continue
		}
		if maxID != nil {
			domainRefCounters[domain] = *maxID
		}
	}
	return rows.Err()
}

// nextRefID generates the next reference ID for a domain.
func nextRefID(domain string) string {
	prefix := "GEN"
	for d, p := range db.DomainPrefix {
		if d == domain {
			prefix = p
			break
		}
	}
	if domainRefCounters == nil {
		domainRefCounters = make(map[string]int)
	}
	domainRefCounters[domain]++
	return fmt.Sprintf("%s-%03d", prefix, domainRefCounters[domain])
}

func ImportQuestions(d *sql.DB, sourcePath string, force bool) (*ImportResult, error) {
	result := &ImportResult{}

	var files []string
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("cannot access source path %s: %w", sourcePath, err)
	}

	if info.IsDir() {
		entries, err := os.ReadDir(sourcePath)
		if err != nil {
			return nil, fmt.Errorf("cannot read directory %s: %w", sourcePath, err)
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				files = append(files, filepath.Join(sourcePath, e.Name()))
			}
		}
	} else {
		files = append(files, sourcePath)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no JSON files found in %s", sourcePath)
	}

	tx, err := d.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, filePath := range files {
		fileResult, err := importFile(tx, filePath, force)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", filePath, err))
			result.ErrorCount++
			log.Printf("ERROR importing %s: %v", filePath, err)
			continue
		}
		result.Total += fileResult.Total
		result.Imported += fileResult.Imported
		result.Skipped += fileResult.Skipped
		result.ErrorCount += fileResult.ErrorCount
		result.Errors = append(result.Errors, fileResult.Errors...)
		log.Printf("Imported %s: %d new, %d skipped, %d errors",
			filepath.Base(filePath), fileResult.Imported, fileResult.Skipped, fileResult.ErrorCount)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}

func importFile(tx *sql.Tx, filePath string, force bool) (*ImportResult, error) {
	result := &ImportResult{}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var sources []QuestionSource
	if err := json.Unmarshal(data, &sources); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	result.Total = len(sources)

	insertStmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO questions
			(id, fingerprint, exam_family, blueprint_ver, domain, topic_id,
			 question_text, question_type, choices, correct_indices,
			 explanation, difficulty, tags, source, status, ref_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare insert: %w", err)
	}
	defer insertStmt.Close()

	var updateStmt *sql.Stmt
	if force {
		updateStmt, err = tx.Prepare(`
			UPDATE questions SET
				domain = ?, topic_id = ?,
				question_text = ?, question_type = ?,
				choices = ?, correct_indices = ?,
				explanation = ?, difficulty = ?,
				tags = ?, source = ?,
				updated_at = datetime('now')
			WHERE fingerprint = ?
		`)
		if err != nil {
			return nil, fmt.Errorf("prepare update: %w", err)
		}
		defer updateStmt.Close()
	}

	for _, src := range sources {
		normalized, err := normalize(src)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("line %d: %v", result.Total, err))
			result.ErrorCount++
			continue
		}

		fp := fingerprint.Fingerprint(normalized.QuestionText, normalized.Choices)

		choicesJSON, err := json.Marshal(normalized.Choices)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("marshal choices: %v", err))
			result.ErrorCount++
			continue
		}

		correctIndicesJSON, err := json.Marshal(normalized.CorrectIndices)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("marshal correctIndices: %v", err))
			result.ErrorCount++
			continue
		}

		tagsJSON, err := json.Marshal([]string{})
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("marshal tags: %v", err))
			result.ErrorCount++
			continue
		}

		refID := nextRefID(normalized.Domain)
		source := fmt.Sprintf("z-eq/%s", filepath.Base(filePath))

		if force {
			res, err := updateStmt.Exec(
				normalized.Domain, source,
				normalized.QuestionText, normalized.QuestionType,
				string(choicesJSON), string(correctIndicesJSON),
				normalized.Explanation, normalized.Difficulty,
				string(tagsJSON), normalized.Source,
				fp,
			)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("update: %v", err))
				result.ErrorCount++
				continue
			}
			n, _ := res.RowsAffected()
			if n > 0 {
				result.Imported++
				continue
			}
		}

		res, err := insertStmt.Exec(
			uuid.New().String(),
			fp,
			"ccna",
			"v1.1",
			normalized.Domain,
			source,
			normalized.QuestionText,
			normalized.QuestionType,
			string(choicesJSON),
			string(correctIndicesJSON),
			normalized.Explanation,
			normalized.Difficulty,
			string(tagsJSON),
			normalized.Source,
			"published",
			refID,
		)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("insert: %v", err))
			result.ErrorCount++
			continue
		}
		affected, _ := res.RowsAffected()
		if affected > 0 {
			result.Imported++
		} else {
			result.Skipped++
		}
	}

	return result, nil
}

func normalize(src QuestionSource) (ImportedQuestion, error) {
	q := ImportedQuestion{
		QuestionText: src.Question,
		Source:       "z-eq",
	}

	q.Domain = mapDomain(src.Category)

	q.Explanation = src.Explanation
	if q.Explanation == "" && src.Category != "" {
		q.Explanation = fmt.Sprintf("Category: %s", src.Category)
	}

	q.QuestionType = src.QuestionType
	if q.QuestionType == "" {
		q.QuestionType = "single"
	}

	q.Difficulty = "medium"
	q.Choices = src.Options

	if len(q.Choices) == 0 {
		return q, fmt.Errorf("no options provided")
	}

	// Parse correct: may be indices (int/[]int) or text values (string/[]string)
	indices, err := parseCorrect(src.Correct, q.Choices)
	if err != nil {
		return q, err
	}
	q.CorrectIndices = indices
	if len(indices) > 1 {
		q.QuestionType = "multiple"
	}

	return q, nil
}

// parseCorrect handles correct field that may be:
//   - int (single index)
//   - []int (multiple indices)
//   - string (text to match)
//   - []string (multiple texts to match)
func parseCorrect(raw json.RawMessage, options []string) ([]int, error) {
	// Try int (single index)
	var singleIdx int
	if err := json.Unmarshal(raw, &singleIdx); err == nil {
		if singleIdx < 0 || singleIdx >= len(options) {
			return nil, fmt.Errorf("index %d out of range (0-%d)", singleIdx, len(options)-1)
		}
		return []int{singleIdx}, nil
	}

	// Try []int (multiple indices)
	var indices []int
	if err := json.Unmarshal(raw, &indices); err == nil {
		for _, idx := range indices {
			if idx < 0 || idx >= len(options) {
				return nil, fmt.Errorf("index %d out of range (0-%d)", idx, len(options)-1)
			}
		}
		return indices, nil
	}

	// Try string (text to match)
	var singleStr string
	if err := json.Unmarshal(raw, &singleStr); err == nil {
		idx := matchOption(options, singleStr)
		if idx == -1 {
			return nil, fmt.Errorf("correct answer %q does not match any option", singleStr)
		}
		return []int{idx}, nil
	}

	// Try []string (multiple texts to match)
	var strs []string
	if err := json.Unmarshal(raw, &strs); err == nil {
		var result []int
		for _, s := range strs {
			idx := matchOption(options, s)
			if idx == -1 {
				return nil, fmt.Errorf("correct answer %q does not match any option", s)
			}
			result = append(result, idx)
		}
		return result, nil
	}

	return nil, fmt.Errorf("correct field has unexpected type: %s", string(raw))
}

func findCorrectIndices(options []string, correctValues []string) ([]int, error) {
	var indices []int

	for _, correct := range correctValues {
		correct = strings.TrimSpace(correct)
		idx := matchOption(options, correct)
		if idx == -1 {
			return nil, fmt.Errorf("correct answer %q does not match any option", correct)
		}
		indices = append(indices, idx)
	}

	return indices, nil
}

func matchOption(options []string, correct string) int {
	// Try numeric index (e.g. "0", "1", "2")
	if idx := parseIndex(correct); idx >= 0 && idx < len(options) {
		return idx
	}

	// Try letter prefix (e.g. "A. text")
	if len(correct) >= 3 && correct[0] >= 'A' && correct[0] <= 'Z' && correct[1] == '.' && correct[2] == ' ' {
		idx := int(correct[0] - 'A')
		if idx >= 0 && idx < len(options) {
			return idx
		}
	}

	// Try exact match against raw option text
	for i, opt := range options {
		if strings.EqualFold(strings.TrimSpace(opt), correct) {
			return i
		}
	}

	// Try exact match against stripped option text
	for i, opt := range options {
		if strings.EqualFold(strings.TrimSpace(stripLabel(opt)), correct) {
			return i
		}
	}

	// Try substring match (last resort)
	for i, opt := range options {
		optClean := strings.ToLower(strings.TrimSpace(stripLabel(opt)))
		correctClean := strings.ToLower(correct)
		if strings.Contains(optClean, correctClean) || strings.Contains(correctClean, optClean) {
			return i
		}
	}

	return -1
}

func parseIndex(s string) int {
	if len(s) == 0 || len(s) > 2 {
		return -1
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return -1
		}
	}
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// stripLabel removes leading "A. ", "B. ", etc. from option text.
func stripLabel(s string) string {
	if len(s) < 3 {
		return s
	}
	if s[0] >= 'A' && s[0] <= 'Z' && s[1] == '.' && s[2] == ' ' {
		return strings.TrimSpace(s[3:])
	}
	return s
}
