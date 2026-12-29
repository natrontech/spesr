<script lang="ts">
	import { cn } from '#lib/utils.ts';
	import { Command as CommandPrimitive } from 'bits-ui';

	let {
		ref = $bindable(null),
		value = $bindable(''),
		class: className,
		...restProps
	}: CommandPrimitive.RootProps = $props();
</script>

<!-- Inside a popover the list mounts before it is positioned, so scrolling the first item into view would scroll the page -->
<CommandPrimitive.Root
	bind:value
	bind:ref
	disableInitialScroll
	data-slot="command"
	class={cn('text-fg flex size-full flex-col overflow-hidden p-1', className)}
	{...restProps}
/>
