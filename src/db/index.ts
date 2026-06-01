import Database from 'bun:sqlite'
import { existsSync, mkdirSync } from 'node:fs'
import { dirname } from 'node:path'
import { drizzle } from 'drizzle-orm/bun-sqlite'
import { env } from '../lib/env'
import { logger } from '../lib/logger'
import * as schema from './schema'

function ensureDbPath(dbPath: string): string {
  const dir = dirname(dbPath)
  if (!existsSync(dir)) {
    mkdirSync(dir, { recursive: true })
    logger.info('Created database directory', { path: dir })
  }
  return dbPath
}

const dbPath = ensureDbPath(env.DB_PATH)

const sqlite = new Database(dbPath, { create: true })

// Performance optimizations
sqlite.run('PRAGMA journal_mode = WAL')
sqlite.run('PRAGMA synchronous = NORMAL')
sqlite.run('PRAGMA cache_size = -8000') // 8MB cache
sqlite.run('PRAGMA foreign_keys = ON')
sqlite.run('PRAGMA temp_store = MEMORY')
sqlite.run('PRAGMA mmap_size = 30000000000') // 30GB address space for mmap

export const db = drizzle(sqlite, { schema })
export { sqlite }

logger.info('Database connected', { path: dbPath, mode: 'WAL' })
