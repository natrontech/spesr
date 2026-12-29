<script lang="ts" module>
	import type { Snippet } from 'svelte';

	export type Column<T> = {
		label: string;
		// What the column sorts by
		value: (row: T) => string | number;
		cell: Snippet<[T]>;
		class?: string;
		footer?: string;
	};
</script>

<script lang="ts" generics="T extends { id: string }">
	import { Button } from '#lib/components/ui/button/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.ts';
	import { locale } from '#lib/utils/format.ts';
	import ArrowDownIcon from '@lucide/svelte/icons/arrow-down';
	import ArrowUpIcon from '@lucide/svelte/icons/arrow-up';
	import * as Table from './index.ts';

	let {
		columns,
		rows,
		descending = false,
		onRowClick
	}: {
		// Rows are sorted by the first column until the person picks another one
		columns: Column<T>[];
		rows: T[];
		descending?: boolean;
		onRowClick: (row: T) => void;
	} = $props();

	// The prop is only the initial order
	// svelte-ignore state_referenced_locally
	let sort = $state({ index: 0, descending });

	// Thousands of rows at once would freeze the page
	let shown = $state(100);

	const compare = new Intl.Collator(locale, { numeric: true }).compare;

	const sorted = $derived.by(() => {
		const { value } = columns[sort.index];
		return rows.toSorted((a, b) => {
			const [x, y] = [value(a), value(b)];
			const order =
				typeof x === 'number' && typeof y === 'number' ? x - y : compare(String(x), String(y));
			return sort.descending ? -order : order;
		});
	});

	const toggle = (index: number) =>
		(sort = { index, descending: sort.index === index && !sort.descending });
</script>

<Table.Root>
	<Table.Header>
		<Table.Row>
			{#each columns as column, index (column.label)}
				{const active = $derived(sort.index === index)}
				<Table.Head
					class={column.class}
					aria-sort={active ? (sort.descending ? 'descending' : 'ascending') : undefined}
				>
					<button
						type="button"
						class={cn(
							'hover:text-fg inline-flex items-center gap-1 transition-colors duration-(--dur-fast)',
							active && 'text-fg'
						)}
						onclick={() => toggle(index)}
					>
						{column.label}
						{#if active}
							{#if sort.descending}
								<ArrowDownIcon class="size-3" />
							{:else}
								<ArrowUpIcon class="size-3" />
							{/if}
						{/if}
					</button>
				</Table.Head>
			{/each}
		</Table.Row>
	</Table.Header>
	<Table.Body>
		{#each sorted.slice(0, shown) as row (row.id)}
			<!-- Each row holds a button for the keyboard, whose clicks end up here too -->
			<Table.Row class="cursor-pointer" onclick={() => onRowClick(row)}>
				{#each columns as column (column.label)}
					<Table.Cell class={column.class}>{@render column.cell(row)}</Table.Cell>
				{/each}
			</Table.Row>
		{/each}
	</Table.Body>
	{#if rows.length && columns.some((column) => column.footer)}
		<Table.Footer>
			<Table.Row>
				{#each columns as column (column.label)}
					<Table.Cell class={column.class}>{column.footer}</Table.Cell>
				{/each}
			</Table.Row>
		</Table.Footer>
	{/if}
</Table.Root>
{#if rows.length > shown}
	<Button variant="ghost" class="mx-auto mt-2 flex" onclick={() => (shown += 100)}>
		{m.show_more()}
	</Button>
{/if}
{#if !rows.length}
	<p class="text-control text-fg-muted flex min-h-(--row-2line) items-center border-b px-4">
		{m.no_matches()}
	</p>
{/if}
