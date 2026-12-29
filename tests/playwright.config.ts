import { defineConfig, devices } from '@playwright/test';
import { appUrl, mockUrl } from './utils.ts';

// Runs the built app, which the backend serves with its real Content Security Policy, on a database of its own
export default defineConfig({
	testDir: './specs',
	globalSetup: './setup.ts',
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 1 : 0,
	fullyParallel: true,
	timeout: 20_000,
	reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
	use: { baseURL: appUrl, actionTimeout: 5000, locale: 'en-GB', trace: 'retain-on-failure' },
	webServer: {
		command: 'DATA_DIR="$(mktemp -d)" ../dev/backend.sh',
		env: { PORT: new URL(appUrl).port, MOCK_PORT: new URL(mockUrl).port },
		url: `${appUrl}/health`,
		timeout: 120_000
	},
	projects: [
		{ name: 'desktop', use: devices['Desktop Chrome'] },
		{ name: 'phone', use: devices['iPhone 15'] }
	]
});
