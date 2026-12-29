<script lang="ts">
	import { cn, type WithElementRef } from '#lib/utils.ts';
	import type { HTMLAttributes } from 'svelte/elements';

	type Props = WithElementRef<HTMLAttributes<HTMLElement>> & {
		variant?: 'default' | 'secondary';
	};

	let {
		ref = $bindable(null),
		class: className,
		variant,
		children,
		...restProps
	}: Props = $props();

	const variantStyles = {
		default: 'bg-primary-fg/20 text-primary-fg dark:bg-primary-fg/10',
		secondary: 'bg-fill-muted text-fg-muted'
	};
</script>

<kbd
	bind:this={ref}
	data-slot="kbd"
	class={cn(
		"h-[18px] w-fit min-w-[18px] gap-1 rounded-xs px-1 font-sans text-[11px] font-medium [&_svg:not([class*='size-'])]:size-3 in-data-[slot=input-group]:bg-input pointer-events-none inline-flex items-center justify-center select-none",
		variant === 'default'
			? variantStyles.default
			: variant === 'secondary'
				? variantStyles.secondary
				: 'bg-fill-muted text-fg-muted in-data-[slot=tooltip-content]:bg-background/20 in-data-[slot=tooltip-content]:text-background dark:in-data-[slot=tooltip-content]:bg-background/10',
		className
	)}
	{...restProps}
>
	{@render children?.()}
</kbd>
