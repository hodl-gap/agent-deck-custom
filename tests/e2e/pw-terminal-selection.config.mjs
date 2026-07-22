import { defineConfig } from '@playwright/test';

// Structural terminal-selection regression. The spec reads the shipped source
// contract directly, so it does not require a live Agent Deck web server.
export default defineConfig({
  testDir: './visual',
  testMatch: 'terminal-force-selection.spec.ts',
  timeout: 30000,
  retries: 0,
  projects: [
    { name: 'chromium', use: { browserName: 'chromium' } },
  ],
});
