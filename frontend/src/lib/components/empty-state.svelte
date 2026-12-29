<script lang="ts">
	import type { Component } from 'svelte';
	import * as Empty from '#lib/components/ui/empty/index.ts';

	interface Props {
		icon: Component;
		title: string;
		description: string;
	}

	let { icon: Icon, title, description }: Props = $props();
</script>

<Empty.Root>
	<Empty.Header>
		<Empty.Media>
			<Icon />
		</Empty.Media>
		<Empty.Title>{title}</Empty.Title>
		<Empty.Description>{description}</Empty.Description>
	</Empty.Header>
</Empty.Root>
