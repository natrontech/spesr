<script lang="ts" module>
	import { m } from '#lib/paraglide/messages.js';
</script>

<script lang="ts">
	import { Dialog as SheetPrimitive } from 'bits-ui';
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { cn, type WithoutChildrenOrChild } from '#lib/utils.ts';
	import SheetOverlay from './sheet-overlay.svelte';
	import SheetPortal from './sheet-portal.svelte';
	import type { Snippet } from 'svelte';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithoutChildrenOrChild<SheetPrimitive.ContentProps> & {
		children: Snippet;
	} = $props();
</script>

<SheetPortal>
	<SheetOverlay />
	<SheetPrimitive.Content
		bind:ref
		data-slot="sheet-content"
		class={cn(
			'bg-surface-raised text-fg text-control shadow-overlay transition-motion fixed z-(--z-overlay) flex flex-col overflow-hidden border outline-none [--table-surface:var(--surface-raised)]',
			'inset-x-0 top-2 bottom-0 rounded-t-lg duration-(--dur-slow) data-closed:translate-y-full data-closed:duration-(--dur-base) data-closed:ease-in starting:[translate:0_100%]',
			'sm:inset-y-2 sm:start-auto sm:end-2 sm:w-[min(var(--sheet-w),calc(100%-48px))] sm:max-w-none sm:rounded-lg sm:data-closed:translate-x-(--slide) sm:data-closed:translate-y-0 sm:data-closed:opacity-0 sm:starting:[translate:var(--slide)_0] sm:starting:opacity-0',
			className
		)}
		{...restProps}
	>
		{@render children?.()}
		<SheetPrimitive.Close data-slot="sheet-close">
			{#snippet child({ props })}
				<Button variant="outline" class="absolute top-4 end-4" size="icon-xs" {...props}>
					<XIcon />
					<span class="sr-only">{m.close()}</span>
				</Button>
			{/snippet}
		</SheetPrimitive.Close>
	</SheetPrimitive.Content>
</SheetPortal>
