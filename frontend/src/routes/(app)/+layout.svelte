<script lang="ts">
	import { navigating } from '$app/state';
	import AppSidebar from '#lib/components/shell/app-sidebar.svelte';
	import { navigation } from '#lib/components/shell/nav.ts';
	import PhoneNav from '#lib/components/shell/phone-nav.svelte';
	import * as Tooltip from '#lib/components/ui/tooltip/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const nav = $derived(navigation(data.user.finance));
</script>

<Tooltip.Provider>
	<div data-app-shell class="bg-sidebar flex min-h-dvh">
		<AppSidebar {nav} user={data.user} />
		<!-- From sm up the pages sit in a rounded panel inset from the window, which phones show edge to edge -->
		<div
			class="bg-surface relative flex min-w-0 flex-1 flex-col sm:my-2 sm:me-2 sm:rounded-xl sm:border sm:shadow-xs"
		>
			{#if navigating.to}
				<div
					role="progressbar"
					aria-label={m.loading_the_page()}
					class="bg-fg-muted animate-shimmer absolute inset-x-4 top-0 z-10 h-0.5 rounded-full transition-opacity delay-(--t-skeleton-delay) starting:opacity-0"
				></div>
			{/if}
			<PhoneNav {nav} user={data.user} />
			<main
				class="mx-auto flex w-full max-w-[calc(90rem+5rem)] min-w-0 flex-col gap-6 px-4 pt-6 pb-[calc(--spacing(20)+env(safe-area-inset-bottom))] sm:px-8 sm:pt-10 xl:px-10"
			>
				{@render children()}
			</main>
		</div>
	</div>
</Tooltip.Provider>
