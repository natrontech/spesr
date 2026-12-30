<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { api, call, type ListedExpenseType } from '#lib/api/index.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import NameDialog from '#lib/components/name-dialog.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import * as Select from '#lib/components/ui/select/index.ts';
	import DataTable from '#lib/components/ui/table/data-table.svelte';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import TagIcon from '@lucide/svelte/icons/tag';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const units = { CHF: 'Money', km: 'Kilometres' };

	let open = $state(false);
	// Closing leaves these as they are, since the dialog still shows them while it fades out
	let editing = $state.raw<ListedExpenseType>();
	let name = $state('');
	let unit = $state<ListedExpenseType['unit']>('CHF');

	// Without a type, the dialog adds one
	function openDialog(type?: ListedExpenseType) {
		editing = type;
		name = type?.name ?? '';
		unit = type?.unit ?? 'CHF';
		open = true;
	}

	async function save() {
		const body = { name: name.trim(), unit };
		await call(
			editing
				? api.PUT('/api/expense-types/{id}', { params: { path: { id: editing.id } }, body })
				: api.POST('/api/expense-types', { body })
		);
		await refreshAll();
	}

	async function remove(moveTo?: string) {
		await call(
			api.DELETE('/api/expense-types/{id}', {
				params: { path: { id: editing!.id }, query: { moveTo } }
			})
		);
		await refreshAll();
		open = false;
	}
</script>

{#snippet nameCell({ name }: ListedExpenseType)}
	<button type="button" class="text-fg rounded-xs font-medium">{name}</button>
{/snippet}
{#snippet unitCell({ unit }: ListedExpenseType)}{units[unit]}{/snippet}

<div class="flex flex-col gap-3">
	<Button class="self-end" onclick={() => openDialog()}>
		<PlusIcon />Add expense type
	</Button>
	{#if data.types.length}
		<DataTable
			columns={[
				{ label: 'Name', value: ({ name }) => name, cell: nameCell },
				{ label: 'Counted in', value: ({ unit }) => units[unit], cell: unitCell }
			]}
			rows={data.types}
			onRowClick={openDialog}
		/>
	{:else}
		<EmptyState
			icon={TagIcon}
			title="No expense types yet"
			description="Add the first one, since every expense needs a type."
		/>
	{/if}
</div>

<NameDialog
	bind:open
	title={editing ? 'Edit expense type' : 'Add expense type'}
	bind:name
	onsave={save}
	deletion={editing
		? {
				noun: 'expense type',
				used: editing.used,
				// Amounts are in the unit of their type, so they only fit one with the same
				replacements: data.types.filter(
					({ id, unit }) => id !== editing?.id && unit === editing?.unit
				),
				ondelete: remove
			}
		: undefined}
>
	<Field.Field>
		<Field.Label for="unit">Counted in</Field.Label>
		<Select.Root type="single" bind:value={unit}>
			<Select.Trigger id="unit" class="w-full">{units[unit]}</Select.Trigger>
			<Select.Content>
				{#each Object.entries(units) as [value, label] (value)}
					<Select.Item {value} {label} />
				{/each}
			</Select.Content>
		</Select.Root>
		<Field.Description>
			The unit can’t change anymore once an expense uses this type.
		</Field.Description>
	</Field.Field>
</NameDialog>
