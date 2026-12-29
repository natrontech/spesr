import { api, call } from '#lib/api/index.ts';

export const load = async () => ({ customers: await call(api.GET('/api/customers')) });
