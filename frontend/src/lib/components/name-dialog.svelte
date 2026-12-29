<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.ts';
	import * as Dialog from '#lib/components/ui/dialog/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { showError } from '#lib/utils/notifications.ts';

	interface Props {
		open: boolean;
		title: string;
		name?: string;
		onsave: (name: string) => Promise<void>;
		// More fields under the name
		children?: Snippet;
	}

	let { open = $bindable(), title, name = '', onsave, children }: Props = $props();

	// Starts from the current name again whenever the dialog opens for another one
	let draft = $derived(open ? name : '');
	let saving = $state(false);

	async function save() {
		saving = true;
		try {
			await onsave(draft.trim());
			open = false;
		} catch (error) {
			showError('Failed to save', error);
		} finally {
			saving = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
		</Dialog.Header>
		<form
			class="flex flex-col gap-4"
			onsubmit={(event) => {
				event.preventDefault();
				save();
			}}
		>
			<Field.Field>
				<Field.Label for="name">Name</Field.Label>
				<Input id="name" maxlength={200} pattern=".*\S.*" required bind:value={draft} />
			</Field.Field>
			{@render children?.()}
			<Dialog.Footer>
				<Dialog.Close class={buttonVariants({ variant: 'ghost' })}>Cancel</Dialog.Close>
				<Button type="submit" isLoading={saving}>Save</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
