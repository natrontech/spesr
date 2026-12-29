import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		sveltekit({
			preprocess: vitePreprocess(),
			compilerOptions: { runes: true },
			// A static app that the Go backend embeds and serves, with index.html for every page
			adapter: adapter({
				pages: '../backend/frontend/dist',
				fallback: 'index.html',
				precompress: true
			}),
			// The backend's header holds the rest of the policy, as only SvelteKit knows the hash of its inline start script
			csp: { mode: 'hash', directives: { 'script-src': ['self'] } }
		}),
		tailwindcss()
	],
	server: {
		strictPort: true,
		proxy: { '/api': process.env.BACKEND_URL ?? 'http://localhost:8095' }
	}
});
