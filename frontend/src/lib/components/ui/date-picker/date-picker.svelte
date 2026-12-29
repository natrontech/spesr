<script lang="ts">
	import { Calendar } from '#lib/components/ui/calendar/index.ts';
	import * as Popover from '#lib/components/ui/popover/index.ts';
	import { filledFieldClass } from '#lib/components/ui/input/input.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.ts';
	import { formatDay } from '#lib/utils/format.ts';
	import { parseDate } from '@internationalized/date';
	import CalendarIcon from '@lucide/svelte/icons/calendar';

	interface Props {
		/** Selected day as `yyyy-mm-dd`, empty when none. */
		value: string;
		id?: string;
	}

	let { value = $bindable(), id }: Props = $props();

	let open = $state(false);
</script>

<Popover.Root bind:open>
	<Popover.Trigger
		{id}
		class={cn(
			filledFieldClass,
			'text-body inline-flex h-(--h-md) w-full items-center gap-2 rounded-sm px-3.5 text-start [&_svg]:size-4 [&_svg]:text-fg-muted',
			!value && 'text-fg-muted'
		)}
	>
		<CalendarIcon />
		{value ? formatDay(value) : m.pick_a_date()}
	</Popover.Trigger>
	<Popover.Content class="w-auto overflow-hidden p-0" align="start">
		<Calendar
			type="single"
			value={value ? parseDate(value) : undefined}
			captionLayout="dropdown"
			preventDeselect
			onValueChange={(next) => {
				value = next!.toString();
				open = false;
			}}
		/>
	</Popover.Content>
</Popover.Root>
