<script lang="ts">
	import { page } from '$app/state';
	import { cn } from '#lib/utils.ts';
	import { isActive, type NavItem } from './nav.ts';

	let { nav }: { nav: NavItem[] } = $props();
</script>

<!-- The pages sit in a tab bar within reach of the thumb, like in a native app -->
<nav
	aria-label="Main"
	class="bg-surface fixed inset-x-0 bottom-0 z-(--z-nav) flex border-t pb-[env(safe-area-inset-bottom)] select-none sm:hidden"
>
	{#each nav as item (item.url)}
		{const active = $derived(isActive(item, page.url.pathname))}
		<!-- eslint-disable svelte/no-navigation-without-resolve -- Spesr always lives at the root of its host -->
		<a
			href={item.url}
			aria-current={active ? 'page' : undefined}
			class={cn(
				'focus-visible:outline-ring text-micro flex h-14 flex-1 flex-col items-center justify-center gap-1 outline-offset-[-2px] transition-colors duration-(--dur-fast) focus-visible:outline-2',
				active ? 'text-fg' : 'text-fg-muted'
			)}
		>
			<item.icon class="size-5" />
			{item.title}
		</a>
		<!-- eslint-enable svelte/no-navigation-without-resolve -->
	{/each}
</nav>
