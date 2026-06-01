import { defineConfig } from 'vitest/config'

export default defineConfig({
  test: {
    globals: true,
    environment: 'node',
    include: ['src/**/*.test.ts', 'tests/**/*.test.ts'],
    coverage: {
      provider: 'v8',
      thresholds: {
        lines: 80,
        functions: 90,
        branches: 75,
        statements: 80,
      },
      exclude: [
        '**/node_modules/**',
        '**/*.d.ts',
        '**/index.ts',
        '**/migrations/**',
        '**/questions/sources/**',
      ],
    },
  },
})
