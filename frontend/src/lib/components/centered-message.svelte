<script lang="ts">
	import type { Snippet } from 'svelte';
	import Logo from './logo.svelte';

	let { title, description, children }: { title: string; description: string; children: Snippet } =
		$props();
</script>

<!-- Everything outside the app shell looks like this, from the sign-in to the pages that say what went wrong -->
<div class="flex w-full flex-col items-center gap-8 text-center">
	<div class="flex flex-col items-center gap-6">
		<Logo class="size-16" />
		<div class="flex flex-col gap-1.5 text-balance">
			<h1 class="text-display-m text-fg">{title}</h1>
			<p class="text-body text-fg-muted">{description}</p>
		</div>
	</div>
	{@render children()}
</div>
