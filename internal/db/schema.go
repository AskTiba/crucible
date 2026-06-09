package db

import "database/sql"

// Questions table columns
const (
	createQuestions = `
CREATE TABLE IF NOT EXISTS questions (
	id              TEXT PRIMARY KEY,
	fingerprint     TEXT NOT NULL UNIQUE,
	exam_family     TEXT NOT NULL DEFAULT 'ccna',
	blueprint_ver   TEXT NOT NULL DEFAULT 'v1.1',
	domain          TEXT NOT NULL,
	topic_id        TEXT,
	question_text   TEXT NOT NULL,
	question_type   TEXT NOT NULL DEFAULT 'single'
	                CHECK(question_type IN ('single','multiple','truefalse','fillblank','ordering')),
	choices         TEXT NOT NULL,  -- JSON array
	correct_indices TEXT NOT NULL,  -- JSON array of ints
	explanation     TEXT NOT NULL DEFAULT '',
	difficulty      TEXT NOT NULL DEFAULT 'medium'
	                CHECK(difficulty IN ('easy','medium','hard')),
	tags            TEXT NOT NULL DEFAULT '[]',  -- JSON array
	source          TEXT NOT NULL DEFAULT 'original',
	status          TEXT NOT NULL DEFAULT 'draft'
	                CHECK(status IN ('draft','reviewed','published')),
	ref_id          TEXT,
	times_used      INTEGER NOT NULL DEFAULT 0,
	times_correct   INTEGER NOT NULL DEFAULT 0,
	created_at      TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
);`

	createQuestionsIndexes = `
CREATE INDEX IF NOT EXISTS idx_q_domain   ON questions(domain, status);
CREATE INDEX IF NOT EXISTS idx_q_difficulty ON questions(difficulty, status);
CREATE INDEX IF NOT EXISTS idx_q_family   ON questions(exam_family, blueprint_ver);
CREATE INDEX IF NOT EXISTS idx_q_status   ON questions(status);
CREATE INDEX IF NOT EXISTS idx_q_usage    ON questions(times_used);
CREATE INDEX IF NOT EXISTS idx_q_fingerprint ON questions(fingerprint);`

	createQuizSessions = `
CREATE TABLE IF NOT EXISTS quiz_sessions (
	id              TEXT PRIMARY KEY,
	mode            TEXT NOT NULL CHECK(mode IN ('practice','exam','review','flashcard')),
	blueprint_ver   TEXT NOT NULL,
	profile_id      TEXT NOT NULL DEFAULT 'default',
	domains_selected TEXT NOT NULL,  -- JSON array
	question_count  INTEGER NOT NULL DEFAULT 0,
	correct_count   INTEGER NOT NULL DEFAULT 0,
	score           REAL NOT NULL DEFAULT 0,
	duration_secs   INTEGER NOT NULL DEFAULT 0,
	started_at      TEXT NOT NULL DEFAULT (datetime('now')),
	completed_at    TEXT,
	status          TEXT NOT NULL DEFAULT 'in_progress'
	                CHECK(status IN ('in_progress','completed','abandoned')),
	resume_state    TEXT  -- JSON blob for SIGINT resume
);`

	createQuizSessionIndexes = `
CREATE INDEX IF NOT EXISTS idx_qs_profile ON quiz_sessions(profile_id, started_at);
CREATE INDEX IF NOT EXISTS idx_qs_status  ON quiz_sessions(status, started_at);`

	createSessionAnswers = `
CREATE TABLE IF NOT EXISTS session_answers (
	id                TEXT PRIMARY KEY,
	session_id        TEXT NOT NULL REFERENCES quiz_sessions(id) ON DELETE CASCADE,
	question_id       TEXT NOT NULL REFERENCES questions(id),
	selected_indices  TEXT NOT NULL,  -- JSON array
	is_correct        INTEGER NOT NULL CHECK(is_correct IN (0,1)),
	time_spent_secs   INTEGER NOT NULL DEFAULT 0,
	answered_at       TEXT NOT NULL DEFAULT (datetime('now'))
);`

	createSessionAnswerIndexes = `
CREATE INDEX IF NOT EXISTS idx_sa_session  ON session_answers(session_id);
CREATE INDEX IF NOT EXISTS idx_sa_question ON session_answers(question_id, is_correct);`

	createProfileStats = `
CREATE TABLE IF NOT EXISTS profile_stats (
	profile_id      TEXT NOT NULL DEFAULT 'default',
	domain          TEXT NOT NULL,
	total_attempted INTEGER NOT NULL DEFAULT 0,
	total_correct   INTEGER NOT NULL DEFAULT 0,
	current_streak  INTEGER NOT NULL DEFAULT 0,
	best_streak     INTEGER NOT NULL DEFAULT 0,
	last_practiced  TEXT,
	PRIMARY KEY (profile_id, domain)
);`

	createSavedLists = `
CREATE TABLE IF NOT EXISTS saved_lists (
	id            TEXT PRIMARY KEY,
	name          TEXT NOT NULL,
	profile_id    TEXT NOT NULL DEFAULT 'default',
	domains       TEXT NOT NULL DEFAULT '[]',
	count         INTEGER NOT NULL DEFAULT 20,
	difficulty    TEXT NOT NULL DEFAULT '',
	blueprint_ver TEXT NOT NULL DEFAULT 'v1.1',
	created_at    TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (profile_id, name)
);`

	createAchievements = `
CREATE TABLE IF NOT EXISTS achievements (
	profile_id      TEXT NOT NULL,
	badge_id        TEXT NOT NULL,
	unlocked_at     TEXT NOT NULL DEFAULT '',
	progress_current INTEGER NOT NULL DEFAULT 0,
	progress_max    INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (profile_id, badge_id)
);`
)

