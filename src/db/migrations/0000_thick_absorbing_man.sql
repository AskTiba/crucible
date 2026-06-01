CREATE TABLE `profile_stats` (
	`profile_id` text DEFAULT 'default' NOT NULL,
	`domain` text NOT NULL,
	`total_attempted` integer DEFAULT 0 NOT NULL,
	`total_correct` integer DEFAULT 0 NOT NULL,
	`current_streak` integer DEFAULT 0 NOT NULL,
	`best_streak` integer DEFAULT 0 NOT NULL,
	`last_practiced` text
);
--> statement-breakpoint
CREATE UNIQUE INDEX `ps_pk_idx` ON `profile_stats` (`profile_id`,`domain`);--> statement-breakpoint
CREATE TABLE `questions` (
	`id` text PRIMARY KEY NOT NULL,
	`fingerprint` text NOT NULL,
	`exam_family` text DEFAULT 'ccna' NOT NULL,
	`blueprint_version` text DEFAULT 'v1.1' NOT NULL,
	`domain` text NOT NULL,
	`topic_id` text,
	`question_text` text NOT NULL,
	`question_type` text DEFAULT 'single' NOT NULL,
	`choices` text NOT NULL,
	`correct_indices` text NOT NULL,
	`explanation` text DEFAULT '' NOT NULL,
	`difficulty` text DEFAULT 'medium' NOT NULL,
	`tags` text DEFAULT '[]',
	`source` text DEFAULT 'original' NOT NULL,
	`status` text DEFAULT 'draft' NOT NULL,
	`times_used` integer DEFAULT 0 NOT NULL,
	`times_correct` integer DEFAULT 0 NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text NOT NULL
);
--> statement-breakpoint
CREATE UNIQUE INDEX `questions_fingerprint_unique` ON `questions` (`fingerprint`);--> statement-breakpoint
CREATE UNIQUE INDEX `q_fingerprint_idx` ON `questions` (`fingerprint`);--> statement-breakpoint
CREATE INDEX `q_domain_idx` ON `questions` (`domain`,`status`);--> statement-breakpoint
CREATE INDEX `q_difficulty_idx` ON `questions` (`difficulty`,`status`);--> statement-breakpoint
CREATE INDEX `q_exam_family_idx` ON `questions` (`exam_family`,`blueprint_version`);--> statement-breakpoint
CREATE INDEX `q_status_idx` ON `questions` (`status`);--> statement-breakpoint
CREATE INDEX `q_usage_idx` ON `questions` (`times_used`);--> statement-breakpoint
CREATE TABLE `quiz_sessions` (
	`id` text PRIMARY KEY NOT NULL,
	`mode` text NOT NULL,
	`blueprint_version` text NOT NULL,
	`profile_id` text DEFAULT 'default' NOT NULL,
	`domains_selected` text NOT NULL,
	`question_count` integer DEFAULT 0 NOT NULL,
	`correct_count` integer DEFAULT 0 NOT NULL,
	`score` real DEFAULT 0 NOT NULL,
	`duration_seconds` integer DEFAULT 0 NOT NULL,
	`started_at` text NOT NULL,
	`completed_at` text,
	`status` text DEFAULT 'in_progress' NOT NULL,
	`resume_state` text
);
--> statement-breakpoint
CREATE INDEX `qs_profile_idx` ON `quiz_sessions` (`profile_id`,`started_at`);--> statement-breakpoint
CREATE INDEX `qs_status_idx` ON `quiz_sessions` (`status`,`started_at`);--> statement-breakpoint
CREATE TABLE `session_answers` (
	`id` text PRIMARY KEY NOT NULL,
	`session_id` text NOT NULL,
	`question_id` text NOT NULL,
	`selected_indices` text NOT NULL,
	`is_correct` integer NOT NULL,
	`time_spent_seconds` integer DEFAULT 0 NOT NULL,
	`answered_at` text NOT NULL,
	FOREIGN KEY (`session_id`) REFERENCES `quiz_sessions`(`id`) ON UPDATE no action ON DELETE cascade,
	FOREIGN KEY (`question_id`) REFERENCES `questions`(`id`) ON UPDATE no action ON DELETE no action
);
--> statement-breakpoint
CREATE INDEX `sa_session_idx` ON `session_answers` (`session_id`);--> statement-breakpoint
CREATE INDEX `sa_question_stat_idx` ON `session_answers` (`question_id`,`is_correct`);