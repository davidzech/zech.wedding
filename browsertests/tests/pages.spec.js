const { test, expect, unlock } = require('./helpers');

test.beforeEach(async ({ context, baseURL }) => unlock(context, baseURL));

const desktop = { width: 1280, height: 900 };
const phone = { width: 390, height: 812 };

test('the navigation reaches every page and marks the current one', async ({ page }) => {
  await page.goto('/');
  const nav = page.getByRole('navigation', { name: 'Pages' }).first();
  for (const [label, path] of [['Schedule', '/schedule'], ['Q + A', '/q-a'], ['Travel', '/travel'], ['Home', '/']]) {
    await nav.getByRole('link', { name: label }).click();
    await expect(page).toHaveURL(path);
    await expect(nav.locator('[aria-current="page"]')).toHaveText(label);
  }
});

for (const [size, viewport] of [['desktop', desktop], ['phone', phone]]) {
  test(`every native page loads its fonts and images on a ${size}`, async ({ page }) => {
    const failed = [];
    page.on('response', (r) => r.status() >= 400 && failed.push(`${r.status()} ${r.url()}`));
    await page.setViewportSize(viewport);
    for (const path of ['/', '/schedule', '/q-a', '/travel']) {
      await page.goto(path);
      const broken = await page.evaluate(async () => {
        await document.fonts.ready;
        await Promise.all([...document.images].map((i) => i.decode().catch(() => {})));
        const fonts = [...document.fonts].filter((f) => f.status === 'error').map((f) => f.family);
        const images = [...document.images].filter((i) => !i.naturalWidth).map((i) => i.src);
        return fonts.concat(images);
      });
      expect(broken, path).toEqual([]);
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
      expect(overflow, `${path} scrolls sideways`).toBeLessThanOrEqual(0);
    }
    expect(failed).toEqual([]);
  });
}

test('desktops get the navigation row and date, phones get the menu', async ({ page }) => {
  await page.setViewportSize(desktop);
  await page.goto('/');
  await expect(page.getByText('June 5, 2027')).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Pages' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Menu' })).toBeHidden();

  await page.setViewportSize(phone);
  await expect(page.getByText('June 5, 2027')).toBeHidden();
  await expect(page.getByRole('button', { name: 'Menu' })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'More pages' })).toBeVisible();
});

test('the phone menu opens, navigates, and closes', async ({ page }) => {
  await page.setViewportSize(phone);
  await page.goto('/');
  const button = page.getByRole('button', { name: 'Menu' });
  const menu = page.getByRole('navigation', { name: 'Menu' });
  await expect(menu).toBeHidden();

  await button.click();
  await expect(button).toHaveAttribute('aria-expanded', 'true');
  await expect(menu).toBeVisible();
  await button.click();
  await expect(menu).toBeHidden();

  await button.click();
  await menu.getByRole('link', { name: 'Travel' }).click();
  await expect(page).toHaveURL('/travel');
});

test('the venue map sits beside the address, or under it on a phone', async ({ page }) => {
  await page.setViewportSize(desktop);
  await page.goto('/travel');
  const address = page.getByText('13415 Grand Island Rd');
  const map = page.getByRole('img', { name: 'Map to the venue' });

  let a = await address.boundingBox();
  let m = await map.boundingBox();
  expect(m.x).toBeGreaterThan(a.x + 200);

  await page.setViewportSize(phone);
  a = await address.boundingBox();
  m = await map.boundingBox();
  expect(m.y).toBeGreaterThan(a.y + a.height);
});

test('old links to the schedule still work', async ({ page }) => {
  await page.goto('/#schedule');
  await expect(page).toHaveURL('/schedule');
});
