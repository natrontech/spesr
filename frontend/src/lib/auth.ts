import { ErrorResponse, UserManager, WebStorageStateStore } from 'oidc-client-ts';
import { getConfig } from '#lib/api/config.ts';

let manager: UserManager | undefined;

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
	await (await userManager()).signinRedirect({ state: target });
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
