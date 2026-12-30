<script lang="ts">
	import { cn, type WithElementRef } from '#lib/utils.ts';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="empty"
	class={cn(
		'bg-surface flex w-full min-w-0 flex-col items-center gap-5 rounded-lg border px-6 py-14 text-center text-balance sm:py-16',
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
