<script lang="ts">
	import { page } from '$app/state';
	import EmptyState from '#lib/components/empty-state.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import FileQuestionIcon from '@lucide/svelte/icons/file-question-mark';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
</script>

<div class="grid min-h-dvh place-items-center p-6">
	{#if page.status === 404}
		<EmptyState
			icon={FileQuestionIcon}
			title={m.page_not_found()}
			description={m.this_page_doesnt_exist()}
		>
			<Button href="/">{m.go_to_expenses()}</Button>
		</EmptyState>
	{:else}
		<EmptyState
			icon={TriangleAlertIcon}
			title={m.spesr_couldnt_load()}
			description={m.check_your_connection()}
		>
			<Button onclick={() => location.reload()}>{m.try_again()}</Button>
		</EmptyState>
	{/if}
</div>
