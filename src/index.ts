#!/usr/bin/env bun
import { Command } from 'commander'
import { env } from './lib/env'

const program = new Command()

program
  .name('cisco-quiz')
  .description('Premium CLI quiz game for Cisco certification exam prep')
  .version('0.1.0')

program
  .command('quiz')
  .description('Start a practice quiz session')
  .option('-d, --domains <domains>', 'Comma-separated list of domains to include')
  .option('-n, --count <number>', 'Number of questions', String(env.DEFAULT_QUESTION_COUNT))
  .option('-t, --time <minutes>', 'Time limit in minutes', String(env.DEFAULT_EXAM_DURATION))
  .option('--difficulty <level>', 'Filter by difficulty (easy, medium, hard)')
  .option('--version <version>', 'Exam blueprint version', env.EXAM_VERSION)
  .action(async (options) => {
    const { runQuiz } = await import('./cli/commands/quiz')
    await runQuiz(options)
  })

program
  .command('exam')
  .description('Start a full exam simulation')
  .option('--version <version>', 'Exam blueprint version', env.EXAM_VERSION)
  .option('-t, --time <minutes>', 'Time limit in minutes', String(env.DEFAULT_EXAM_DURATION))
  .action(async (options) => {
    const { runExam } = await import('./cli/commands/exam')
    await runExam(options)
  })

program
  .command('progress')
  .description('View your study progress and statistics')
  .option('--profile <name>', 'Profile name', 'default')
  .action(async (options) => {
    const { showProgress } = await import('./cli/commands/progress')
    await showProgress(options)
  })

program
  .command('review')
  .description('Review previously missed questions')
  .option('-d, --domains <domains>', 'Comma-separated list of domains to review')
  .option('--profile <name>', 'Profile name', 'default')
  .action(async (options) => {
    const { runReview } = await import('./cli/commands/review')
    await runReview(options)
  })

program
  .command('seed')
  .description('Import questions from JSON source files into the database')
  .option('-s, --source <path>', 'Path to a specific JSON file to import')
  .option('--force', 'Re-import even if duplicate fingerprints exist')
  .action(async (options) => {
    const { seedQuestions } = await import('./questions/seed')
    await seedQuestions(options)
  })

program.parse(process.argv)
