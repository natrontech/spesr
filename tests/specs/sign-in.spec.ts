import type { Page } from '@playwright/test';
import { expect, mockUrl, signIn, test } from '../utils.ts';

// Changes the stored tokens, since waiting for a real one to expire takes an hour
async function expireToken(page: Page, changes: object = {}) {
	await page.evaluate((changes) => {
		const key = Object.keys(localStorage).find((key) => key.startsWith('oidc.user:'))!;
		const user = JSON.parse(localStorage.getItem(key)!);
		localStorage.setItem(key, JSON.stringify({ ...user, expires_at: 0, ...changes }));
	}, changes);
}

test('returns to the page the person opened', async ({ page }) => {
	await signIn(page, 'anna', '/customers');
	await expect(page.getByRole('heading', { name: 'Customers' })).toBeVisible();
});

test('renews an expired token without a new sign-in', async ({ page }) => {
	await signIn(page, 'anna');
	await expireToken(page);

	const renewal = page.waitForResponse(`${mockUrl}/entra/token`);
	await page.reload();
	expect((await renewal).ok()).toBe(true);
	await expect(page.getByRole('heading', { name: 'Expenses' })).toBeVisible();
});

test('signs in again before the expense form opens when Entra no longer renews the token', async ({
	page
}) => {
	await signIn(page, 'anna');
	await expect(page.getByRole('heading', { name: 'Expenses' })).toBeVisible();
	await expireToken(page, { refresh_token: 'ended' });

	await page.getByRole('button', { name: 'Add expense' }).click();
	await page.getByRole('link', { name: 'Anna Muster' }).click();
	await expect(page.getByRole('dialog', { name: 'Add expense' })).toBeVisible();
});