// Question represents a single quiz question.
type Question struct {
	ID             string   `json:"id"`
	RefID          string   `json:"refId"`
	Fingerprint    string   `json:"fingerprint"`
	ExamFamily     string   `json:"examFamily"`
	BlueprintVer   string   `json:"blueprintVersion"`
	Domain         string   `json:"domain"`
	TopicID        string   `json:"topicId,omitempty"`
	QuestionText   string   `json:"questionText"`
	QuestionType   string   `json:"questionType"`
	Choices        []Choice `json:"choices"`
	CorrectIndices []int    `json:"correctIndices"`
	Explanation    string   `json:"explanation"`
	Difficulty     string   `json:"difficulty"`
	Tags           []string `json:"tags"`
	Source         string   `json:"source"`
	Status         string   `json:"status"`
	TimesUsed      int      `json:"timesUsed"`
	TimesCorrect   int      `json:"timesCorrect"`
}

// Choice represents a single answer option.
type Choice struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// QuizSession represents a single quiz/exam run.
type QuizSession struct {
	ID              string   `json:"id"`
	Mode            string   `json:"mode"`
	BlueprintVer    string   `json:"blueprintVersion"`
	ProfileID       string   `json:"profileId"`
	DomainsSelected []string `json:"domainsSelected"`
	QuestionCount   int      `json:"questionCount"`
	CorrectCount    int      `json:"correctCount"`
	Score           float64  `json:"score"`
	DurationSecs    int      `json:"durationSeconds"`
	StartedAt       string   `json:"startedAt"`
	CompletedAt     *string  `json:"completedAt,omitempty"`
	Status          string   `json:"status"`
}

// SessionAnswer records a single question's answer in a session.
type SessionAnswer struct {
	ID              string `json:"id"`
	SessionID       string `json:"sessionId"`
	QuestionID      string `json:"questionId"`
	SelectedIndices []int  `json:"selectedIndices"`
	IsCorrect       bool   `json:"isCorrect"`
	TimeSpentSecs   int    `json:"timeSpentSeconds"`
	AnsweredAt      string `json:"answeredAt"`
}

// SavedList represents a reusable question set saved by the user.
type SavedList struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	ProfileID    string   `json:"profileId"`
	Domains      []string `json:"domains"`
	Count        int      `json:"count"`
	Difficulty   string   `json:"difficulty"`
	BlueprintVer string   `json:"blueprintVersion"`
	CreatedAt    string   `json:"createdAt"`
}

// ProfileStats holds per-domain statistics for a profile.
type ProfileStats struct {
	ProfileID      string `json:"profileId"`
	Domain         string `json:"domain"`
	TotalAttempted int    `json:"totalAttempted"`
	TotalCorrect   int    `json:"totalCorrect"`
	CurrentStreak  int    `json:"currentStreak"`
	BestStreak     int    `json:"bestStreak"`
	LastPracticed  string `json:"lastPracticed,omitempty"`
}

// DomainWeights maps exam domains to their percentage weights.
// DomainPrefix maps domains to short ref_id prefixes.
var DomainPrefix = map[string]string{
	"Network Fundamentals":                    "NET",
	"Network Access":                          "NAC",
	"IP Connectivity":                         "IPC",
	"IP Services":                             "IPS",
	"Security Fundamentals":                   "SEC",
	"Automation and Programmability":          "AUT",
	"Subnetting":                              "SUB",
	"Network Infrastructure and Connectivity": "NIC",
	"Switching and Network Access":            "SNA",
	"IP Routing":                              "IPR",
	"Network Services and Security":           "NSS",
	"AI, Network Operations and Management":   "AIM",
}

var DomainWeightsV1 = map[string]float64{
	"Network Fundamentals":           20.0,
	"Network Access":                 20.0,
	"IP Connectivity":                25.0,
	"IP Services":                    10.0,
	"Security Fundamentals":          15.0,
	"Automation and Programmability": 10.0,
}

var DomainWeightsV2 = map[string]float64{
	"Network Infrastructure and Connectivity": 25.0,
	"Switching and Network Access":            25.0,
	"IP Routing":                              20.0,
	"Network Services and Security":           20.0,
	"AI, Network Operations and Management":   10.0,
}

var migrationStatements = []string{
	`ALTER TABLE questions ADD COLUMN ref_id TEXT`,
	`ALTER TABLE questions ADD COLUMN easiness_factor REAL NOT NULL DEFAULT 2.5`,
	`ALTER TABLE questions ADD COLUMN review_interval INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE questions ADD COLUMN next_review TEXT`,
	`ALTER TABLE questions ADD COLUMN consecutive_correct INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE questions ADD COLUMN total_reviews INTEGER NOT NULL DEFAULT 0`,
}

func runMigrations(db *sql.DB) error {
	// Create tables
	statements := []string{
		createQuestions,
		createQuestionsIndexes,
		createQuizSessions,
		createQuizSessionIndexes,
		createSessionAnswers,
		createSessionAnswerIndexes,
		createProfileStats,
		createAchievements,
		createSavedLists,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}

	// Apply incremental migrations (best-effort — may already exist)
	for _, stmt := range migrationStatements {
		db.Exec(stmt) // ignore errors (column may already exist)
	}

	return nil
}
