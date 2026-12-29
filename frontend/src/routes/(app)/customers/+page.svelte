<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { api, call, type Customer } from '#lib/api/index.ts';
	import NameDialog from '#lib/components/name-dialog.svelte';
	import PageHeader from '#lib/components/page-header.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as InputGroup from '#lib/components/ui/input-group/index.ts';
	import DataTable from '#lib/components/ui/table/data-table.svelte';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import SearchIcon from '@lucide/svelte/icons/search';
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

<PageHeader
	title="Customers"
	description="The customers your expenses are for. Everybody can add and rename them."
>
	{#snippet actions()}
		<Button shortcut="N" onclick={() => (editing = null)}><PlusIcon />Add customer</Button>
	{/snippet}
</PageHeader>

<div class="flex flex-col gap-3">
	<InputGroup.Root class="w-full sm:w-75">
		<InputGroup.Input
			type="search"
			placeholder="Search customers"
			aria-label="Search customers"
			bind:value={search}
		/>
		<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
	</InputGroup.Root>
	<DataTable
		columns={[{ label: 'Name', value: ({ name }) => name, cell: nameCell }]}
		rows={customers}
		onRowClick={(customer) => (editing = customer)}
	/>
</div>

<NameDialog
	bind:open={() => editing !== undefined, (open) => !open && (editing = undefined)}
	title={editing ? 'Rename customer' : 'Add customer'}
	name={editing?.name}
	onsave={save}
/>
