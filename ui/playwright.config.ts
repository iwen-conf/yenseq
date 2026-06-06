import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  retries: 0,
  workers: 1,
  timeout: 60_000,
  expect: {
    timeout: 10_000,
  },
  use: {
    baseURL: 'http://127.0.0.1:4173',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  webServer: [
    {
      command: 'rm -f /tmp/cloudpsi-e2e.db && env -u GOROOT go run ./cmd/server --addr 127.0.0.1:8115 --db /tmp/cloudpsi-e2e.db',
      cwd: '../backend',
      url: 'http://127.0.0.1:8115/health',
      name: 'backend',
      timeout: 120_000,
      reuseExistingServer: false,
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 4173',
      cwd: '.',
      url: 'http://127.0.0.1:4173',
      name: 'frontend',
      timeout: 120_000,
      reuseExistingServer: false,
    },
  ],
})
