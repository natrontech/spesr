<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { completeSignIn } from '#lib/auth.ts';
	import CenteredMessage from '#lib/components/centered-message.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';

	let failure = $state<string>();

	onMount(async () => {
		try {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- the address of the page the sign-in started on
			await goto(await completeSignIn(), { replace: true });
		} catch (error) {
			// Entra explains itself here, for example when someone isn't assigned to Spesr
			failure = error instanceof Error ? error.message : String(error);
		}
	});
</script>

{#if failure}
	<CenteredMessage
		title="Failed to sign in"
		description="If it keeps happening, send this message to your administrator."
	>
		<p
			class="bg-fill-muted text-caption text-fg-muted w-full rounded-sm px-4 py-3 text-start wrap-anywhere"
		>
			{failure}
		</p>
		<!-- A new sign-in never starts by itself here, since it could fail the same way over and over -->
		<Button size="lg" class="w-full" href="/auth/login">Try again</Button>
	</CenteredMessage>
{:else}
	<p class="animate-shimmer text-body text-fg-muted">Signing you in…</p>
{/if}
