<script lang="ts">
	import { api, call, type Expense } from '#lib/api/index.ts';
	import FileError from '#lib/components/file-error.svelte';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import { Skeleton } from '#lib/components/ui/skeleton/index.ts';
	import UserAvatar from '#lib/components/user-avatar.svelte';
	import ReceiptPreview from '#lib/receipts/receipt-preview.svelte';
	import { formatDay, formatMoney } from '#lib/utils/format.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import { amountLabel } from './labels.ts';

	interface Props {
		expense: Expense;
		// Without these, the expense is only shown, as finance reads everybody's expenses but doesn't change them
		onedit?: () => void;
		ondeleted?: () => void;
	}

	let { expense, onedit, ondeleted }: Props = $props();

	const loadReceipt = () =>
		expense.receipt &&
		(call(
			api.GET('/api/receipts/{id}/file', {
				params: { path: { id: expense.receipt.id } },
				parseAs: 'blob'
			})
		) as Promise<unknown> as Promise<Blob>);
	let file = $derived(loadReceipt());

	const details = $derived([
		{ label: 'Date', value: formatDay(expense.date) },
		{ label: 'Expense type', value: expense.type.name },
		{ label: 'Customer', value: expense.customer.name },
		{ label: 'Person', value: expense.user.name, user: expense.user },
		{ label: 'Paid with the company card', value: expense.companyCard ? 'Yes' : 'No' },
		{ label: 'Description', value: expense.description || '–' }
	]);

	let confirming = $state(false);
	let deleting = $state(false);

	async function remove() {
		confirming = false;
		deleting = true;
		try {
			await call(api.DELETE('/api/expenses/{id}', { params: { path: { id: expense.id } } }));
			ondeleted?.();
		} catch (error) {
			showError('Failed to delete the expense', error);
		} finally {
			deleting = false;
		}
	}
</script>

<Sheet.Header>
	<Sheet.Title class="text-display-s tabular-nums">{amountLabel(expense)}</Sheet.Title>
	{#if expense.currency && expense.currency !== 'CHF'}
		<Sheet.Description class="tabular-nums">
			{formatMoney(expense.amountChf!, 'CHF')}
		</Sheet.Description>
	{/if}
</Sheet.Header>
<div class="flex min-h-0 flex-1 max-lg:flex-col max-lg:overflow-y-auto">
	<div class="w-full lg:max-w-sm lg:overflow-y-auto">
		<dl class="flex flex-col gap-4 px-6 pt-2 pb-6">
			{#each details as { label, value, user } (label)}
				<div class="flex flex-col gap-0.5">
					<dt class="text-caption text-fg-muted">{label}</dt>
					<dd class="text-body flex items-center gap-2 whitespace-pre-line">
						{#if user}<UserAvatar {user} class="size-6" />{/if}
						{value}
					</dd>
				</div>
			{/each}
			{#if !file}
				<div class="flex flex-col gap-0.5">
					<dt class="text-caption text-fg-muted">Receipt</dt>
					<dd class="text-body">No receipt</dd>
				</div>
			{/if}
		</dl>
	</div>
	{#if file}
		<div
			data-receipt
			class="flex flex-col border-t max-lg:h-[60dvh] max-lg:flex-none lg:min-h-0 lg:flex-1 lg:border-s lg:border-t-0"
		>
			{#await file}
				<Skeleton class="flex-1 rounded-none" />
			{:then file}
				<ReceiptPreview {file} />
			{:catch}
				<FileError
					title="Failed to load the receipt"
					description="Check your connection and try again."
				>
					<Button variant="outline" size="sm" onclick={() => (file = loadReceipt())}>
						Try again
					</Button>
				</FileError>
			{/await}
		</div>
	{/if}
</div>
{#if onedit}
	<Sheet.Footer>
		<Button
			variant="ghost"
			class="text-danger-fg me-auto"
			isLoading={deleting}
			onclick={() => (confirming = true)}
		>
			Delete
		</Button>
		<Button onclick={onedit}>Edit</Button>
	</Sheet.Footer>
{/if}

<AlertDialog.Root bind:open={confirming}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete this expense?</AlertDialog.Title>
			<AlertDialog.Description>
				Its receipt is deleted too. You can’t undo this.
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" onclick={remove}>Delete</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
