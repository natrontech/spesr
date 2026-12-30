<script lang="ts">
	import { flushSync, type ComponentProps, type Snippet } from 'svelte';
	import { prefersReducedMotion } from 'svelte/motion';
	import { fade } from 'svelte/transition';
	import DeleteStep from '#lib/components/delete-step.svelte';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.ts';
	import * as Dialog from '#lib/components/ui/dialog/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { showError } from '#lib/utils/notifications.ts';

	interface Props {
		open: boolean;
		title: string;
		name: string;
		onsave: () => Promise<void>;
		// More fields under the name
		children?: Snippet;
		// Lets the person delete what the dialog edits
		deletion?: Omit<ComponentProps<typeof DeleteStep>, 'oncancel'>;
	}

	let {
		open = $bindable(),
		title,
		name = $bindable(),
		onsave,
		children,
		deletion
	}: Props = $props();

	let saving = $state(false);
	// The dialog turns into the confirmation instead of opening another one on top
	// Every change is a new object, so a step that is still fading out never comes back
	let step = $state.raw({ confirming: false });

	let steps = $state<HTMLElement>();
	const motion = $derived(prefersReducedMotion.current ? 0 : 1);

	// Grows or shrinks the dialog from the height it has right now, even halfway through the last change
	function show(confirming: boolean) {
		const height = `${steps!.offsetHeight}px`;
		step = { confirming };
		flushSync();
		steps!.animate(
			[{ height }, { height: `${(steps!.lastElementChild as HTMLElement).offsetHeight}px` }],
			{ duration: 280 * motion, easing: 'cubic-bezier(0.2, 0, 0, 1)' }
		);
	}

	async function save() {
		saving = true;
		try {
			await onsave();
			open = false;
		} catch (error) {
			showError('Failed to save', error);
		} finally {
			saving = false;
		}
	}
</script>

<Dialog.Root bind:open onOpenChangeComplete={(isOpen) => !isOpen && (step = { confirming: false })}>
	<Dialog.Content>
		<!-- Both steps share one cell while they fade, and reaching into the padding of the dialog clips them at its edge -->
		<div bind:this={steps} class="-mx-6 -my-5 grid overflow-clip">
			{#key step}
				<div
					class="col-start-1 row-start-1 flex flex-col gap-4 self-start px-6 py-5"
					in:fade={{ duration: 200 * motion, delay: 60 * motion }}
					out:fade={{ duration: 120 * motion }}
				>
					{#if step.confirming && deletion}
						<DeleteStep {...deletion} oncancel={() => show(false)} />
					{:else}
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
								<Input id="name" maxlength={200} pattern=".*\S.*" required bind:value={name} />
							</Field.Field>
							{@render children?.()}
							<Dialog.Footer>
								{#if deletion}
									<Button
										variant="ghost"
										class="text-danger-fg sm:me-auto"
										onclick={() => show(true)}
									>
										Delete
									</Button>
								{/if}
								<Dialog.Close class={buttonVariants({ variant: 'ghost' })}>Cancel</Dialog.Close>
								<Button type="submit" isLoading={saving}>Save</Button>
							</Dialog.Footer>
						</form>
					{/if}
				</div>
			{/key}
		</div>
	</Dialog.Content>
</Dialog.Root>
