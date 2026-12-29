<script lang="ts">
	import type { Snippet } from 'svelte';

	let { title, description, actions }: { title: string; description: string; actions?: Snippet } =
		$props();
</script>

<svelte:head>
	<title>{title} · Spesr</title>
</svelte:head>

<!-- Actions that leave the title too little room wrap under it instead of squeezing it -->
<header class="flex flex-wrap items-center gap-x-4 gap-y-2">
	<div class="flex min-h-(--h-sm) min-w-40 flex-1 items-center sm:min-h-(--h-md)">
		<h1 class="text-display-m text-fg max-sm:text-display-s wrap-anywhere">{title}</h1>
	</div>
	{#if actions}
		<!-- The primary action stays on the title row and drops to the small button size on phones -->
		<div
			class="flex shrink-0 flex-wrap items-center gap-2 max-sm:*:data-[slot=button]:h-(--h-sm) max-sm:*:data-[slot=button]:px-3"
		>
			{@render actions()}
		</div>
	{/if}
	<!-- The description takes its own full-width row, so actions beside the title never squeeze it -->
	<p class="text-body text-fg-muted basis-full">{description}</p>
</header>
