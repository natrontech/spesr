<script lang="ts">
	import { cn, type WithElementRef } from '#lib/utils.js';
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
	data-slot="sheet-header"
	class={cn('flex min-h-14 shrink-0 flex-col justify-center gap-1 ps-6 pe-14 pt-4 pb-2', className)}
	{...restProps}
>
	{@render children?.()}
</div>
