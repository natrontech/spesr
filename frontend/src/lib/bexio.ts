import { api, call } from '#lib/api/index.ts';

const verifierKey = 'bexio-verifier';
const redirectUri = `${location.origin}/auth/bexio`;

// Leaves for bexio, which returns to the page that finishes the connection
export async function connectBexio() {
	const { url, verifier } = await call(api.POST('/api/bexio/sign-in', { body: { redirectUri } }));
	sessionStorage.setItem(verifierKey, verifier);
	location.assign(url);
}

// Finishes the connection with what bexio added to the address
export async function completeBexioConnection() {
	const answer = new URLSearchParams(location.search);
	const code = answer.get('code');
	const verifier = sessionStorage.getItem(verifierKey);
	if (!code || !verifier) {
		throw new Error(answer.get('error_description') ?? 'The sign-in to bexio wasn’t finished');
	}
	await call(api.PUT('/api/bexio/connection', { body: { code, verifier, redirectUri } }));
	sessionStorage.removeItem(verifierKey);
}
