<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { Expense, User } from '#lib/api/index.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PageHeader from '#lib/components/page-header.svelte';
	import SearchInput from '#lib/components/search-input.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import DataTable, { type Column } from '#lib/components/ui/table/data-table.svelte';
	import UserAvatar from '#lib/components/user-avatar.svelte';
	import { formatDay, formatFrancs, formatMoney } from '#lib/utils/format.ts';
	import CreditCardIcon from '@lucide/svelte/icons/credit-card';
	import PaperclipIcon from '@lucide/svelte/icons/paperclip';
	import ReceiptTextIcon from '@lucide/svelte/icons/receipt-text';
	import SearchIcon from '@lucide/svelte/icons/search';
	import XIcon from '@lucide/svelte/icons/x';
	import type { Snippet } from 'svelte';
	import { amountLabel, dayHeading } from './labels.ts';
	import PeriodPicker from './period-picker.svelte';

	interface Props {
		title: string;
		actions: Snippet;
		expenses: Expense[];
		period: string;
		// Everybody with expenses in the list, which then names and filters the person as well
		people?: User[];
		personId?: string;
		onopen: (expense: Expense) => void;
	}

	let { title, actions: pageActions, expenses, period, people, personId, onopen }: Props = $props();

	let search = $state('');
	let searchInput: SearchInput;
	let searching = $state(false);
	const selected = $derived(people?.find(({ id }) => id === personId));

	const matches = $derived(
		expenses.filter(({ customer, type, user, description }) =>
			[customer.name, type.name, user.name, description].some((text) =>
				text.toLowerCase().includes(search.trim().toLowerCase())
			)
		)
	);
	// The phone list, which starts with the newest expenses, since thousands of them at once would freeze the page
	let shown = $state(100);
	const days = $derived(
		Object.entries(Object.groupBy(matches.toReversed().slice(0, shown), ({ date }) => date))
	);
	const total = $derived(
		formatMoney(
			matches.reduce((sum, { amountChf }) => sum + (amountChf ?? 0), 0),
			'CHF'
		)
	);

	const columns = $derived<Column<Expense>[]>([
		{ label: 'Date', value: ({ date }) => date, cell: dateCell },
		...(people
			? [{ label: 'Person', value: ({ user }: Expense) => user.name, cell: personCell }]
			: []),
		{ label: 'Customer', value: ({ customer }) => customer.name, cell: customerCell },
		{ label: 'Expense type', value: ({ type }) => type.name, cell: typeCell },
		{ label: 'Description', value: ({ description }) => description, cell: descriptionCell },
		{
			label: 'Amount',
			value: ({ amount, amountChf }) => amountChf ?? amount,
			cell: amountCell,
			class: 'text-end',
			footer: total
		}
	]);

	function filter(name: 'period' | 'person', value: string) {
		const url = new URL(page.url.href);
		if (value) url.searchParams.set(name, value);
		else url.searchParams.delete(name);
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the current page with another filter
		goto(url, { replace: true, reset: false });
	}
</script>

