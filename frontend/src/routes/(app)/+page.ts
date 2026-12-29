import { api, call } from '#lib/api/index.ts';
import { dayRange, recent } from '#lib/expenses/periods.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent, url }) => {
	const period = url.searchParams.get('period') ?? recent;
	const personId = url.searchParams.get('person') ?? '';
	const { user } = await parent();

	const [expenses, customers, types, people] = await Promise.all([
		call(
			api.GET('/api/expenses', {
				params: { query: { ...dayRange(period), userId: personId || undefined } }
			})
		),
		call(api.GET('/api/customers')),
		call(api.GET('/api/expense-types')),
		user.finance ? call(api.GET('/api/users')) : []
	]);
	return { period, personId, expenses, customers, types, people };
};
