import { test as base, expect, request, type Page } from '@playwright/test';

export const appUrl = 'http://localhost:8190';
export const mockUrl = 'http://localhost:9190';

export type Person = 'anna' | 'ben' | 'fiona';
const names = { anna: 'Anna Muster', ben: 'Ben Beispiel', fiona: 'Fiona Finanz' };

// Calls the API as a person, whose key the mock takes as a refresh token
export async function apiAs(person: Person) {
	const mock = await request.newContext();
	const response = await mock.post(`${mockUrl}/entra/token`, {
		form: { grant_type: 'refresh_token', refresh_token: person }
	});
	const { access_token } = await response.json();
	return request.newContext({
		baseURL: appUrl,
		extraHTTPHeaders: { Authorization: `Bearer ${access_token}` }
	});
}

export async function signIn(page: Page, person: Person, path = '/') {
	await page.goto(path);
	await page.getByRole('link', { name: names[person] }).click();
	await page.waitForURL(`${appUrl}${path}`);
}

// Any picture will do as a receipt, because the mock reads the same from all of them
export async function photo(page: Page) {
	return { name: 'lunch.png', mimeType: 'image/png', buffer: await page.screenshot() };
}

export async function choose(page: Page, field: string, option: string) {
	await page.getByRole('combobox', { name: field }).click();
	await page.getByRole('option', { name: option }).click();
}

// Desktops show expenses in a table and phones in a list, with only one of the two visible
export function expenseRow(page: Page, description: string) {
	return page
		.getByRole('row')
		.or(page.getByRole('listitem'))
		.filter({ hasText: description, visible: true });
}

// Fails a test when the browser blocks something because of the Content Security Policy
export const test = base.extend({
	page: async ({ page }, use) => {
		const blocked: string[] = [];
		page.on('console', (message) => {
			if (/content security policy/i.test(message.text())) blocked.push(message.text());
		});
		await use(page);
		expect(blocked).toEqual([]);
	}
});
export { expect };
