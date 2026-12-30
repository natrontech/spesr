<script lang="ts">
	import { refreshAll } from '$app/navigation';
	import { api, call, type ListedCustomer } from '#lib/api/index.ts';
	import { connectBexio } from '#lib/bexio.ts';
	import BexioLogo from '#lib/components/bexio-logo.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import NameDialog from '#lib/components/name-dialog.svelte';
	import SearchInput from '#lib/components/search-input.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.ts';
	import DataTable from '#lib/components/ui/table/data-table.svelte';
	import { locale } from '#lib/utils/format.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import Building2Icon from '@lucide/svelte/icons/building-2';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let search = $state('');
	let open = $state(false);
	// Closing leaves these as they are, since the dialog still shows them while it fades out
	let editing = $state.raw<ListedCustomer>();
	let name = $state('');
	// The customer whose bexio badge blinks
	let blinking = $state<string>();

	const customers = $derived(
		data.customers.filter(({ name }) => name.toLowerCase().includes(search.trim().toLowerCase()))
	);

	// Syncs run every 24 hours, and a failed one gets another try within the hour
	const syncOverdue = $derived(
		!!data.bexio?.syncedAt && Date.now() - Date.parse(data.bexio.syncedAt) > 26 * 60 * 60 * 1000
	);

	// Phones only show the icons, which leaves the room to the search
	const phoneIcon = 'max-sm:w-(--h-md) max-sm:px-0';

	const connect = () =>
		connectBexio().catch((error) => showError('Failed to connect bexio', error));

	// Without a customer, the dialog adds one
	function openDialog(customer?: ListedCustomer) {
		editing = customer;
		name = customer?.name ?? '';
		open = true;
	}

	async function save() {
		const body = { name: name.trim() };
		await call(
			editing
				? api.PUT('/api/customers/{id}', { params: { path: { id: editing.id } }, body })
				: api.POST('/api/customers', { body })
		);
		await refreshAll();
	}

	async function remove(moveTo?: string) {
		await call(
			api.DELETE('/api/customers/{id}', {
				params: { path: { id: editing!.id }, query: { moveTo } }
			})
		);
		await refreshAll();
		open = false;
	}
</script>

{#snippet nameCell({ id, name, fromBexio }: ListedCustomer)}
	{#if fromBexio}
		<span class="text-fg font-medium">{name}</span>
		<span
			class={[
				'text-caption ms-2 rounded-xs bg-[#0d407e] text-[#81dd01] px-1.5 py-0.5',
				blinking === id && 'animate-[pulse_700ms_ease-in-out_2]'
			]}
			onanimationend={() => (blinking = undefined)}
		>
			bexio
		</span>
	{:else}
		<button type="button" class="text-fg rounded-xs font-medium">{name}</button>
	{/if}
{/snippet}

<div class="flex flex-col gap-3">
	<div class="flex items-center gap-3">
		<SearchInput
			label="Search customers"
			class="me-auto min-w-0 flex-1 sm:max-w-75"
			bind:value={search}
		/>
		{#if data.bexio?.enabled && data.bexio.syncedAt}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button {...props} variant="secondary" class={phoneIcon}>
							<span class="relative">
								<BexioLogo class="size-5" />
								<span
									class={[
										'ring-surface absolute -end-1 -bottom-1 size-2 rounded-full ring-2',
										syncOverdue ? 'bg-warning-solid' : 'bg-success-solid'
									]}
								></span>
							</span>
							<span class="max-sm:sr-only">bexio</span>
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					<p class="text-caption text-fg-muted px-2.5 py-2 whitespace-nowrap max-sm:px-4">
						{syncOverdue ? 'Sync overdue, last on' : 'Last synced on'}
						{new Date(data.bexio.syncedAt).toLocaleString(locale, {
							dateStyle: 'medium',
							timeStyle: 'short'
						})}
					</p>
					<DropdownMenu.Item onclick={connect}>Reconnect</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{:else if data.bexio?.enabled}
			<Button variant="secondary" class={phoneIcon} onclick={connect}>
				<BexioLogo class="size-5" />
				<span class="max-sm:sr-only">Connect bexio</span>
			</Button>
		{/if}
		<Button class={phoneIcon} onclick={() => openDialog()}>
			<PlusIcon />
			<span class="max-sm:sr-only">Add customer</span>
		</Button>
	</div>
	{#if data.customers.length}
		<DataTable
			columns={[{ label: 'Name', value: ({ name }) => name, cell: nameCell }]}
			rows={customers}
			onRowClick={(customer) => {
				// The next sync would undo a new name, so the badge points out where the customer comes from instead
				if (customer.fromBexio) blinking = customer.id;
				else openDialog(customer);
			}}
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
	bind:open
	title={editing ? 'Rename customer' : 'Add customer'}
	bind:name
	onsave={save}
	deletion={editing && data.user.finance
		? {
				noun: 'customer',
				used: editing.used,
				replacements: data.customers.filter(({ id }) => id !== editing?.id),
				ondelete: remove
			}
		: undefined}
/>
