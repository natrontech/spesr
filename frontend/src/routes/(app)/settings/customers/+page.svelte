<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { api, call, type Customer } from '#lib/api/index.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import NameDialog from '#lib/components/name-dialog.svelte';
	import SearchInput from '#lib/components/search-input.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import DataTable from '#lib/components/ui/table/data-table.svelte';
	import Building2Icon from '@lucide/svelte/icons/building-2';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let search = $state('');
	// null adds a customer
	let editing = $state.raw<Customer | null>();

	const customers = $derived(
		data.customers.filter(({ name }) => name.toLowerCase().includes(search.trim().toLowerCase()))
	);

	async function save(name: string) {
		const body = { name };
		await call(
			editing
				? api.PUT('/api/customers/{id}', { params: { path: { id: editing.id } }, body })
				: api.POST('/api/customers', { body })
		);
		await refreshAll();
	}
</script>

{#snippet nameCell({ name }: Customer)}
	<button type="button" class="text-fg rounded-xs font-medium">{name}</button>
{/snippet}

<div class="flex flex-col gap-3">
	<div class="flex items-center justify-between gap-3">
		<SearchInput label="Search customers" class="min-w-0 flex-1 sm:max-w-75" bind:value={search} />
		<Button onclick={() => (editing = null)}><PlusIcon />Add customer</Button>
	</div>
	{#if data.customers.length}
		<DataTable
			columns={[{ label: 'Name', value: ({ name }) => name, cell: nameCell }]}
			rows={customers}
			onRowClick={(customer) => (editing = customer)}
		/>
	{:else}
		<EmptyState
			icon={Building2Icon}
			title="No customers yet"
			description="Add the first one, so expenses can name who they were for."
		/>
	{/if}
</div>

<NameDialog
	bind:open={() => editing !== undefined, (open) => !open && (editing = undefined)}
	title={editing ? 'Rename customer' : 'Add customer'}
	name={editing?.name}
	onsave={save}
/>
