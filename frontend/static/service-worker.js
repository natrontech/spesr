// The first Spesr cached itself and its data in a service worker at this address
// This one takes its place in installed apps, clears those caches and removes itself, so nobody stays on the old app
self.addEventListener('install', () => self.skipWaiting());

self.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			for (const key of await caches.keys()) await caches.delete(key);
			await self.registration.unregister();
			for (const client of await self.clients.matchAll({ type: 'window' })) {
				await client.navigate(client.url);
			}
		})()
	);
});
