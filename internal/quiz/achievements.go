package quiz

import (
	"database/sql"
	"fmt"
	"time"
)

// BadgeID uniquely identifies an achievement.
type BadgeID string

const (
	BadgeFirstSession  BadgeID = "first_session"
	BadgeCenturion     BadgeID = "centurion"
	BadgeHotStreak     BadgeID = "hot_streak"
	BadgeJackOfAll     BadgeID = "jack_of_all"
	BadgeMarathon      BadgeID = "marathon"
	BadgePerfectionist BadgeID = "perfectionist"
	BadgeScholar       BadgeID = "scholar"
	BadgeIronWill      BadgeID = "iron_will"
)

// Badge defines an achievement's metadata and unlock criteria.
type Badge struct {
	ID          BadgeID `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
}

// BadgeList is the canonical set of all badges.
var BadgeList = []Badge{
	{BadgeFirstSession, "First Session", "Complete your first quiz session", "🎯"},
	{BadgeCenturion, "Centurion", "Answer 100 questions total", "💯"},
	{BadgeHotStreak, "Hot Streak", "Get 10 correct in a row", "🔥"},
	{BadgeJackOfAll, "Jack of All Trades", "Practice every domain", "🎪"},
	{BadgeMarathon, "Marathon", "Complete 10 sessions", "🏃"},
	{BadgePerfectionist, "Perfectionist", "Score 100% on a session (min 10 questions)", "✨"},
	{BadgeScholar, "Scholar", "Study for 5 hours total", "📚"},
	{BadgeIronWill, "Iron Will", "Complete a full 100-question exam", "⚔️"},
}

// AchievementRow represents a row from the achievements table.
type AchievementRow struct {
	ProfileID       string    `json:"profileId"`
	BadgeID         BadgeID   `json:"badgeId"`
	UnlockedAt      time.Time `json:"unlockedAt"`
	ProgressCurrent int       `json:"progressCurrent"`
	ProgressMax     int       `json:"progressMax"`
}

// CheckAndLogAchievements evaluates all badge criteria for the profile
// and persists any newly unlocked achievements. Returns newly unlocked badge IDs.
func (e *Engine) CheckAndLogAchievements(profileID string) ([]BadgeID, error) {
	ctx := &checkCtx{
		db:        e.db,
		profileID: profileID,
	}

	var unlocked []BadgeID

	for _, badge := range BadgeList {
		progress, maxProgress, earned, err := evaluateBadge(ctx, badge.ID)
		if err != nil {
			return nil, fmt.Errorf("evaluate badge %s: %w", badge.ID, err)
		}

		var existingUnlockedAt string
		var rowExists bool
		if qErr := e.db.QueryRow(
			`SELECT COALESCE(unlocked_at, '') FROM achievements WHERE profile_id=? AND badge_id=?`,
			profileID, string(badge.ID),
		).Scan(&existingUnlockedAt); qErr == nil {
			rowExists = true
		}

		isUnlocked := existingUnlockedAt != ""
		newlyUnlocked := earned && !isUnlocked

		if newlyUnlocked {
			unlocked = append(unlocked, badge.ID)
		}

		now := time.Now().UTC().Format(time.RFC3339)
		if rowExists {
			unlockedAt := existingUnlockedAt
			if newlyUnlocked {
				unlockedAt = now
			}
			_, err = e.db.Exec(
				`UPDATE achievements SET unlocked_at=?, progress_current=?, progress_max=? WHERE profile_id=? AND badge_id=?`,
				unlockedAt, progress, maxProgress, profileID, string(badge.ID))
		} else {
			unlockedAt := ""
			if earned {
				unlockedAt = now
			}
			_, err = e.db.Exec(
				`INSERT INTO achievements (profile_id, badge_id, unlocked_at, progress_current, progress_max) VALUES (?, ?, ?, ?, ?)`,
				profileID, string(badge.ID), unlockedAt, progress, maxProgress)
		}
		if err != nil {
			return nil, fmt.Errorf("save achievement %s: %w", badge.ID, err)
		}
	}

	return unlocked, nil
}

type checkCtx struct {
	db        *sql.DB
	profileID string
}

func evaluateBadge(ctx *checkCtx, id BadgeID) (progress, maxProgress int, earned bool, err error) {
	switch id {
	case BadgeFirstSession:
		var count int
		err = ctx.db.QueryRow(
			`SELECT COUNT(*) FROM quiz_sessions WHERE profile_id=? AND status='completed'`,
			ctx.profileID,
		).Scan(&count)
		return count, 1, count >= 1, err

	case BadgeCenturion:
		var total int
		err = ctx.db.QueryRow(
			`SELECT COALESCE(SUM(total_attempted),0) FROM profile_stats WHERE profile_id=?`,
			ctx.profileID,
		).Scan(&total)
		return total, 100, total >= 100, err

	case BadgeHotStreak:
		var best int
		err = ctx.db.QueryRow(
			`SELECT COALESCE(MAX(best_streak),0) FROM profile_stats WHERE profile_id=?`,
			ctx.profileID,
		).Scan(&best)
		return best, 10, best >= 10, err

	case BadgeJackOfAll:
		var practiced int
		err = ctx.db.QueryRow(
			`SELECT COUNT(DISTINCT domain) FROM profile_stats WHERE profile_id=? AND total_attempted>0`,
			ctx.profileID,
		).Scan(&practiced)
		return practiced, 12, practiced >= 12, err

	case BadgeMarathon:
		var count int
		err = ctx.db.QueryRow(
			`SELECT COUNT(*) FROM quiz_sessions WHERE profile_id=? AND status='completed'`,
			ctx.profileID,
		).Scan(&count)
		return count, 10, count >= 10, err

	case BadgePerfectionist:
		var hasPerfect bool
		err = ctx.db.QueryRow(
			`SELECT COUNT(*) > 0 FROM quiz_sessions
			 WHERE profile_id=? AND status='completed' AND question_count>=10 AND correct_count=question_count`,
			ctx.profileID,
		).Scan(&hasPerfect)
		perfCount := 0
		if hasPerfect {
			perfCount = 1
		}
		return perfCount, 1, hasPerfect, err

	case BadgeScholar:
		var totalSecs int
		err = ctx.db.QueryRow(
			`SELECT COALESCE(SUM(duration_secs),0) FROM quiz_sessions WHERE profile_id=? AND status='completed'`,
			ctx.profileID,
		).Scan(&totalSecs)
		hours := totalSecs / 3600
		return hours, 5, totalSecs >= 5*3600, err

	case BadgeIronWill:
		var hasFullExam bool
		err = ctx.db.QueryRow(
			`SELECT COUNT(*) > 0 FROM quiz_sessions
			 WHERE profile_id=? AND status='completed' AND mode='exam' AND question_count>=100`,
			ctx.profileID,
		).Scan(&hasFullExam)
		examCount := 0
		if hasFullExam {
			examCount = 1
		}
		return examCount, 1, hasFullExam, err

	default:
		return 0, 0, false, fmt.Errorf("unknown badge: %s", id)
	}
}

// GetAchievements returns all achievements for a profile, in display order.
func (e *Engine) GetAchievements(profileID string) ([]AchievementRow, error) {
	rows, err := e.db.Query(
		`SELECT badge_id, COALESCE(unlocked_at, ''), progress_current, progress_max
		 FROM achievements WHERE profile_id=? ORDER BY unlocked_at DESC`,
		profileID,
	)
	if err != nil {
		return nil, fmt.Errorf("query achievements: %w", err)
	}
	defer rows.Close()

	byID := make(map[BadgeID]*AchievementRow)
	for rows.Next() {
		var r AchievementRow
		var ts string
		if err := rows.Scan(&r.BadgeID, &ts, &r.ProgressCurrent, &r.ProgressMax); err != nil {
			return nil, fmt.Errorf("scan achievement: %w", err)
		}
		r.ProfileID = profileID
		if ts != "" {
			r.UnlockedAt, _ = time.Parse(time.RFC3339, ts)
		}
		byID[r.BadgeID] = &r
	}

	result := make([]AchievementRow, 0, len(BadgeList))
	for _, b := range BadgeList {
		if row, ok := byID[b.ID]; ok {
			result = append(result, *row)
		} else {
			result = append(result, AchievementRow{
				ProfileID: profileID,
				BadgeID:   b.ID,
			})
		}
	}
	return result, nil
}
