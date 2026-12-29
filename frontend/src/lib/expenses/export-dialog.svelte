<script lang="ts">
	import { api, call, type User } from '#lib/api/index.ts';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.ts';
	import { DatePicker } from '#lib/components/ui/date-picker/index.ts';
	import * as Dialog from '#lib/components/ui/dialog/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { SearchableSelect } from '#lib/components/ui/searchable-select/index.ts';
	import UserAvatar from '#lib/components/user-avatar.svelte';
	import { download } from '#lib/utils/download.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import { getLocalTimeZone, startOfMonth, startOfYear, today } from '@internationalized/date';

	interface Props {
		open: boolean;
		// Whose expenses to export, with everybody's if it is empty
		userId: string;
		// The people to choose from instead, starting with the one above
		people?: User[];
	}

	let { open = $bindable(), userId, people }: Props = $props();

	// Accounting closes a month after it ended, so the last one is what most exports are for
	const thisMonth = startOfMonth(today(getLocalTimeZone()));
	const lastMonth = thisMonth.subtract({ months: 1 });
	const periods = [
		{ label: 'Last month', from: lastMonth, to: thisMonth.subtract({ days: 1 }) },
		{ label: 'This month', from: thisMonth, to: thisMonth.add({ months: 1, days: -1 }) },
		{
			label: 'This year',
			from: startOfYear(thisMonth),
			to: startOfYear(thisMonth).add({ years: 1, days: -1 })
		}
	].map(({ label, from, to }) => ({ label, from: from.toString(), to: to.toString() }));

	let from = $state(periods[0].from);
	let to = $state(periods[0].to);
	let personId = $derived(userId);
	let exporting = $state(false);

	async function save() {
		exporting = true;
		try {
			const zip = await call(
				api.GET('/api/export', {
					params: { query: { from, to, userId: personId || undefined } },
					parseAs: 'blob'
				})
			);
			download(zip!, `processed_expenses_${from.slice(0, 7)}.zip`);
			open = false;
		} catch (error) {
			showError('Failed to export the expenses', error);
		} finally {
			exporting = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Export expenses</Dialog.Title>
			<Dialog.Description>
				A ZIP file with an Excel list and a PDF of every receipt.
			</Dialog.Description>
		</Dialog.Header>
		<form
			class="flex flex-col gap-4"
			onsubmit={(event) => {
				event.preventDefault();
				save();
			}}
		>
			<div class="flex flex-wrap gap-2">
				{#each periods as period (period.label)}
					<Button
						variant={period.from === from && period.to === to ? 'default' : 'outline'}
						size="sm"
						onclick={() => ({ from, to } = period)}
					>
						{period.label}
					</Button>
				{/each}
			</div>
			<div class="grid gap-4 sm:grid-cols-2">
				<Field.Field>
					<Field.Label for="export-from">From</Field.Label>
					<DatePicker id="export-from" bind:value={from} />
				</Field.Field>
				<Field.Field>
					<Field.Label for="export-to">To</Field.Label>
					<DatePicker id="export-to" bind:value={to} />
				</Field.Field>
			</div>
			{#if people}
				<Field.Field>
					<Field.Label for="export-person">Person</Field.Label>
					<SearchableSelect
						id="export-person"
						items={[
							{ value: '', label: 'Everyone' },
							...people.map(({ id, name }) => ({ value: id, label: name }))
						]}
						bind:value={personId}
					>
						{#snippet leading(id)}
							{const user = $derived(people.find((person) => person.id === id))}
							{#if user}<UserAvatar {user} class="size-6" />{/if}
						{/snippet}
					</SearchableSelect>
				</Field.Field>
			{/if}
			<Dialog.Footer>
				<Dialog.Close class={buttonVariants({ variant: 'ghost' })}>Cancel</Dialog.Close>
				<Button type="submit" isLoading={exporting}>Export</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
