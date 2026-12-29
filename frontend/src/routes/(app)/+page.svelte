<script lang="ts">
	import { goto, refreshAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import type { Expense } from '#lib/api/index.ts';
	import { accessToken } from '#lib/auth.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PageHeader from '#lib/components/page-header.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as InputGroup from '#lib/components/ui/input-group/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import DataTable, { type Column } from '#lib/components/ui/table/data-table.svelte';
	import ExpenseDetails from '#lib/expenses/expense-details.svelte';
	import ExpenseForm from '#lib/expenses/expense-form.svelte';
	import ExportDialog from '#lib/expenses/export-dialog.svelte';
	import { amountLabel } from '#lib/expenses/labels.ts';
	import { periods } from '#lib/expenses/periods.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatDay, formatMoney } from '#lib/utils/format.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import CreditCardIcon from '@lucide/svelte/icons/credit-card';
	import PaperclipIcon from '@lucide/svelte/icons/paperclip';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import ReceiptTextIcon from '@lucide/svelte/icons/receipt-text';
	import SearchIcon from '@lucide/svelte/icons/search';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let search = $state('');
	let exporting = $state(false);
	let sheet = $state<HTMLElement | null>(null);
	let opened = $state.raw<{ expense?: Expense; editing: boolean }>();

	const expenses = $derived(
		data.expenses.filter(({ customer, type, user, description }) =>
			[customer.name, type.name, user.name, description].some((text) =>
				text.toLowerCase().includes(search.trim().toLowerCase())
			)
		)
	);
	const total = $derived(
		formatMoney(
			expenses.reduce((sum, { amountChf }) => sum + (amountChf ?? 0), 0),
			'CHF'
		)
	);

	const columns = $derived<Column<Expense>[]>([
		{ label: m.date(), value: ({ date }) => date, cell: dateCell },
		...(data.user.finance
			? [{ label: m.person(), value: ({ user }: Expense) => user.name, cell: personCell }]
			: []),
		{ label: m.customer(), value: ({ customer }) => customer.name, cell: customerCell },
		{ label: m.expense_type(), value: ({ type }) => type.name, cell: typeCell },
		{ label: m.description(), value: ({ description }) => description, cell: descriptionCell },
		{
			label: m.amount(),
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

	// Signing in again would lose a half-filled form, so this happens before it opens, with half an hour to spare
	async function add() {
		try {
			await accessToken(30 * 60, '/?add');
			opened = { editing: true };
		} catch (error) {
			showError(m.failed_to_sign_in(), error);
		}
	}

	onMount(() => {
		if (!page.url.searchParams.has('add')) return;
		opened = { editing: true };
		goto(resolve('/(app)'), { replace: true });
	});

	async function close() {
		opened = undefined;
		await refreshAll();
	}
</script>

{#snippet dateCell({ date }: Expense)}
	<button type="button" class="rounded-xs">{formatDay(date)}</button>
{/snippet}
{#snippet personCell({ user }: Expense)}{user.name}{/snippet}
{#snippet customerCell({ customer }: Expense)}
	<span class="text-fg block max-w-60 truncate font-medium">{customer.name}</span>
{/snippet}
{#snippet typeCell({ type }: Expense)}{type.name}{/snippet}
{#snippet descriptionCell({ description }: Expense)}
	<span class="text-fg-muted block max-w-80 truncate">{description}</span>
{/snippet}
{#snippet marks({ companyCard, receipt }: Expense)}
	{#if companyCard}
		<CreditCardIcon class="text-fg-muted size-3.5" aria-label={m.paid_with_the_company_card()} />
	{/if}
	{#if receipt}
		<PaperclipIcon class="text-fg-muted size-3.5" aria-label={m.has_a_receipt()} />
	{/if}
{/snippet}
{#snippet amountCell(expense: Expense)}
	<div class="flex items-center justify-end gap-2">
		{@render marks(expense)}
		<div class="flex flex-col">
			<span class="text-fg font-medium">{amountLabel(expense)}</span>
			{#if expense.amountChf && expense.currency !== 'CHF'}
				<span class="text-caption text-fg-muted">{formatMoney(expense.amountChf, 'CHF')}</span>
			{/if}
		</div>
	</div>
{/snippet}

<PageHeader
	title={m.expenses()}
	description={data.user.finance ? m.everybodys_expenses() : m.your_expenses()}
>
	{#snippet actions()}
		<Button variant="outline" onclick={() => (exporting = true)}>{m.export()}</Button>
		<Button shortcut="N" onclick={add}><PlusIcon />{m.add_expense()}</Button>
	{/snippet}
</PageHeader>

<div class="flex flex-col gap-3">
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<InputGroup.Root class="w-full sm:w-75">
			<InputGroup.Input
				type="search"
				placeholder={m.search_expenses()}
				aria-label={m.search_expenses()}
				bind:value={search}
			/>
			<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
		</InputGroup.Root>
		<Select.Root
			type="single"
			value={data.period}
			onValueChange={(period) => filter('period', period)}
		>
			<Select.Trigger variant="ghost" aria-label={m.period()}>
				{periods.find(({ value }) => value === data.period)?.label}
			</Select.Trigger>
			<Select.Content align="start">
				{#each periods as { value, label } (value)}
					<Select.Item {value} {label} />
				{/each}
			</Select.Content>
		</Select.Root>
		{#if data.user.finance}
			<Select.Root
				type="single"
				value={data.personId}
				onValueChange={(person) => filter('person', person)}
			>
				<Select.Trigger variant="ghost" aria-label={m.person()}>
					{data.people.find(({ id }) => id === data.personId)?.name ?? m.everyone()}
				</Select.Trigger>
				<Select.Content align="start">
					<Select.Item value="" label={m.everyone()} />
					{#each data.people as { id, name } (id)}
						<Select.Item value={id} label={name} />
					{/each}
				</Select.Content>
			</Select.Root>
		{/if}
		<span class="text-control ms-auto font-medium tabular-nums sm:hidden">{total}</span>
	</div>

	{#if !data.expenses.length}
		<EmptyState
			icon={ReceiptTextIcon}
			title={m.no_expenses_here()}
			description={m.add_one_or_pick_another_period()}
		/>
	{:else}
		<div class="max-sm:hidden">
			<DataTable
				{columns}
				rows={expenses}
				descending
				onRowClick={(expense) => (opened = { expense, editing: false })}
			/>
		</div>
		<!-- Phones have no room for columns, so each expense takes two lines, with the newest first -->
		<ul class="-mx-4 divide-y border-y sm:hidden">
			{#each expenses.toReversed() as expense (expense.id)}
				<li>
					<button
						type="button"
						class="active:bg-fill-row-hover flex w-full items-center gap-3 px-4 py-3 text-start"
						onclick={() => (opened = { expense, editing: false })}
					>
						<span class="flex min-w-0 flex-1 flex-col">
							<span class="text-control truncate font-medium">
								{expense.description || expense.type.name}
							</span>
							<span class="text-caption text-fg-muted truncate">
								{formatDay(expense.date)} · {expense.customer.name}
								{#if data.user.finance}· {expense.user.name}{/if}
							</span>
						</span>
						<span class="text-control shrink-0 text-end tabular-nums">
							{@render amountCell(expense)}
						</span>
					</button>
				</li>
			{:else}
				<li class="text-control text-fg-muted px-4 py-3">{m.no_matches()}</li>
			{/each}
		</ul>
	{/if}
</div>

<Sheet.Root bind:open={() => !!opened, (open) => !open && (opened = undefined)}>
	<!-- A tap beside a half-filled form must not throw it away -->
	<Sheet.Content
		bind:ref={sheet}
		class="lg:has-data-receipt:[--sheet-w:1040px]"
		interactOutsideBehavior={opened?.editing ? 'ignore' : 'close'}
		onOpenAutoFocus={(event) => {
			// The first button of the details deletes the expense, and nobody should press that by accident
			event.preventDefault();
			sheet?.focus();
		}}
	>
		{#if opened?.editing}
			<ExpenseForm
				expense={opened.expense}
				customers={data.customers}
				types={data.types}
				readsReceipts={data.readsReceipts}
				onsaved={close}
			/>
		{:else if opened?.expense}
			<ExpenseDetails
				expense={opened.expense}
				editable={opened.expense.user.id === data.user.id}
				onedit={() => (opened = { expense: opened!.expense, editing: true })}
				ondeleted={close}
			/>
		{/if}
	</Sheet.Content>
</Sheet.Root>

<ExportDialog bind:open={exporting} people={data.people} />
