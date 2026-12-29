<script lang="ts">
	import { resolve } from '$app/paths';
	import { navigating, page } from '$app/state';
	import type { CurrentUser } from '#lib/api/index.ts';
	import Logo from '#lib/components/logo.svelte';
	import { cn } from '#lib/utils.ts';
	import AccountMenu from './account-menu.svelte';
	import { isActive, type NavItem } from './nav.ts';

	let { nav, user }: { nav: NavItem[]; user: CurrentUser } = $props();
</script>

<header class="bg-surface/85 sticky top-0 z-(--z-nav) border-b backdrop-blur-lg">
	<!-- The bar shares the page's width and padding, so the logo lines up with the title below it -->
	<div
		class="mx-auto flex h-[52px] w-full max-w-[calc(90rem+5rem)] items-center gap-8 px-4 sm:h-15 sm:px-8 xl:px-10"
	>
		<a
			href={resolve('/(app)')}
			class="focus-visible:outline-ring flex items-center gap-2 rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2"
		>
			<Logo class="size-6 shrink-0" />
			<span class="text-heading">Spesr</span>
		</a>
		<nav aria-label="Main" class="flex gap-1 max-sm:hidden">
			{#each nav as item (item.url)}
				{const active = $derived(isActive(item, page.url.pathname))}
				<!-- eslint-disable svelte/no-navigation-without-resolve -- Spesr always lives at the root of its host -->
				<a
					href={item.url}
					aria-current={active ? 'page' : undefined}
					class={cn(
						'focus-visible:outline-ring text-control flex h-(--h-sm) items-center rounded-sm px-3 font-medium transition-colors duration-(--dur-fast) focus-visible:outline-2',
						active ? 'bg-fill-selected text-fg' : 'text-fg-muted hover:bg-fill-hover hover:text-fg'
					)}
				>
					{item.title}
				</a>
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
			{/each}
		</nav>
		<div class="ms-auto flex">
			<AccountMenu {user} />
		</div>
	</div>
	{#if navigating.to}
		<div
			role="progressbar"
			aria-label="Loading the page…"
			class="bg-fg-muted animate-shimmer absolute inset-x-0 -bottom-px h-0.5 transition-opacity delay-(--t-skeleton-delay) starting:opacity-0"
		></div>
	{/if}
</header>
