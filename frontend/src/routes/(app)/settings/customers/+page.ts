import { api, call } from '#lib/api/index.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent }) => {
	const { user } = await parent();
	const [customers, bexio] = await Promise.all([
		call(api.GET('/api/customers')),
		// Only finance connects bexio
		user.finance ? call(api.GET('/api/bexio')) : undefined
	]);
	return { customers, bexio };
};
