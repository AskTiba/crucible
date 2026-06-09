package quiz

import (
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	InitialEF       = 2.5
	MinEF           = 1.3
	FirstInterval   = 1
	SecondInterval  = 6
	MaxInterval     = 180
	DefaultSRSCount = 20
	MaxSRSCount     = 200
)

type SRSState struct {
	EasinessFactor     float64
	Interval           int
	NextReview         time.Time
	ConsecutiveCorrect int
	TotalReviews       int
}

type SRSStats struct {
	TotalCards int
	DueToday   int
	Matured    int
	NewCards   int
	AverageEF  float64
}

func CalculateSRS(current SRSState, correct bool) SRSState {
	grade := 4
	if !correct {
		grade = 0
	}

	ef := current.EasinessFactor
	if ef < MinEF {
		if ef == 0 {
			ef = InitialEF
		} else {
			ef = MinEF
		}
	}

	ef = ef + (0.1 - float64(5-grade)*(0.08+float64(5-grade)*0.02))
	if ef < MinEF {
		ef = MinEF
	}

	interval := current.Interval
	consecutive := current.ConsecutiveCorrect

	if grade >= 3 {
		consecutive++
		switch consecutive {
		case 1:
			interval = FirstInterval
		case 2:
			interval = SecondInterval
		default:
			interval = int(math.Round(float64(interval) * ef))
		}
	} else {
		consecutive = 0
		interval = 1
	}

	if interval > MaxInterval {
		interval = MaxInterval
	}

	return SRSState{
		EasinessFactor:     ef,
		Interval:           interval,
		NextReview:         time.Now().AddDate(0, 0, interval),
		ConsecutiveCorrect: consecutive,
		TotalReviews:       current.TotalReviews + 1,
	}
}

func (e *Engine) UpdateSRS(questionID string, correct bool) error {
	current, err := e.readSRSState(questionID)
	if err != nil {
		return fmt.Errorf("read SRS state: %w", err)
	}

	updated := CalculateSRS(current, correct)

	_, err = e.db.Exec(`
		UPDATE questions SET
			easiness_factor = ?,
			review_interval = ?,
			next_review = ?,
			consecutive_correct = ?,
			total_reviews = ?
		WHERE id = ?`,
		updated.EasinessFactor,
		updated.Interval,
		updated.NextReview.Format(time.RFC3339),
		updated.ConsecutiveCorrect,
		updated.TotalReviews,
		questionID,
	)
	return err
}

func (e *Engine) readSRSState(questionID string) (SRSState, error) {
	var ef float64
	var interval, consecutive, total int
	var nextReviewStr string

	err := e.db.QueryRow(`
		SELECT easiness_factor, review_interval,
		       COALESCE(next_review, ''), consecutive_correct, total_reviews
		FROM questions WHERE id = ?`, questionID).Scan(
		&ef, &interval, &nextReviewStr, &consecutive, &total)

	if err != nil {
		return SRSState{}, err
	}

	state := SRSState{
		EasinessFactor:     ef,
		Interval:           interval,
		ConsecutiveCorrect: consecutive,
		TotalReviews:       total,
	}

	if nextReviewStr != "" {
		t, err := time.Parse(time.RFC3339, nextReviewStr)
		if err == nil {
			state.NextReview = t
		}
	}

	return state, nil
}

func (e *Engine) FetchDueQuestions(profileID string, count int, domains []string, difficulty string) ([]string, error) {
	if count <= 0 || count > MaxSRSCount {
		count = DefaultSRSCount
	}

	query := `
		SELECT id FROM questions
		WHERE status = 'published'
		  AND (next_review IS NULL OR next_review <= datetime('now'))`

	var args []interface{}

	if len(domains) > 0 {
		placeholders := make([]string, len(domains))
		for i, d := range domains {
			placeholders[i] = "?"
			args = append(args, d)
		}
		query += ` AND domain IN (` + strings.Join(placeholders, ",") + `)`
	}

	if difficulty != "" {
		query += ` AND difficulty = ?`
		args = append(args, difficulty)
	}

	query += ` ORDER BY next_review ASC LIMIT ?`
	args = append(args, count)

	rows, err := e.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch due questions: %w", err)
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

	return ids, nil
}

func (e *Engine) GetSRSStats(profileID string) (*SRSStats, error) {
	stats := &SRSStats{}

	e.db.QueryRow(`
		SELECT COUNT(*) FROM questions WHERE status = 'published'
	`).Scan(&stats.TotalCards)

	e.db.QueryRow(`
		SELECT COUNT(*) FROM questions
		WHERE status = 'published'
		  AND next_review IS NOT NULL
		  AND next_review <= datetime('now')
	`).Scan(&stats.DueToday)

	e.db.QueryRow(`
		SELECT COUNT(*) FROM questions
		WHERE status = 'published' AND next_review IS NULL
	`).Scan(&stats.NewCards)

	e.db.QueryRow(`
		SELECT COUNT(*) FROM questions
		WHERE status = 'published' AND review_interval >= ?
	`, MaxInterval).Scan(&stats.Matured)

	var avgEF float64
	e.db.QueryRow(`
		SELECT COALESCE(AVG(easiness_factor), 0) FROM questions WHERE status = 'published'
	`).Scan(&avgEF)
	stats.AverageEF = avgEF

	return stats, nil
}
