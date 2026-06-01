import { env } from './env'

type LogLevel = 'debug' | 'info' | 'warn' | 'error'

const LEVEL_NUM: Record<LogLevel, number> = {
  debug: 0,
  info: 1,
  warn: 2,
  error: 3,
}

function shouldLog(level: LogLevel): boolean {
  return LEVEL_NUM[level] >= LEVEL_NUM[env.LOG_LEVEL]
}

function formatMessage(level: LogLevel, msg: string, ctx?: Record<string, unknown>): string {
  const ts = new Date().toISOString()
  const prefix = `[${ts}] [${level.toUpperCase()}]`
  if (ctx && Object.keys(ctx).length > 0) {
    return `${prefix} ${msg} ${JSON.stringify(ctx)}`
  }
  return `${prefix} ${msg}`
}

export const logger = {
  debug: (msg: string, ctx?: Record<string, unknown>) => {
    if (shouldLog('debug')) console.debug(formatMessage('debug', msg, ctx))
  },
  info: (msg: string, ctx?: Record<string, unknown>) => {
    if (shouldLog('info')) console.info(formatMessage('info', msg, ctx))
  },
  warn: (msg: string, ctx?: Record<string, unknown>) => {
    if (shouldLog('warn')) console.warn(formatMessage('warn', msg, ctx))
  },
  error: (msg: string, ctx?: Record<string, unknown>) => {
    if (shouldLog('error')) console.error(formatMessage('error', msg, ctx))
  },
}
