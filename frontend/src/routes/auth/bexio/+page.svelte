<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { completeBexioConnection } from '#lib/bexio.ts';
	import CenteredMessage from '#lib/components/centered-message.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';

	const settings = resolve('/(app)/settings/customers');
	let failure = $state<string>();

	onMount(async () => {
		try {
			await completeBexioConnection();
			await goto(settings, { replace: true });
		} catch (error) {
			failure = error instanceof Error ? error.message : String(error);
		}
	});
</script>

{#if failure}
	<CenteredMessage title="Failed to connect bexio" description={failure}>
		<Button size="lg" class="w-full" href={settings}>Back to the customers</Button>
	</CenteredMessage>
{:else}
	<p class="animate-shimmer text-body text-fg-muted">Syncing the customers from bexio…</p>
{/if}
