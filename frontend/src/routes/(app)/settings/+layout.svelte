<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import PageHeader from '#lib/components/page-header.svelte';
	import { cn } from '#lib/utils.ts';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const tabs = [
		{ title: 'Customers', url: resolve('/(app)/settings/customers') },
		{ title: 'Expense types', url: resolve('/(app)/settings/expense-types') }
	];
</script>

<PageHeader title="Settings" />

<!-- Only finance manages the expense types, so everybody else has just the customers and needs no tabs -->
{#if data.user.finance}
	<nav aria-label="Settings" class="flex gap-6 border-b">
		{#each tabs as { title, url } (url)}
			{const active = $derived(url === page.url.pathname)}
			<!-- eslint-disable svelte/no-navigation-without-resolve -- resolved above -->
			<a
				href={url}
				aria-current={active ? 'page' : undefined}
				class={cn(
					'focus-visible:outline-ring text-control -mb-px rounded-t-xs border-b-2 pb-2.5 font-medium transition-colors duration-(--dur-fast) focus-visible:outline-2 focus-visible:outline-offset-2',
					active ? 'border-fg text-fg' : 'text-fg-muted hover:text-fg border-transparent'
				)}
			>
				{title}
			</a>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		{/each}
	</nav>
{/if}

{@render children()}
