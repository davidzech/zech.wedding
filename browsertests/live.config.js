// Checks the live site against The Knot's real RSVP app. The Monitor workflow
// runs it on a schedule: npx playwright test -c live.config.js
const { defineConfig, devices } = require('@playwright/test');

module.exports = defineConfig({
  testDir: './live',
  retries: 2, // one slow answer from The Knot is not an outage
  timeout: 60000,
  reporter: 'list',
  use: {
    baseURL: process.env.SITE_URL || 'https://zech.wedding',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure'
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }]
});
