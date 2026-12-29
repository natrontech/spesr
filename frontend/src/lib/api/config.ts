import type { components } from './schema';

type ClientConfig = components['schemas']['ClientConfig'];

let config: ClientConfig | undefined;

// The backend names the Entra app to sign in with, so none of its IDs are part of the build
export async function getConfig(): Promise<ClientConfig> {
	if (!config) {
		const response = await fetch('/api/config');
		if (!response.ok) throw new Error(`The configuration answered ${response.status}`);
		config = (await response.json()) as ClientConfig;
	}
	return config;
}
