const base = require('@playwright/test');

// Every test fails on a script error, and never talks to the real Knot.
const test = base.test.extend({
  page: async ({ page }, use) => {
    const errors = [];
    const escaped = [];
    page.on('pageerror', (e) => errors.push(e.message));
    await page.route(/^https:\/\/([a-z]+\.)?(theknot|xogrp)\.com\//, (route) => {
      escaped.push(route.request().url());
      return route.abort();
    });
    await use(page);
    base.expect(errors, 'script errors').toEqual([]);
    base.expect(escaped, 'requests to The Knot').toEqual([]);
  }
});

// Enters the site as a guest who already gave the password.
async function unlock(context, baseURL) {
  await context.addCookies([{ name: 'wws-pin', value: 'Europe', url: baseURL }]);
}

module.exports = { test, expect: base.expect, unlock };
