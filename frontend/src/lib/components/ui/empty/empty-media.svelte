<script lang="ts">
	import { cn, type WithElementRef } from '#lib/utils.ts';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();

	const card = 'bg-surface-raised absolute inset-0 rounded-md border';
</script>

<!-- Two cards fan out behind the icon tile, a hint of the items that will fill the empty list -->
<div
	bind:this={ref}
	data-slot="empty-icon"
	class={cn('relative mb-4 size-12 shrink-0', className)}
	{...restProps}
>
	<span class={cn(card, 'translate-x-[-16px] translate-y-1.5 -rotate-12')}></span>
	<span class={cn(card, 'translate-x-[16px] translate-y-1.5 rotate-12')}></span>
	<span
		class={cn(
			card,
			"text-fg shadow-xs grid place-items-center [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-5"
		)}
	>
		{@render children?.()}
	</span>
</div>
