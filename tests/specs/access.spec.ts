import { unzipSync } from 'fflate';
import { readFile } from 'node:fs/promises';
import { apiAs, expect, expenseRow, signIn, test } from '../utils.ts';

const today = new Date().toISOString().slice(0, 10);

// Saves an expense of Anna's with a receipt
async function createExpense(description: string, picture: Buffer) {
	const anna = await apiAs('anna');
	const post = async (url: string, options: object) =>
		(await anna.post(url, { ...options, failOnStatusCode: true })).json();
	const { id: receiptId } = await post('/api/receipts?filename=lunch.jpg', {
		data: picture,
		headers: { 'Content-Type': 'application/octet-stream' }
	});
	const [customers, types] = await Promise.all(
		['/api/customers', '/api/expense-types'].map(async (url) => (await anna.get(url)).json())
	);
	const expense = await post('/api/expenses', {
		data: {
			customerId: customers[0].id,
			typeId: types.find(({ name }: { name: string }) => name === 'Meals').id,
			date: today,
			description,
			amount: 1250,
			currency: 'CHF',
			companyCard: false,
			receiptId
		}
	});
	return { expenseId: expense.id as string, receiptId: receiptId as string };
}

test('keeps expenses and receipts from colleagues but shows them to finance', async ({ page }) => {
	const description = `Private ${crypto.randomUUID()}`;
	const picture = await page.screenshot({ type: 'jpeg' });
	const { expenseId, receiptId } = await createExpense(description, picture);
	const file = `/api/receipts/${receiptId}/file`;

	const [ben, fiona] = await Promise.all([apiAs('ben'), apiAs('fiona')]);
	expect((await page.request.get(file)).status()).toBe(401);
	expect((await ben.get(file)).status()).toBe(404);
	expect((await ben.delete(`/api/expenses/${expenseId}`)).status()).toBe(404);
	expect(await (await fiona.get(file)).body()).toEqual(picture);

	// Finance finds the expense only among everybody's, and opens it without being able to change it
	await signIn(page, 'fiona');
	await expect(page.getByRole('heading', { name: 'Your expenses' })).toBeVisible();
	await expect(expenseRow(page, description)).toHaveCount(0);
	await page.getByRole('link', { name: 'All expenses' }).click();
	await expect(expenseRow(page, description).locator('img')).toBeVisible();
	await expenseRow(page, description).getByRole('button').click();
	const details = page.getByRole('dialog');
	await expect(details.getByRole('img', { name: 'Receipt' })).toBeVisible();
	await expect(details.getByRole('button', { name: 'Edit' })).toHaveCount(0);
});

test('exports a ZIP with everybody’s receipts and the Excel list', async ({ page }) => {
	const { expenseId } = await createExpense('Export', await page.screenshot({ type: 'jpeg' }));
	await signIn(page, 'fiona', '/all-expenses');
	await page.getByRole('button', { name: 'Export', exact: true }).click();
	const dialog = page.getByRole('dialog', { name: 'Export expenses' });
	await dialog.getByRole('button', { name: 'This month' }).click();

	const download = page.waitForEvent('download');
	await dialog.getByRole('button', { name: 'Export', exact: true }).click();
	const zip = await download;
	expect(zip.suggestedFilename()).toBe(`processed_expenses_${today.slice(0, 7)}.zip`);

	const files = unzipSync(await readFile(await zip.path()));
	const names = Object.keys(files);
	expect(names.filter((name) => name.endsWith('.xlsx'))).toHaveLength(1);
	const receipt = names.find((name) => name.endsWith(`_${expenseId}.pdf`))!;
	expect(Buffer.from(files[receipt]).toString('latin1', 0, 5)).toBe('%PDF-');
});
