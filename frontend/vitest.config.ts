import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

// Unit/component tests only (no browser e2e). Test business rules, not markup.
export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'happy-dom',
    include: ['src/**/*.test.{ts,tsx}'],
    setupFiles: ['./src/test/setup.ts'],
    restoreMocks: true,
  },
})
