<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { api, call, type ExpenseType } from '#lib/api/index.ts';
	import NameDialog from '#lib/components/name-dialog.svelte';
	import PageHeader from '#lib/components/page-header.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import DataTable from '#lib/components/ui/table/data-table.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const units = { CHF: m.money(), km: m.kilometres() };

	// null adds a type
	let editing = $state.raw<ExpenseType | null>();
	let unit = $derived(editing?.unit ?? 'CHF');

	async function save(name: string) {
		const body = { name, unit };
		await call(
			editing
				? api.PUT('/api/expense-types/{id}', { params: { path: { id: editing.id } }, body })
				: api.POST('/api/expense-types', { body })
		);
		await refreshAll();
	}
</script>

{#snippet nameCell({ name }: ExpenseType)}
	<button type="button" class="text-fg rounded-xs font-medium">{name}</button>
{/snippet}
{#snippet unitCell({ unit }: ExpenseType)}{units[unit]}{/snippet}

<PageHeader title={m.expense_types()} description={m.what_people_choose_from()}>
	{#snippet actions()}
		<Button shortcut="N" onclick={() => (editing = null)}>
			<PlusIcon />{m.add_expense_type()}
		</Button>
	{/snippet}
</PageHeader>

<DataTable
	columns={[
		{ label: m.name(), value: ({ name }) => name, cell: nameCell },
		{ label: m.counted_in(), value: ({ unit }) => units[unit], cell: unitCell }
	]}
	rows={data.types}
	onRowClick={(type) => (editing = type)}
/>

<NameDialog
	bind:open={() => editing !== undefined, (open) => !open && (editing = undefined)}
	title={editing ? m.edit_expense_type() : m.add_expense_type()}
	name={editing?.name}
	onsave={save}
>
	<Field.Field>
		<Field.Label for="unit">{m.counted_in()}</Field.Label>
		<Select.Root type="single" bind:value={unit}>
			<Select.Trigger id="unit" class="w-full">{units[unit]}</Select.Trigger>
			<Select.Content>
				{#each Object.entries(units) as [value, label] (value)}
					<Select.Item {value} {label} />
				{/each}
			</Select.Content>
		</Select.Root>
		<Field.Description>{m.the_unit_is_fixed_once_used()}</Field.Description>
	</Field.Field>
</NameDialog>
