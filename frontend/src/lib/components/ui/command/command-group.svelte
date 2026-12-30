<script lang="ts">
	import { Command as CommandPrimitive, useId } from 'bits-ui';
	import { cn } from '#lib/utils.ts';

	let {
		ref = $bindable(null),
		class: className,
		children,
		value,
		...restProps
	}: CommandPrimitive.GroupProps = $props();
</script>

<CommandPrimitive.Group
	bind:ref
	data-slot="command-group"
	class={cn('text-fg overflow-hidden py-1', className)}
	value={value ?? `----${useId()}`}
	{...restProps}
>
	<CommandPrimitive.GroupItems {children} />
</CommandPrimitive.Group>
