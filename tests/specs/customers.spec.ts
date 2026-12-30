import { apiAs, choose, expect, expenseRow, signIn, test } from '../utils.ts';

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

test('moves the expenses of a deleted customer to another one', async ({ page }) => {
	const [fiona, id] = [await apiAs('fiona'), crypto.randomUUID()];
	const post = async (url: string, data: object) =>
		(await fiona.post(url, { data, failOnStatusCode: true })).json();
	const old = await post('/api/customers', { name: `Old ${id}` });
	await post('/api/customers', { name: `New ${id}` });
	const types = await (await fiona.get('/api/expense-types')).json();
	await post('/api/expenses', {
		customerId: old.id,
		typeId: types.find(({ name }: { name: string }) => name === 'Car').id,
		date: new Date().toISOString().slice(0, 10),
		description: `Drive ${id}`,
		amount: 100,
		companyCard: false
	});

	await signIn(page, 'fiona', '/settings/customers');
	await page.getByRole('button', { name: `Old ${id}` }).click();
	await page.getByRole('textbox', { name: 'Name' }).fill(`Typed ${id}`);
	await page.getByRole('button', { name: 'Delete' }).click();
	const dialog = page.getByRole('dialog', { name: 'Delete this customer?' });

	// The form is still there while it fades out
	const form = page.getByRole('textbox', { name: 'Name' });
	await expect(form).toHaveCount(0);

	// Cancelling returns to the form with what the person already typed
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(form).toHaveValue(`Typed ${id}`);
	await expect(dialog).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Delete' })).toHaveCount(1);
	await page.getByRole('button', { name: 'Delete' }).click();
	await expect(form).toHaveCount(0);
	await expect(dialog.getByRole('button', { name: 'Delete' })).toBeDisabled();
	await choose(page, 'Move its expenses to', `New ${id}`);
	await dialog.getByRole('button', { name: 'Delete' }).click();
	await expect(page.getByRole('dialog')).toHaveCount(0);
	await expect(page.getByRole('row', { name: `Old ${id}` })).toHaveCount(0);

	await page.goto('/');
	await expect(expenseRow(page, `Drive ${id}`)).toContainText(`New ${id}`);
});
