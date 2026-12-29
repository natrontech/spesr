<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { completeSignIn } from '#lib/auth.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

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
	<EmptyState icon={TriangleAlertIcon} title={m.failed_to_sign_in()} description={failure}>
		<!-- A new sign-in never starts by itself here, since it could fail the same way over and over -->
		<Button href="/auth/login">{m.try_again()}</Button>
	</EmptyState>
{:else}
	<p class="animate-shimmer text-body text-fg-muted">{m.signing_in()}</p>
{/if}
