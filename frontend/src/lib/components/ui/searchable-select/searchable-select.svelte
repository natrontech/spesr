<script lang="ts" module>
	export type SearchableSelectItem = {
		value: string;
		label: string;
		description?: string;
	};
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Command from '#lib/components/ui/command/index.ts';
	import * as Popover from '#lib/components/ui/popover/index.ts';
	import { filledFieldClass } from '#lib/components/ui/input/input.svelte';
	import { cn } from '#lib/utils.ts';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import PlusIcon from '@lucide/svelte/icons/plus';

	interface Props {
		items: SearchableSelectItem[];
		value: string;
		// Adds what the person searched for, for lists they may extend
		oncreate?: (label: string) => void;
		// Shown before the label of each item
		leading?: Snippet<[string]>;
		placeholder?: string;
		id?: string;
		class?: string;
		'aria-label'?: string;
	}

	let {
		items,
		value = $bindable(),
		oncreate,
		leading,
		placeholder = 'Select an option',
		id,
		class: className,
		'aria-label': ariaLabel
	}: Props = $props();

	let open = $state(false);
	let search = $state('');

	const selected = $derived(items.find((item) => item.value === value));
	const filteredItems = $derived(
		items.filter((item) =>
			[item.label, item.description].some((text) =>
				text?.toLowerCase().includes(search.toLowerCase())
			)
		)
	);

	const creatable = $derived(
		!!oncreate &&
			!!search.trim() &&
			!items.some((item) => item.label.toLowerCase() === search.trim().toLowerCase())
	);

	function select(item: SearchableSelectItem) {
		value = item.value;
		open = false;
	}
</script>

<Popover.Root bind:open onOpenChangeComplete={(isOpen) => !isOpen && (search = '')}>
	<Popover.Trigger {id} aria-label={ariaLabel}>
		{#snippet child({ props })}
			<button
				{...props}
				type="button"
				role="combobox"
				aria-expanded={open}
				class={cn(
					filledFieldClass,
					'text-control flex w-full items-center justify-between gap-1.5 rounded-sm h-(--h-md) px-3.5 text-start whitespace-nowrap',
					className
				)}
			>
				{@render leading?.(value)}
				<span class={cn('min-w-0 flex-1 truncate', !selected && 'text-fg-muted')}>
					{selected?.label ?? placeholder}
				</span>
				<ChevronDownIcon class="text-fg-muted pointer-events-none size-4 shrink-0" />
			</button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content
		class="w-72 min-w-(--bits-popover-anchor-width) gap-0 rounded-md p-0"
		align="start"
	>
		<Command.Root shouldFilter={false} class="rounded-md">
			<Command.Input placeholder="Search" bind:value={search} />
			<Command.List>
				{#if !creatable}
					<Command.Empty>
						{#if items.length}
							No results found.
						{:else if oncreate}
							Type a name to add the first one.
						{:else}
							Nothing to choose from yet.
						{/if}
					</Command.Empty>
				{/if}
				<Command.Group>
					{#each filteredItems as item (item.value)}
						<Command.Item
							value={item.value}
							data-checked={item.value === value}
							onSelect={() => select(item)}
						>
							{@render leading?.(item.value)}
							{#if item.description}
								<span class="flex min-w-0 flex-col">
									<span class="truncate">{item.label}</span>
									<span class="text-caption text-fg-muted truncate">{item.description}</span>
								</span>
							{:else}
								<span class="truncate">{item.label}</span>
							{/if}
						</Command.Item>
					{/each}
					{#if creatable}
						<Command.Item
							value="create"
							onSelect={() => {
								oncreate?.(search.trim());
								open = false;
							}}
						>
							<PlusIcon />
							<span class="truncate">Add “{search.trim()}”</span>
						</Command.Item>
					{/if}
				</Command.Group>
			</Command.List>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
