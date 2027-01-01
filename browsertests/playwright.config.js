// The site's browser tests. Go serves the site with a stand-in for The Knot
// (TestBrowser in browser_test.go) and passes its address in BASE_URL.
const { defineConfig, devices } = require('@playwright/test');

if (!process.env.BASE_URL) {
  throw new Error('BASE_URL is not set: run the suite through Go (BROWSER_TESTS=1 go test -run TestBrowser)');
}

module.exports = defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: 'list',
  use: {
    baseURL: process.env.BASE_URL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure'
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }]
});
