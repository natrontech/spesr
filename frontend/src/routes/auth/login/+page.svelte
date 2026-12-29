<script lang="ts">
	import { signIn } from '#lib/auth.ts';
	import Logo from '#lib/components/logo.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showError } from '#lib/utils/notifications.ts';

	let leaving = $state(false);

	async function start() {
		leaving = true;
		try {
			await signIn('/');
		} catch (error) {
			leaving = false;
			showError(m.failed_to_sign_in(), error);
		}
	}
</script>

<svelte:head>
	<title>{m.sign_in()} · Spesr</title>
</svelte:head>

<div class="flex w-full flex-col items-center gap-8 text-center">
	<div class="flex flex-col items-center gap-6">
		<Logo class="size-16" />
		<div class="flex flex-col gap-1.5">
			<h1 class="text-display-m text-fg">Spesr</h1>
			<p class="text-body text-fg-muted">{m.sign_in_with_your_microsoft_account()}</p>
		</div>
	</div>
	<Button size="lg" class="w-full" isLoading={leaving} onclick={start}>
		<svg viewBox="0 0 21 21" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
			<path fill="#f35325" d="M1 1h9v9H1z" />
			<path fill="#81bc06" d="M11 1h9v9h-9z" />
			<path fill="#05a6f0" d="M1 11h9v9H1z" />
			<path fill="#ffba08" d="M11 11h9v9h-9z" />
		</svg>
		{m.sign_in_with_microsoft()}
	</Button>
</div>
