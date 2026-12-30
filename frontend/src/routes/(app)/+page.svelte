<script lang="ts">
	import { goto, refreshAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import type { Expense } from '#lib/api/index.ts';
	import { accessToken } from '#lib/auth.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import ExpenseDetails from '#lib/expenses/expense-details.svelte';
	import ExpenseForm from '#lib/expenses/expense-form.svelte';
	import ExpenseList from '#lib/expenses/expense-list.svelte';
	import ExportDialog from '#lib/expenses/export-dialog.svelte';
	import { showError } from '#lib/utils/notifications.ts';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let exporting = $state(false);
	let sheet = $state<HTMLElement | null>(null);
	let opened = $state.raw<{ expense?: Expense; editing: boolean }>();

	// Signing in again would lose a half-filled form, so this happens before it opens, with half an hour to spare
	async function add() {
		try {
			await accessToken(30 * 60, '/?add');
			opened = { editing: true };
		} catch (error) {
			showError('Failed to sign in', error);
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

<ExpenseList
	title="Your expenses"
	expenses={data.expenses}
	period={data.period}
	onopen={(expense) => (opened = { expense, editing: false })}
>
	{#snippet actions()}
		<!-- Phones shorten both buttons so they fit beside the title -->
		<Button variant="outline" aria-label="Export" onclick={() => (exporting = true)}>
			<DownloadIcon class="sm:hidden" />
			<span class="max-sm:hidden">Export</span>
		</Button>
		<Button aria-label="Add expense" onclick={add}>
			<PlusIcon />
			<span>Add <span class="max-sm:hidden">expense</span></span>
		</Button>
	{/snippet}
</ExpenseList>

<Sheet.Root bind:open={() => !!opened, (open) => !open && (opened = undefined)}>
	<!-- A tap beside a half-filled form must not throw it away -->
	<!-- On phones the sheet is only as tall as the receipt picker until the form shows -->
	<Sheet.Content
		bind:ref={sheet}
		class="[view-transition-name:sheet] *:data-[slot=sheet-close]:[view-transition-name:close] max-sm:has-data-start:top-auto lg:has-data-receipt:[--sheet-w:1040px]"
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
				onedit={() => (opened = { expense: opened!.expense, editing: true })}
				ondeleted={close}
			/>
		{/if}
	</Sheet.Content>
</Sheet.Root>

<ExportDialog bind:open={exporting} userId={data.user.id} />
