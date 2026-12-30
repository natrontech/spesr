<script lang="ts">
	import { page } from '$app/state';
	import CenteredMessage from '#lib/components/centered-message.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
</script>

<main class="mx-auto flex min-h-dvh w-full max-w-sm flex-col items-center justify-center p-6">
	{#if page.status === 404}
		<CenteredMessage title="Page not found" description="This page doesn’t exist or has moved.">
			<Button size="lg" class="w-full" href="/">Go to expenses</Button>
		</CenteredMessage>
	{:else}
		<CenteredMessage title="Spesr couldn’t load" description="Check your connection and try again.">
			<Button size="lg" class="w-full" onclick={() => location.reload()}>Try again</Button>
		</CenteredMessage>
	{/if}
</main>
