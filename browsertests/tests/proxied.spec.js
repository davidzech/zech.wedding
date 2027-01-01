// The patches to the pages proxied from The Knot, run against the stand-in page
// in browser_test.go.
const { test, expect, unlock } = require('./helpers');

const knotPath = '/us/anne-nguyen-and-david-zech-2027-06-05';

test.beforeEach(async ({ context, baseURL, page }) => {
  await unlock(context, baseURL);
  await page.goto('/registry');
});

test('the header, title, and footer are patched', async ({ page }) => {
  await expect(page).toHaveTitle("Anne & David's Wedding");
  await expect(page.getByTestId('header-wedding-date-location')).toHaveCount(0);
  await expect(page.locator('footer[data-zech-footer] .zech-diamond')).toBeVisible();
  await expect(page.getByText('The Knot footer')).toHaveCount(0);
});

test('a Schedule link is added once, even when the page redraws', async ({ page }) => {
  const schedule = page.getByRole('link', { name: 'Schedule' });
  await expect(schedule).toHaveCount(1);

  await page.getByRole('button', { name: 'Redraw' }).click();
  await expect(schedule).toHaveCount(2); // one per nav
  await expect(page.getByTestId('header-wedding-date-location')).toHaveCount(0);

  await schedule.first().click();
  await expect(page).toHaveURL('/schedule');
});

test('the RSVP app takes our hostname for one of its own', async ({ page }) => {
  const result = await page.evaluate(() => [
    location.hostname.endsWith('xogrp.com'),
    location.hostname.endsWith('.theknot.com'),
    'example.com'.endsWith('xogrp.com'),
    'example.com'.endsWith('.com'),
    'example.com'.endsWith('example', 7)
  ]);
  expect(result).toEqual([true, false, false, true, true]);
});

test("links load our page rather than The Knot's router", async ({ page }) => {
  await page.getByRole('link', { name: 'Travel' }).click();
  await expect(page).toHaveURL('/travel');
  await expect(page.getByRole('heading', { name: 'The Venue' })).toBeVisible();
});

for (const [target, want] of [[knotPath, '/'], [`${knotPath}/registry`, '/registry'], [`${knotPath}/travel`, '/travel']]) {
  test(`a script going to theknot.com${target} stays on this site, at ${want}`, async ({ page }) => {
    await page.evaluate((url) => location.assign(url), `https://www.theknot.com${target}`);
    await expect(page).toHaveURL(want);
  });
}