{#snippet dateCell({ date }: Expense)}
	<button type="button" class="rounded-xs">{formatDay(date)}</button>
{/snippet}
{#snippet person(user: Expense['user'] | User)}
	<span class="flex items-center gap-2">
		<UserAvatar {user} class="size-6" />
		{user.name}
	</span>
{/snippet}
{#snippet personCell({ user }: Expense)}{@render person(user)}{/snippet}
{#snippet customerCell({ customer }: Expense)}
	<span class="text-fg block max-w-60 truncate font-medium">{customer.name}</span>
{/snippet}
{#snippet typeCell({ type }: Expense)}{type.name}{/snippet}
{#snippet descriptionCell({ description }: Expense)}
	<span class="text-fg-muted block max-w-80 truncate">{description}</span>
{/snippet}
{#snippet amount(expense: Expense, label = amountLabel(expense))}
	<span class="flex flex-col">
		<span class="text-fg font-medium">{label}</span>
		{#if expense.amountChf && expense.currency !== 'CHF'}
			<span class="text-caption text-fg-muted">{formatMoney(expense.amountChf, 'CHF')}</span>
		{/if}
	</span>
{/snippet}
{#snippet amountCell(expense: Expense)}
	<div class="flex items-center justify-end gap-2">
		{#if expense.companyCard}
			<CreditCardIcon class="text-fg-muted size-3.5" aria-label="Paid with the company card" />
		{/if}
		{#if expense.receipt}
			<PaperclipIcon class="text-fg-muted size-3.5" aria-label="Has a receipt" />
		{/if}
		{@render amount(expense)}
	</div>
{/snippet}

<PageHeader {title}>
	{#snippet actions()}
		<Button
			variant="ghost"
			class="sm:hidden"
			aria-label={searching ? 'Close search' : 'Search'}
			onclick={() => {
				if (!searching) return searchInput.focus();
				searching = false;
				search = '';
			}}
		>
			{#if searching}<XIcon />{:else}<SearchIcon />{/if}
		</Button>
		{@render pageActions()}
	{/snippet}
</PageHeader>

<div class="flex flex-col gap-3">
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<!-- Phones keep the box focusable while it's hidden, so that a tap on the icon opens the keyboard with it -->
		<div
			class={['w-full sm:w-75', !searching && 'max-sm:sr-only']}
			onfocusin={() => (searching = true)}
		>
			<SearchInput bind:this={searchInput} label="Search expenses" bind:value={search} />
		</div>
		<PeriodPicker {period} onselect={(value) => filter('period', value)} />
		{#if people}
			<Select.Root
				type="single"
				value={personId}
				onValueChange={(value) => filter('person', value)}
			>
				<Select.Trigger variant="ghost" aria-label="Person">
					{#if selected}{@render person(selected)}{:else}Everyone{/if}
				</Select.Trigger>
				<Select.Content align="start">
					<Select.Item value="" label="Everyone" />
					{#each people as user (user.id)}
						<Select.Item value={user.id} label={user.name}>{@render person(user)}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
		{/if}
	</div>

	{#if !expenses.length}
		<EmptyState
			icon={ReceiptTextIcon}
			title="No expenses here"
			description={people
				? 'Choose another period or person.'
				: 'Add an expense or choose another period.'}
		/>
	{:else}
		<div class="max-sm:hidden">
			<DataTable {columns} rows={matches} descending onRowClick={onopen} />
		</div>
		<!-- Phones have no room for columns, so each expense takes two lines under its day, with the newest first -->
		<div class="flex flex-col gap-4 pt-2 sm:hidden">
			{#each days as [day, dayExpenses] (day)}
				<section>
					<h2 class="text-caption text-fg-muted pb-1">{dayHeading(day)}</h2>
					<ul class="-mx-4">
						{#each dayExpenses! as expense (expense.id)}
							<li>
								<button
									type="button"
									class="active:bg-fill-row-hover flex w-full items-center gap-3 px-4 py-2 text-start"
									onclick={() => onopen(expense)}
								>
									{#if people}
										<UserAvatar user={expense.user} />
										<span class="sr-only">{expense.user.name}</span>
									{/if}
									<span class="flex min-w-0 flex-1 flex-col">
										<span class="text-control truncate font-medium">
											{expense.description || expense.type.name}
										</span>
										<span class="text-caption text-fg-muted truncate">{expense.customer.name}</span>
									</span>
									<span class="text-control shrink-0 text-end tabular-nums">
										{@render amount(
											expense,
											expense.currency === 'CHF' ? formatFrancs(expense.amount) : undefined
										)}
									</span>
								</button>
							</li>
						{/each}
					</ul>
				</section>
			{:else}
				<p class="text-control text-fg-muted">No matches.</p>
			{/each}
			{#if matches.length > shown}
				<Button variant="ghost" class="self-center" onclick={() => (shown += 100)}>
					Show more
				</Button>
			{/if}
		</div>
	{/if}
</div>
