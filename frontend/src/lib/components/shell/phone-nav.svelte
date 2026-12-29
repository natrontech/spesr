<script lang="ts">
	import { resolve } from '$app/paths';
	import type { CurrentUser } from '#lib/api/index.ts';
	import Logo from '#lib/components/logo.svelte';
	import * as UiDialog from '#lib/components/ui/dialog/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import MenuIcon from '@lucide/svelte/icons/menu';
	import XIcon from '@lucide/svelte/icons/x';
	import { Dialog } from 'bits-ui';
	import AccountMenu from './account-menu.svelte';
	import NavList from './nav-list.svelte';
	import type { NavItem } from './nav.ts';

	let { nav, user }: { nav: NavItem[]; user: CurrentUser } = $props();

	let open = $state(false);

	const ICON_BUTTON =
		'text-fg-muted hover:bg-fill-hover hover:text-fg focus-visible:outline-ring grid size-9 shrink-0 place-items-center rounded-sm outline-offset-[-2px] focus-visible:outline-2';
</script>

{#snippet brand()}
	<Logo class="size-6 shrink-0" />
	<span class="text-heading">Spesr</span>
{/snippet}

<Dialog.Root bind:open>
	<header
		class="bg-surface sticky top-0 z-(--z-nav) flex h-[52px] items-center gap-2 ps-2 pe-4 shadow-[inset_0_-1px_0_var(--border)] sm:hidden"
	>
		<Dialog.Trigger class={ICON_BUTTON} aria-label={m.menu()}>
			<MenuIcon class="size-5" />
		</Dialog.Trigger>
		<a
			href={resolve('/(app)')}
			class="focus-visible:outline-ring flex min-w-0 flex-1 items-center gap-2 rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2"
		>
			{@render brand()}
		</a>
		<AccountMenu {user} variant="avatar" />
	</header>

	<Dialog.Portal>
		<UiDialog.Overlay />
		<Dialog.Content
			data-sidebar
			class="bg-sidebar text-fg shadow-overlay transition-motion fixed inset-y-0 start-0 z-(--z-overlay) flex w-[min(320px,calc(100%-56px))] flex-col border-e pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] duration-(--dur-slow) outline-none data-closed:-translate-x-full data-closed:duration-(--dur-base) data-closed:ease-in starting:[translate:-100%_0]"
		>
			<Dialog.Title class="sr-only">{m.main()}</Dialog.Title>
			<div class="flex h-[52px] shrink-0 items-center gap-2 ps-4 pe-2">
				{@render brand()}
				<Dialog.Close class="{ICON_BUTTON} ms-auto" aria-label={m.close()}>
					<XIcon class="size-5" />
				</Dialog.Close>
			</div>

			<nav
				aria-label={m.main()}
				class="scroll-fade-y flex min-h-0 flex-1 flex-col overflow-y-auto px-3 pt-2 pb-4"
			>
				<NavList items={nav} onnavigate={() => (open = false)} />
			</nav>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
