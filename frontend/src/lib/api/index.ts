import createClient from 'openapi-fetch';
import { accessToken } from '#lib/auth.ts';
import type { components, paths } from './schema';

type Schemas = components['schemas'];
export type CurrentUser = Schemas['CurrentUser'];
export type Customer = Schemas['Customer'];
export type Expense = Schemas['Expense'];
export type ExpenseInput = Schemas['ExpenseInput'];
export type ExpenseType = Schemas['ExpenseType'];
export type ListedCustomer = Schemas['ListedCustomer'];
export type ListedExpenseType = Schemas['ListedExpenseType'];
export type Rates = Schemas['Rates'];
export type Suggestion = Schemas['Suggestion'];
export type User = Schemas['User'];

export const api = createClient<paths>({ baseUrl: location.origin });

api.use({
	async onRequest({ request }) {
		request.headers.set('Authorization', `Bearer ${await accessToken()}`);
	}
});

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

// Turns an error answer into an exception, so callers only deal with the data
export async function call<T>(
	request: Promise<{ data?: T; error?: Schemas['Body']; response: Response }>
): Promise<T> {
	const { data, error, response } = await request;
	// A proxy in front of Spesr may answer with something other than the API's error
	if (!response.ok) throw new ApiError(response.status, error?.message ?? response.statusText);
	return data as T;
}
