import { api, call } from '#lib/api/index.ts';
import { dayRange, recent } from '#lib/expenses/periods.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent, url }) => {
	const period = url.searchParams.get('period') ?? recent;
	const { user } = await parent();

	const [expenses, customers, types] = await Promise.all([
		call(api.GET('/api/expenses', { params: { query: { ...dayRange(period), userId: user.id } } })),
		call(api.GET('/api/customers')),
		call(api.GET('/api/expense-types'))
	]);
	return { period, expenses, customers, types };
};
