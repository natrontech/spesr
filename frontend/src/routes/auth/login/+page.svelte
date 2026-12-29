<script lang="ts">
	import { signIn } from '#lib/auth.ts';
	import CenteredMessage from '#lib/components/centered-message.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { showError } from '#lib/utils/notifications.ts';

	let leaving = $state(false);

	async function start() {
		leaving = true;
		try {
			await signIn('/');
		} catch (error) {
			leaving = false;
			showError('Failed to sign in', error);
		}
	}
</script>

<svelte:head>
	<title>Sign in · Spesr</title>
</svelte:head>

<CenteredMessage title="Spesr" description="Sign in with your Microsoft account to continue">
	<Button size="lg" class="w-full" isLoading={leaving} onclick={start}>
		<svg viewBox="0 0 21 21" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
			<path fill="#f35325" d="M1 1h9v9H1z" />
			<path fill="#81bc06" d="M11 1h9v9h-9z" />
			<path fill="#05a6f0" d="M1 11h9v9H1z" />
			<path fill="#ffba08" d="M11 11h9v9h-9z" />
		</svg>
		Sign in with Microsoft
	</Button>
</CenteredMessage>
