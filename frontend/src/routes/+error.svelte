<script lang="ts">
	import { page } from '$app/state';
	import EmptyState from '#lib/components/empty-state.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import FileQuestionIcon from '@lucide/svelte/icons/file-question-mark';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
</script>

<div class="grid min-h-dvh place-items-center p-6">
	{#if page.status === 404}
		<EmptyState
			icon={FileQuestionIcon}
			title="Page not found"
			description="This page doesn’t exist or has moved."
		>
			<Button href="/">Go to expenses</Button>
		</EmptyState>
	{:else}
		<EmptyState
			icon={TriangleAlertIcon}
			title="Spesr couldn’t load"
			description="Check your connection and try again."
		>
			<Button onclick={() => location.reload()}>Try again</Button>
		</EmptyState>
	{/if}
</div>
