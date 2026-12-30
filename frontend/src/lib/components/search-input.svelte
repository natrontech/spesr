<script lang="ts">
	import * as InputGroup from '#lib/components/ui/input-group/index.ts';
	import SearchIcon from '@lucide/svelte/icons/search';

	interface Props {
		value: string;
		label: string;
		class?: string;
	}

	let { value = $bindable(), label, class: className }: Props = $props();

	let input = $state<HTMLElement | null>(null);

	export const focus = () => input!.focus();

	// Pressing it again in the search box opens the browser's own search, as does pressing it in a dialog that covers the box
	function onkeydown(event: KeyboardEvent) {
		if (event.key !== 'f' || !(event.metaKey || event.ctrlKey) || event.altKey) return;
		const target = event.target as Element;
		if (target === input || target.closest('[role="dialog"], [role="alertdialog"]')) return;
		event.preventDefault();
		focus();
	}
</script>

<svelte:window {onkeydown} />

<InputGroup.Root class={className}>
	<InputGroup.Input
		bind:ref={input}
		type="search"
		placeholder={label}
		aria-label={label}
		bind:value
	/>
	<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
</InputGroup.Root>
