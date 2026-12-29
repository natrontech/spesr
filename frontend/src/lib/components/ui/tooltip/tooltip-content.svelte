<script lang="ts">
	import { Tooltip as TooltipPrimitive } from 'bits-ui';
	import { cn, documentDir } from '#lib/utils.ts';
	import TooltipPortal from './tooltip-portal.svelte';

	let {
		ref = $bindable(null),
		class: className,
		sideOffset = 6,
		side = 'top',
		dir = documentDir(),
		...restProps
	}: TooltipPrimitive.ContentProps = $props();
</script>

<TooltipPortal>
	<TooltipPrimitive.Content
		bind:ref
		data-slot="tooltip-content"
		{sideOffset}
		{side}
		{dir}
		class={cn(
			'bg-inverse text-inverse-fg inset-ring-inverse-border text-caption transition-motion z-(--z-tooltip) inline-flex w-fit max-w-60 items-center gap-1.5 rounded-sm px-2 py-1 inset-ring data-closed:opacity-0 data-closed:ease-in starting:opacity-0',
			className
		)}
		{...restProps}
	/>
</TooltipPortal>
