import { getConfig } from '#lib/api/config.ts';
import { graphToken } from '#lib/auth.ts';

const pictures = new Map<string, Promise<string | undefined>>();
let token: ReturnType<typeof graphToken> | undefined;

async function load(objectId: string) {
	// A list asks for many pictures at once, and they share one token
	token ??= graphToken().finally(() => (token = undefined));
	const [accessToken, { graphUrl }] = await Promise.all([token, getConfig()]);
	if (!accessToken) return;

	// The size stays sharp for the largest avatar on phones and is one of the few that Graph offers
	const response = await fetch(`${graphUrl}/v1.0/users/${objectId}/photos/96x96/$value`, {
		headers: { Authorization: `Bearer ${accessToken}` }
	});
	return response.ok ? URL.createObjectURL(await response.blob()) : undefined;
}

// Returns the URL of a person's photo in Entra, or nothing if there is none, and loads each only once per visit
export function profilePicture(objectId: string): Promise<string | undefined> {
	let picture = pictures.get(objectId);
	if (!picture) {
		picture = load(objectId).catch((error) => {
			console.warn('Failed to load a profile picture', error);
			return undefined;
		});
		pictures.set(objectId, picture);
	}
	return picture;
}
