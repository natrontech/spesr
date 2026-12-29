import { api, call } from '#lib/api/index.ts';
import { getConfig } from '#lib/api/config.ts';

// Without a sign-in, the first request leaves for Entra and comes back to the same page
export const load = async () => {
	const [user, { readsReceipts }] = await Promise.all([
		call(api.GET('/api/users/me')),
		getConfig()
	]);
	return { user, readsReceipts };
};
