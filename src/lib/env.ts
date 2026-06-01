import { z } from 'zod'

const envSchema = z.object({
  DB_PATH: z.string().default('~/.cisco-quiz/cisco-quiz.db'),
  EXAM_VERSION: z.enum(['v1.1', 'v2.0']).default('v1.1'),
  DEFAULT_QUESTION_COUNT: z.coerce.number().int().min(1).max(200).default(20),
  DEFAULT_EXAM_DURATION: z.coerce.number().int().min(1).max(180).default(120),
  THEME: z.enum(['dark', 'light', 'auto']).default('auto'),
  LOG_LEVEL: z.enum(['debug', 'info', 'warn', 'error']).default('info'),
  MAX_LOG_LINES: z.coerce.number().int().min(100).max(10000).default(1000),
  PASS_THRESHOLD: z.coerce.number().int().min(600).max(1000).default(825),
})

export type Env = z.infer<typeof envSchema>

function resolveHome(path: string): string {
  if (path.startsWith('~')) {
    return path.replace('~', process.env.HOME ?? process.env.USERPROFILE ?? '/tmp')
  }
  return path
}

const parsed = envSchema.safeParse(process.env)

export const env: Env = parsed.success
  ? { ...parsed.data, DB_PATH: resolveHome(parsed.data.DB_PATH) }
  : {
      ...envSchema.parse({}),
      DB_PATH: resolveHome('~/.cisco-quiz/cisco-quiz.db'),
    }
