import { paraglideVitePlugin } from '@inlang/paraglide-js';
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
		// The messages script compiles the same output for the type check, so both name the same strategy
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			strategy: ['cookie', 'preferredLanguage', 'baseLocale'],
			outputStructure: 'locale-modules'
		}),
		tailwindcss()
	],
	server: {
		strictPort: true,
		proxy: { '/api': process.env.BACKEND_URL ?? 'http://localhost:8095' }
	}
});
