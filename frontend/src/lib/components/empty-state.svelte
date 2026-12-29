<script lang="ts">
	import type { Snippet, Component } from 'svelte';
	import * as Empty from '#lib/components/ui/empty/index.ts';

	interface Props {
		icon: Component;
		title: string;
		description: string;
		class?: string;
		children?: Snippet;
	}

	let { icon: Icon, title, description, class: className, children }: Props = $props();
</script>

<Empty.Root class={className}>
	<Empty.Header>
		<Empty.Media>
			<Icon />
		</Empty.Media>
		<Empty.Title>{title}</Empty.Title>
		<Empty.Description>{description}</Empty.Description>
	</Empty.Header>
	{#if children}
		<Empty.Content>
			{@render children()}
		</Empty.Content>
	{/if}
</Empty.Root>
