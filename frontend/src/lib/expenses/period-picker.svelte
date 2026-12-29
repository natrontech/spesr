<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Popover from '#lib/components/ui/popover/index.ts';
	import { ghostTriggerClass } from '#lib/components/ui/select/select-trigger.svelte';
	import { cn } from '#lib/utils.ts';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { all, periodLabel, recent, thisMonth } from './periods.ts';

	interface Props {
		period: string;
		onselect: (period: string) => void;
	}

	let { period, onselect }: Props = $props();

	let open = $state(false);
	let year = $state(thisMonth.year);

	const months = $derived(
		Array.from({ length: 12 }, (_, index) => `${year}-${String(index + 1).padStart(2, '0')}`)
	);
</script>

{#snippet choice(value: string, text = periodLabel(value), disabled = false)}
	<Button
		variant={value === period ? 'default' : 'ghost'}
		size="sm"
		aria-label={periodLabel(value)}
		aria-pressed={value === period}
		{disabled}
		onclick={() => {
			open = false;
			onselect(value);
		}}
	>
		{text}
	</Button>
{/snippet}

<Popover.Root
	bind:open
	onOpenChange={(opening) => {
		// Start at the chosen year, not at the one somebody last looked through
		if (opening) year = Number.parseInt(period) || thisMonth.year;
	}}
>
	<!-- On phones it starts a row, where its label lines up with the edge of the page -->
	<Popover.Trigger
		aria-label="Period: {periodLabel(period)}"
		class={cn('text-control flex items-center max-sm:-ms-2', ghostTriggerClass)}
	>
		{periodLabel(period)}
		<ChevronDownIcon class="text-fg-muted size-3" />
	</Popover.Trigger>
	<Popover.Content class="gap-1 p-2" align="start" aria-label="Period">
		<div class="flex items-center justify-between">
			<Button variant="ghost" size="icon-sm" aria-label="Previous year" onclick={() => year--}>
				<ChevronLeftIcon />
			</Button>
			{@render choice(String(year))}
			<Button
				variant="ghost"
				size="icon-sm"
				aria-label="Next year"
				disabled={year >= thisMonth.year}
				onclick={() => year++}
			>
				<ChevronRightIcon />
			</Button>
		</div>
		<div class="grid grid-cols-3 gap-1">
			{#each months as month (month)}
				{@render choice(month, periodLabel(month).slice(0, 3), month > thisMonth.toString())}
			{/each}
		</div>
		<div class="-mx-2 my-1 border-t"></div>
		<div class="grid grid-cols-2 gap-1">
			{@render choice(recent)}
			{@render choice(all)}
		</div>
	</Popover.Content>
</Popover.Root>
