<script lang="ts">
	import type { Snippet } from 'svelte';
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';

	let { children }: { children: Snippet } = $props();
</script>

<div
	role="alert"
	data-slot="field-error"
	class="text-caption text-danger-fg flex items-start gap-1"
>
	<CircleAlertIcon class="mt-[3px] size-3 shrink-0" />
	{@render children()}
</div>
