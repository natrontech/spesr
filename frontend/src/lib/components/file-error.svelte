<script lang="ts">
	import type { Snippet } from 'svelte';
	import FileWarningIcon from '@lucide/svelte/icons/file-warning';

	let { title, description, children }: { title: string; description: string; children: Snippet } =
		$props();
</script>

<!-- Small enough for the low receipt area that the expense form has on phones -->
<div
	class="bg-surface flex flex-1 flex-col items-center justify-center gap-4 p-4 text-center text-balance"
>
	<span class="bg-danger-soft text-danger-fg grid size-10 place-items-center rounded-full">
		<FileWarningIcon class="size-5" />
	</span>
	<div class="flex flex-col gap-0.5">
		<p class="text-heading text-fg">{title}</p>
		<p class="text-control text-fg-muted">{description}</p>
	</div>
	{@render children()}
</div>
