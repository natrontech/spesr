<script lang="ts">
	import { resolve } from '$app/paths';
	import type { CurrentUser } from '#lib/api/index.ts';
	import Logo from '#lib/components/logo.svelte';
	import * as Tooltip from '#lib/components/ui/tooltip/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.ts';
	import PanelLeftCloseIcon from '@lucide/svelte/icons/panel-left-close';
	import PanelLeftOpenIcon from '@lucide/svelte/icons/panel-left-open';
	import { MediaQuery } from 'svelte/reactivity';
	import AccountMenu from './account-menu.svelte';
	import NavList from './nav-list.svelte';
	import type { NavItem } from './nav.ts';

	let { nav, user }: { nav: NavItem[]; user: CurrentUser } = $props();

	let collapsed = $state(localStorage.getItem('sidebar') === 'collapsed');

	// Below lg the sidebar is always the rail
	const wide = new MediaQuery('min-width: 64rem');
	const rail = $derived(collapsed || !wide.current);

	// Width, height and padding glide together, so the rows slide into place in step with the sidebar edge
	const MOTION = 'duration-(--dur-slow) ease-(--ease-out)';

	// Sidebar text fades out at once and fades back in once the sidebar has made room for it
	const sidebarFade = $derived(
		cn(
			'transition-[opacity,visibility] ease-(--ease-out)',
			collapsed
				? 'opacity-0 duration-(--dur-fast)'
				: 'duration-(--dur-fast) max-lg:opacity-0 lg:delay-(--dur-fast) lg:duration-(--dur-base)'
		)
	);

	// The rail's avatar fades the opposite way
	const railFade = $derived(
		cn(
			'transition-[opacity,visibility] ease-(--ease-out)',
			collapsed
				? 'delay-(--dur-fast) duration-(--dur-base)'
				: 'delay-(--dur-fast) duration-(--dur-base) lg:opacity-0 lg:delay-0 lg:duration-(--dur-fast)'
		)
	);

	function toggle() {
		collapsed = !collapsed;
		localStorage.setItem('sidebar', collapsed ? 'collapsed' : 'open');
	}
</script>

<aside
	data-slot="app-sidebar"
	data-sidebar
	class={cn(
		'bg-sidebar sticky top-0 hidden h-dvh w-(--rail-w) shrink-0 flex-col overflow-hidden px-3 pt-4 pb-3 sm:flex',
		`transition-[width] ${MOTION}`,
		!collapsed && 'lg:w-(--sidebar-w)'
	)}
>
	<div class="flex h-[42px] shrink-0 items-center ps-1.5">
		<a
			href={resolve('/(app)')}
			class="focus-visible:outline-ring flex min-w-0 items-center gap-2 rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2"
		>
			<Logo class="size-6 shrink-0" />
			<span class={cn('text-heading truncate', sidebarFade)}>Spesr</span>
		</a>
	</div>

	<nav
		aria-label={m.main()}
		class="scroll-fade-y no-scrollbar -mx-3 mt-3 flex min-h-0 w-[calc(100%+1.5rem)] flex-1 flex-col overflow-x-hidden overflow-y-auto px-3 pb-4"
	>
		<NavList items={nav} {rail} fade={sidebarFade} fixedWidth />
	</nav>

	<div class="flex shrink-0 flex-col gap-0.5 pt-2">
		<!-- The rail shows only the avatar, and the toggle rides the sidebar edge on the account row's line -->
		<div
			class={cn(
				'grid h-[42px] shrink-0 overflow-hidden transition-[height]',
				MOTION,
				!collapsed && 'lg:h-0'
			)}
		>
			<div class={cn('col-start-1 row-start-1 pt-1', railFade, !collapsed && 'lg:invisible')}>
				<AccountMenu {user} variant="rail" />
			</div>
		</div>
		<div class="flex items-center max-lg:hidden">
			<div class={cn('min-w-0 flex-1 overflow-hidden', sidebarFade, collapsed && 'invisible')}>
				<div class="w-[calc(var(--sidebar-w)-4rem)]">
					<AccountMenu {user} variant="row" />
				</div>
			</div>
			<Tooltip.Root>
				<Tooltip.Trigger>
					{#snippet child({ props })}
						<button
							{...props}
							type="button"
							class="text-fg-muted hover:bg-fill-hover hover:text-fg focus-visible:outline-ring flex size-9 shrink-0 items-center justify-center rounded-sm outline-offset-[-2px] focus-visible:outline-2"
							aria-label={collapsed ? m.expand_sidebar() : m.collapse_sidebar()}
							onclick={toggle}
						>
							{#if collapsed}
								<PanelLeftOpenIcon class="size-[17px]" />
							{:else}
								<PanelLeftCloseIcon class="size-[17px]" />
							{/if}
						</button>
					{/snippet}
				</Tooltip.Trigger>
				<Tooltip.Content side="right">
					{collapsed ? m.expand_sidebar() : m.collapse_sidebar()}
				</Tooltip.Content>
			</Tooltip.Root>
		</div>
	</div>
</aside>
