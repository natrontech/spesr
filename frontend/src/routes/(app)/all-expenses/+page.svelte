<script lang="ts">
	import type { Expense } from '#lib/api/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import ExpenseDetails from '#lib/expenses/expense-details.svelte';
	import ExpenseList from '#lib/expenses/expense-list.svelte';
	import ExportDialog from '#lib/expenses/export-dialog.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let exporting = $state(false);
	let opened = $state.raw<Expense>();
</script>

<ExpenseList
	title="All expenses"
	expenses={data.expenses}
	period={data.period}
	people={data.people}
	personId={data.personId}
	onopen={(expense) => (opened = expense)}
>
	{#snippet actions()}
		<Button onclick={() => (exporting = true)}>Export</Button>
	{/snippet}
</ExpenseList>

<Sheet.Root bind:open={() => !!opened, (open) => !open && (opened = undefined)}>
	<Sheet.Content class="lg:has-data-receipt:[--sheet-w:1040px]">
		{#if opened}
			<ExpenseDetails expense={opened} />
		{/if}
	</Sheet.Content>
</Sheet.Root>

<ExportDialog bind:open={exporting} userId={data.personId} people={data.people} />
