import { api, call } from '#lib/api/index.ts';

export const load = async () => ({ types: await call(api.GET('/api/expense-types')) });
