<script lang="ts">
	import { ScrollArea } from '#lib/components/ui/scroll-area/index.js';
	import { cn, type WithElementRef } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<ScrollArea data-slot="sheet-body" class="min-h-0 flex-1">
	<div bind:this={ref} class={cn('flex flex-col gap-6 px-6 pt-2 pb-6', className)} {...restProps}>
		{@render children?.()}
	</div>
</ScrollArea>
