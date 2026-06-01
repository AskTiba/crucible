import { createId } from '@paralleldrive/cuid2'
import { index, integer, real, sqliteTable, text, uniqueIndex } from 'drizzle-orm/sqlite-core'

export const questions = sqliteTable(
  'questions',
  {
    id: text('id')
      .primaryKey()
      .$defaultFn(() => createId()),
    fingerprint: text('fingerprint').notNull().unique(),
    examFamily: text('exam_family').notNull().default('ccna'),
    blueprintVersion: text('blueprint_version').notNull().default('v1.1'),
    domain: text('domain').notNull(),
    topicId: text('topic_id'),
    questionText: text('question_text').notNull(),
    questionType: text('question_type', {
      enum: ['single', 'multiple', 'truefalse', 'fillblank', 'ordering'],
    })
      .notNull()
      .default('single'),
    choices: text('choices', { mode: 'json' }).notNull(),
    correctIndices: text('correct_indices', { mode: 'json' }).notNull(),
    explanation: text('explanation').notNull().default(''),
    difficulty: text('difficulty', { enum: ['easy', 'medium', 'hard'] })
      .notNull()
      .default('medium'),
    tags: text('tags', { mode: 'json' }).default('[]'),
    source: text('source').notNull().default('original'),
    status: text('status', { enum: ['draft', 'reviewed', 'published'] })
      .notNull()
      .default('draft'),
    timesUsed: integer('times_used').notNull().default(0),
    timesCorrect: integer('times_correct').notNull().default(0),
    createdAt: text('created_at')
      .notNull()
      .$defaultFn(() => new Date().toISOString()),
    updatedAt: text('updated_at')
      .notNull()
      .$defaultFn(() => new Date().toISOString()),
  },
  (table) => ({
    fingerprintIdx: uniqueIndex('q_fingerprint_idx').on(table.fingerprint),
    domainIdx: index('q_domain_idx').on(table.domain, table.status),
    difficultyIdx: index('q_difficulty_idx').on(table.difficulty, table.status),
    examFamilyIdx: index('q_exam_family_idx').on(table.examFamily, table.blueprintVersion),
    statusIdx: index('q_status_idx').on(table.status),
    usageIdx: index('q_usage_idx').on(table.timesUsed),
  }),
)

export const quizSessions = sqliteTable(
  'quiz_sessions',
  {
    id: text('id')
      .primaryKey()
      .$defaultFn(() => createId()),
    mode: text('mode', { enum: ['practice', 'exam', 'review', 'flashcard'] }).notNull(),
    blueprintVersion: text('blueprint_version').notNull(),
    profileId: text('profile_id').notNull().default('default'),
    domainsSelected: text('domains_selected', { mode: 'json' }).notNull(),
    questionCount: integer('question_count').notNull().default(0),
    correctCount: integer('correct_count').notNull().default(0),
    score: real('score').notNull().default(0),
    durationSeconds: integer('duration_seconds').notNull().default(0),
    startedAt: text('started_at')
      .notNull()
      .$defaultFn(() => new Date().toISOString()),
    completedAt: text('completed_at'),
    status: text('status', { enum: ['in_progress', 'completed', 'abandoned'] })
      .notNull()
      .default('in_progress'),
    resumeState: text('resume_state', { mode: 'json' }),
  },
  (table) => ({
    profileIdx: index('qs_profile_idx').on(table.profileId, table.startedAt),
    statusIdx: index('qs_status_idx').on(table.status, table.startedAt),
  }),
)

export const sessionAnswers = sqliteTable(
  'session_answers',
  {
    id: text('id')
      .primaryKey()
      .$defaultFn(() => createId()),
    sessionId: text('session_id')
      .notNull()
      .references(() => quizSessions.id, { onDelete: 'cascade' }),
    questionId: text('question_id')
      .notNull()
      .references(() => questions.id),
    selectedIndices: text('selected_indices', { mode: 'json' }).notNull(),
    isCorrect: integer('is_correct', { mode: 'boolean' }).notNull(),
    timeSpentSeconds: integer('time_spent_seconds').notNull().default(0),
    answeredAt: text('answered_at')
      .notNull()
      .$defaultFn(() => new Date().toISOString()),
  },
  (table) => ({
    sessionIdx: index('sa_session_idx').on(table.sessionId),
    questionStatIdx: index('sa_question_stat_idx').on(table.questionId, table.isCorrect),
  }),
)

export const profileStats = sqliteTable(
  'profile_stats',
  {
    profileId: text('profile_id').notNull().default('default'),
    domain: text('domain').notNull(),
    totalAttempted: integer('total_attempted').notNull().default(0),
    totalCorrect: integer('total_correct').notNull().default(0),
    currentStreak: integer('current_streak').notNull().default(0),
    bestStreak: integer('best_streak').notNull().default(0),
    lastPracticed: text('last_practiced'),
  },
  (table) => ({
    pk: uniqueIndex('ps_pk_idx').on(table.profileId, table.domain),
  }),
)
