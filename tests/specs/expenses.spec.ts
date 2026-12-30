import type { Page } from '@playwright/test';
import { choose, expect, expenseRow, photo, signIn, test } from '../utils.ts';

const pdf = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 300]>>endobj
trailer<</Root 1 0 R>>
%%EOF`;

async function openForm(page: Page) {
	await page.getByRole('button', { name: 'Add expense' }).click();
	return page.getByRole('dialog', { name: 'Add expense' });
}

test.beforeEach(({ page }) => signIn(page, 'anna'));

test('fills in the form from a receipt and converts the amount to CHF', async ({ page }) => {
	const description = `Lunch ${crypto.randomUUID()}`;
	const receipt = await photo(page);
	const form = await openForm(page);
	await form.getByLabel('A photo or a PDF').setInputFiles(receipt);

	await expect(form.getByText('From the receipt, please check')).toHaveCount(4);
	await expect(form.getByLabel('Amount', { exact: true })).toHaveValue('42.50');
	await expect(form.getByRole('combobox', { name: 'Currency' })).toHaveText(/EUR/);
	await expect(form.getByRole('combobox', { name: 'Expense type' })).toHaveText('Meals');
	await expect(form.getByLabel('Description')).toHaveValue('Café Central, lunch');
	await expect(form.getByLabel('Amount in CHF')).toHaveValue('39.95');

	await form.getByLabel('Description').fill(description);
	await choose(page, 'Customer', 'Example Ltd');
	await form.getByRole('button', { name: 'Save' }).click();

	// The saved expense shows both amounts and its receipt
	const row = expenseRow(page, description);
	await expect(row).toContainText('42.50');
	await expect(row).toContainText('39.95');
	await row.getByRole('button').click();
	await expect(page.getByRole('dialog').getByRole('img', { name: 'Receipt' })).toBeVisible();
});

test('keeps what the person entered while the receipt was read', async ({ page }) => {
	const receipt = await photo(page);
	const form = await openForm(page);
	await form.getByLabel('A photo or a PDF').setInputFiles(receipt);
	await form.getByLabel('Amount', { exact: true }).fill('99');

	await expect(form.getByLabel('Description')).toHaveValue('Café Central, lunch');
	await expect(form.getByLabel('Amount', { exact: true })).toHaveValue('99');
	await expect(form.getByText('From the receipt, please check')).toHaveCount(4);
	await expect(form.getByLabel('Amount in CHF')).toHaveValue('93.06');

	// The person's own CHF amount wins over the exchange rate as well
	await form.getByLabel('Amount in CHF').fill('95');
	await form.getByLabel('Amount', { exact: true }).fill('100');
	await expect(form.getByLabel('Amount in CHF')).toHaveValue('95');
});

test('turns down a receipt from a past month', async ({ page }) => {
	await page.route('**/api/receipts/*/extract', (route) =>
		route.fulfill({ json: { date: '2026-01-15' } })
	);
	const receipt = await photo(page);
	const form = await openForm(page);
	await form.getByLabel('A photo or a PDF').setInputFiles(receipt);
	await expect(form.getByRole('alert')).toHaveText(/Past months are closed/);

	// The calendar opens on this month and doesn't go back any further
	await form.getByLabel('Date', { exact: true }).click();
	await expect(page.getByRole('button', { name: 'Previous' })).toBeDisabled();
	await page.locator('[data-today]:not([data-outside-month])').last().click();
	await expect(form.getByRole('alert')).toHaveCount(0);
});

test('saves an expense without a receipt', async ({ page }) => {
	const description = `Without receipt ${crypto.randomUUID()}`;
	const customer = `New customer ${crypto.randomUUID()}`;
	const form = await openForm(page);
	await form.getByRole('button', { name: 'Continue without receipt' }).click();

	await form.getByLabel('Amount').fill('12.5');
	await form.getByRole('button', { name: 'Save' }).click();
	await expect(form.getByRole('alert')).toHaveText(['Choose an expense type', 'Choose a customer']);

	await choose(page, 'Expense type', 'Meals');
	await page.getByRole('combobox', { name: 'Customer' }).click();
	await page.getByPlaceholder('Search', { exact: true }).fill(customer);
	await page.getByRole('option', { name: `Add “${customer}”` }).click();
	await form.getByLabel('Description').fill(description);
	await form.getByRole('button', { name: 'Save' }).click();
	await expect(expenseRow(page, description)).toContainText('12.50');

	// Changing the type to a distance drops the currency
	await expenseRow(page, description).getByRole('button').click();
	await page.getByRole('button', { name: 'Edit' }).click();
	await choose(page, 'Expense type', 'Car');
	await page.getByLabel('Distance in km').fill('80');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(expenseRow(page, description)).toContainText('80 km');

	await expenseRow(page, description).getByRole('button').click();
	await page.getByRole('button', { name: 'Delete' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click();
	await expect(expenseRow(page, description)).toHaveCount(0);
});

test('zooms into a receipt without squeezing the form', async ({ page }) => {
	const receipt = await photo(page);
	const form = await openForm(page);
	await form.getByLabel('A photo or a PDF').setInputFiles(receipt);
	const image = form.getByRole('img', { name: 'Receipt' });
	const amount = form.getByLabel('Amount', { exact: true });
	await expect(image).toBeVisible();
	const amountWidth = (await amount.boundingBox())!.width;
	const fitWidth = (await image.boundingBox())!.width;

	await form.getByRole('button', { name: 'Fit' }).click();
	await page.getByRole('menuitemradio', { name: '300%' }).click();
	await expect(form.getByRole('button', { name: '300%' })).toBeVisible();
	await expect.poll(async () => (await image.boundingBox())!.width).toBeCloseTo(fitWidth * 3, -1);
	expect((await amount.boundingBox())!.width).toBeCloseTo(amountWidth);
});

test('renders long lists in parts', async ({ page }) => {
	await page.route('**/api/expenses?*', (route) =>
		route.fulfill({
			json: Array.from({ length: 150 }, (_, id) => ({
				id: String(id),
				user: { id: 'anna', name: 'Anna Muster', email: '', objectId: '' },
				customer: { id: 'acme', name: 'Acme' },
				type: { id: 'meals', name: 'Meals', unit: 'CHF' },
				date: '2026-01-01',
				description: 'One of many',
				amount: 100,
				currency: 'CHF',
				amountChf: 100,
				companyCard: false
			}))
		})
	);
	await page.reload();
	await expect(expenseRow(page, 'One of many')).toHaveCount(100);
	await page.getByRole('button', { name: 'Show more' }).filter({ visible: true }).click();
	await expect(expenseRow(page, 'One of many')).toHaveCount(150);
});

test('shows a PDF receipt', async ({ page }) => {
	const form = await openForm(page);
	await form
		.getByLabel('A photo or a PDF')
		.setInputFiles({ name: 'invoice.pdf', mimeType: 'application/pdf', buffer: Buffer.from(pdf) });
	await expect(form.locator('canvas')).toBeVisible();
});

test('focuses the search with the shortcut, but not behind a dialog', async ({ page }) => {
	const search = page.getByRole('searchbox', { name: 'Search expenses' });
	await expect(search).toBeVisible();
	await page.keyboard.press('ControlOrMeta+f');
	await expect(search).toBeFocused();

	const form = await openForm(page);
	await expect(form).toBeFocused();
	await page.keyboard.press('ControlOrMeta+f');
	await expect(form).toBeFocused();
});

test('opens the search from its icon on phones', async ({ page, isMobile }) => {
	test.skip(!isMobile, 'Desktops always show the search box');
	const search = page.getByRole('searchbox', { name: 'Search expenses' });
	await page.getByRole('button', { name: 'Search', exact: true }).click();
	await expect(search).toBeFocused();
	await search.fill('Nothing is called this');
	await expect(page.getByText('No matches.').filter({ visible: true })).toBeVisible();

	// Closing it must not leave a filter behind that nobody sees
	await page.getByRole('button', { name: 'Close search' }).click();
	await expect(search).toHaveValue('');
});
