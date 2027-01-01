const { test, expect } = require('@playwright/test');

// Loads the form only: it searches for nobody and sends no RSVP.
test('RSVP shows the invitation search on this site', async ({ page, context, baseURL }) => {
  await context.addCookies([{ name: 'wws-pin', value: 'Europe', url: baseURL }]);
  await page.goto('/rsvp');
  const ours = new URL(baseURL).host;
  expect(new URL(page.url()).host, 'sent elsewhere: is the server in fallback mode?').toBe(ours);
  await expect(page.getByRole('button', { name: /find your invitation/i })).toBeVisible({ timeout: 30000 });
  await page.waitForTimeout(5000); // the app leaves for a 404 page after loading
  expect(page.url()).toContain(`${ours}/us/`);
});
