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
	await signIn(page, 'anna', '/settings/customers');
	await expect(page.getByRole('heading', { name: 'Settings' })).toBeVisible();
});

test('leaves for the sign-in once, although the page makes several requests', async ({ page }) => {
	const redirects: string[] = [];
	page.on('request', (request) => {
		if (request.url().startsWith(`${mockUrl}/entra/authorize`)) redirects.push(request.url());
	});
	await page.goto('/all-expenses');
	await expect(page.getByRole('link', { name: 'Fiona Finanz' })).toBeVisible();
	expect(redirects).toHaveLength(1);
});

test('renews an expired token without a new sign-in', async ({ page }) => {
	await signIn(page, 'anna');
	await expireToken(page);

	const renewal = page.waitForResponse(`${mockUrl}/entra/token`);
	await page.reload();
	expect((await renewal).ok()).toBe(true);
	await expect(page.getByRole('heading', { name: 'Your expenses' })).toBeVisible();
});

test('stays signed out although a renewal was still running', async ({ page }) => {
	await signIn(page, 'anna');
	const account = page.getByRole('button', { name: 'Account menu' });
	await expect(account).toBeVisible();
	await expireToken(page);

	// Another period needs a new token, which arrives only after the person has signed out
	let finish = () => {};
	const finished = new Promise<void>((resolve) => (finish = resolve));
	await page.route(`${mockUrl}/entra/token`, async (route) => {
		await finished;
		await route.continue();
	});
	const started = page.waitForRequest(`${mockUrl}/entra/token`);
	await page.getByRole('button', { name: /^Period/ }).click();
	await page.getByRole('button', { name: 'Previous year' }).click();
	await page.getByRole('button', { name: /^January/ }).click();
	await started;
	await account.click();
	await page.getByRole('menuitem', { name: 'Sign out' }).click();
	const renewed = page.waitForResponse(`${mockUrl}/entra/token`);
	finish();
	await renewed;
	await page.waitForURL('/auth/login');

	await page.goto('/');
	await expect(page.getByRole('link', { name: 'Anna Muster' })).toBeVisible();
});

test('signs in again before the expense form opens when Entra no longer renews the token', async ({
	page
}) => {
	await signIn(page, 'anna');
	await expect(page.getByRole('heading', { name: 'Your expenses' })).toBeVisible();
	await expireToken(page, { refresh_token: 'ended' });

	await page.getByRole('button', { name: 'Add expense' }).click();
	await page.getByRole('link', { name: 'Anna Muster' }).click();
	await expect(page.getByRole('dialog', { name: 'Add expense' })).toBeVisible();
});

test('shows the profile picture, or the initials of people without one', async ({ page }) => {
	const account = page.getByRole('button', { name: 'Account menu' });
	await signIn(page, 'anna');
	await expect(account.locator('img')).toBeVisible();

	await account.click();
	await page.getByRole('menuitem', { name: 'Sign out' }).click();
	const missing = page.waitForResponse(/photos/);
	await signIn(page, 'ben');
	expect((await missing).status()).toBe(404);
	await expect(account).toHaveText('BB');
});
