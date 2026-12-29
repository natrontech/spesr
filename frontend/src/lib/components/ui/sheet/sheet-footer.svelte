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
	data-slot="sheet-footer"
	class={cn(
		'mt-auto flex min-h-14 shrink-0 items-center justify-end gap-2 border-t px-6 pt-2.5 pb-[calc(--spacing(2.5)+env(safe-area-inset-bottom))]',
		className
	)}
	{...restProps}
>
	{@render children?.()}
</div>
