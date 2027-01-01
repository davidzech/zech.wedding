const { test, expect } = require('./helpers');

test('a guest gets in with the password and stays in', async ({ page }) => {
  await page.goto('/travel');
  await expect(page.getByRole('heading', { name: 'Enter password to view this site' })).toBeVisible();
  await expect(page.getByText('Grand Island')).toHaveCount(0);

  await page.getByLabel('Password').fill('nope');
  await page.getByRole('button', { name: 'Submit' }).click();
  await expect(page.getByRole('alert')).toHaveText('Incorrect Password');

  await page.getByLabel('Password').fill('Europe');
  await page.getByRole('button', { name: 'Submit' }).click();
  await expect(page).toHaveURL('/travel');
  await expect(page.getByRole('heading', { name: 'The Venue' })).toBeVisible();

  await page.goto('/schedule');
  await expect(page.getByRole('heading', { name: '5:00 PM' })).toBeVisible();
});
