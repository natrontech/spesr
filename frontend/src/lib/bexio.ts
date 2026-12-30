import { api, call } from '#lib/api/index.ts';

const signInKey = 'bexio-sign-in';
const redirectUri = `${location.origin}/auth/bexio`;

// Leaves for bexio, which returns to the page that finishes the connection
export async function connectBexio() {
	const { url, state, verifier } = await call(
		api.POST('/api/bexio/sign-in', { body: { redirectUri } })
	);
	sessionStorage.setItem(signInKey, JSON.stringify({ state, verifier }));
	location.assign(url);
}

// Finishes the connection with what bexio added to the address
export async function completeBexioConnection() {
	const answer = new URLSearchParams(location.search);
	const code = answer.get('code');
	const { state, verifier } = JSON.parse(sessionStorage.getItem(signInKey) ?? '{}');
	if (!code || answer.get('state') !== state) {
		throw new Error(answer.get('error_description') ?? 'The sign-in to bexio wasn’t finished');
	}
	await call(api.PUT('/api/bexio/connection', { body: { code, verifier, redirectUri } }));
	sessionStorage.removeItem(signInKey);
}
