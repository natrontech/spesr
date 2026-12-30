<script lang="ts">
	import { prefersReducedMotion } from 'svelte/motion';
	import { slide } from 'svelte/transition';
	import { ApiError } from '#lib/api/index.ts';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as Dialog from '#lib/components/ui/dialog/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { SearchableSelect } from '#lib/components/ui/searchable-select/index.ts';
	import { showError } from '#lib/utils/notifications.ts';

	interface Props {
		// What is deleted, such as "customer"
		noun: string;
		// Whether expenses use it, which then have to move
		used: boolean;
		// What the expenses can move to
		replacements: { id: string; name: string }[];
		ondelete: (moveTo?: string) => Promise<void>;
		oncancel: () => void;
	}

	let { noun, used, replacements, ondelete, oncancel }: Props = $props();

	let deleting = $state(false);
	// Somebody may add the first expense while the dialog is open, which the API then reports
	let inUse = $derived(used);
	let moveTo = $state('');

	async function remove() {
		deleting = true;
		try {
			await ondelete(moveTo || undefined);
		} catch (error) {
			if (!inUse && error instanceof ApiError && error.status === 409) inUse = true;
			else showError(`Failed to delete the ${noun}`, error);
		} finally {
			deleting = false;
		}
	}
</script>

<div>
	<Dialog.Header>
		<Dialog.Title>Delete this {noun}?</Dialog.Title>
		<Dialog.Description>You can’t undo this.</Dialog.Description>
	</Dialog.Header>
	{#if inUse}
		<!-- The space above belongs to what slides open, since a gap would appear at once -->
		<div class="pt-4" in:slide={{ duration: prefersReducedMotion.current ? 0 : 280 }}>
			{#if replacements.length}
				<Field.Field>
					<Field.Label for="move-to">Move its expenses to</Field.Label>
					<SearchableSelect
						id="move-to"
						items={replacements.map(({ id, name }) => ({ value: id, label: name }))}
						bind:value={moveTo}
					/>
				</Field.Field>
			{:else}
				<p class="text-control">
					Expenses still use it, and there is no other one they can move to. Add one first.
				</p>
			{/if}
		</div>
	{/if}
</div>
<Dialog.Footer>
	<Button variant="ghost" onclick={oncancel}>Cancel</Button>
	<Button variant="destructive" disabled={inUse && !moveTo} isLoading={deleting} onclick={remove}>
		Delete
	</Button>
</Dialog.Footer>
