<script lang="ts">
	import { navigation } from '#lib/components/shell/nav.ts';
	import TabBar from '#lib/components/shell/tab-bar.svelte';
	import TopBar from '#lib/components/shell/top-bar.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();

	const nav = $derived(navigation(data.user.finance));
</script>

<div
	data-app-shell
	class="bg-surface flex min-h-dvh flex-col ps-[env(safe-area-inset-left)] pe-[env(safe-area-inset-right)]"
>
	<TopBar {nav} user={data.user} />
	<main
		class="mx-auto flex w-full max-w-[calc(90rem+5rem)] min-w-0 flex-1 flex-col gap-6 px-4 pt-6 pb-[calc(--spacing(20)+env(safe-area-inset-bottom))] sm:px-8 sm:pt-10 xl:px-10"
	>
		{@render children()}
	</main>
	<TabBar {nav} />
</div>
