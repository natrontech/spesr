import { ErrorResponse, UserManager, WebStorageStateStore } from 'oidc-client-ts';
import { getConfig } from '#lib/api/config.ts';

let manager: UserManager | undefined;
let redirect: Promise<void> | undefined;

// Held while the stored tokens change, which all tabs share
const tokenLock = 'tokens';

async function userManager() {
	if (!manager) {
		const { authority, clientId, scope } = await getConfig();
		manager ??= new UserManager({
			authority,
			client_id: clientId,
			scope,
			redirect_uri: `${location.origin}/auth/callback`,
			userStore: new WebStorageStateStore({ store: localStorage }),
			// Requests renew the token when they need one, so a tab in the background stays quiet
			automaticSilentRenew: false
		});
	}
	return manager;
}

// Leaves for Entra, which returns to target once the person is signed in
export async function signIn(target: string): Promise<never> {
	const manager = await userManager();
	// Requests that run side by side share one redirect, as a second one would cancel the first
	redirect ??= manager.signinRedirect({ state: target }).finally(() => (redirect = undefined));
	await redirect;
	// The page is about to unload, so nothing after this may run anymore
	return new Promise<never>(() => {});
}

// Finishes the sign-in on the callback page and returns the page the person came from
export async function completeSignIn(): Promise<string> {
	const user = await (await userManager()).signinRedirectCallback();
	return user.state as string;
}

// Forgets the tokens but leaves the Entra session alone, which the person's other apps use too
export async function signOut() {
	const manager = await userManager();
	// A renewal that is still running would store its new tokens after this
	await navigator.locks.request(tokenLock, () => manager.removeUser());
}

// Exchanges the refresh token for one that Microsoft Graph takes, or returns nothing if the tenant doesn't let Spesr read the photos
export async function graphToken(): Promise<string | undefined> {
	const manager = await userManager();
	const { clientId, graphUrl } = await getConfig();
	const [user, tokenEndpoint] = await Promise.all([
		manager.getUser(),
		manager.metadataService.getTokenEndpoint()
	]);
	const response = await fetch(tokenEndpoint!, {
		method: 'POST',
		body: new URLSearchParams({
			grant_type: 'refresh_token',
			client_id: clientId,
			refresh_token: user!.refresh_token!,
			scope: `${graphUrl}/ProfilePhoto.Read.All`
		})
	});
	return response.ok ? (await response.json()).access_token : undefined;
}

// Returns a token that is valid for at least minSeconds, and signs in again and returns to target when Entra no longer renews it
export async function accessToken(
	minSeconds = 60,
	target = location.pathname + location.search
): Promise<string> {
	const manager = await userManager();
	let user = await manager.getUser();
	if (user && user.expires_in! < minSeconds) {
		user = await navigator.locks.request(tokenLock, async () => {
			// While this waited, another request may have renewed the token or the person signed out
			const current = await manager.getUser();
			if (!current || current.expires_in! >= minSeconds) return current;
			try {
				return await manager.signinSilent();
			} catch (error) {
				// Entra ends a browser's refresh token after 24 hours, while anything else is a failure like being offline
				if (!(error instanceof ErrorResponse)) throw error;
				return null;
			}
		});
	}
	return user ? user.access_token : signIn(target);
}
