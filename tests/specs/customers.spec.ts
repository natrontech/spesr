import { expect, signIn, test } from '../utils.ts';

test('syncs customers from bexio once finance connects it', async ({ page }) => {
	await signIn(page, 'fiona', '/settings/customers');
	// The other project may have connected it already
	const bexio = page.getByRole('button', { name: 'bexio' });
	const connected = (await bexio.innerText()).trim() === 'bexio';
	const connection = page.waitForResponse('**/api/bexio/connection');
	await bexio.click();
	if (connected) await page.getByRole('menuitem', { name: 'Reconnect' }).click();
	expect((await connection).ok()).toBe(true);
	await page.waitForURL('**/settings/customers');
	await bexio.click();
	await expect(page.getByText('Last synced on')).toBeVisible();
	await page.keyboard.press('Escape');

	// Suppliers stay away, and only customers of Spesr's own can be renamed
	const customer = page.getByRole('row', { name: 'Petra Muster' });
	await expect(customer).toContainText('bexio');
	await expect(customer.getByRole('button')).toHaveCount(0);
	await expect(page.getByRole('row', { name: 'Paper Supplies' })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Add customer' })).toBeVisible();
});

test('refuses a connection to bexio that somebody else started', async ({ page }) => {
	await signIn(page, 'fiona', '/settings/customers');
	await page.goto('/auth/bexio?code=foreign');
	await expect(page.getByRole('heading', { name: 'Failed to connect bexio' })).toBeVisible();
});
