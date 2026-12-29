<script lang="ts">
	import { page } from '$app/state';
	import * as Tooltip from '#lib/components/ui/tooltip/index.ts';
	import { cn } from '#lib/utils.ts';
	import type { NavItem } from './nav.ts';

	let {
		items,
		rail = false,
		fade,
		fixedWidth = false,
		onnavigate
	}: {
		items: NavItem[];
		// The rail shows each link as an icon, named in a tooltip
		rail?: boolean;
		// Labels fade with the sidebar's width so they never squeeze into the rail
		fade?: string;
		// Rows keep the open sidebar's width while it glides, so labels never re-truncate mid-glide
		fixedWidth?: boolean;
		onnavigate?: () => void;
	} = $props();
</script>

<ul class="flex flex-col gap-0.5">
	{#each items as item (item.url)}
		{const active = $derived(item.url === page.url.pathname)}
		<li>
			<Tooltip.Root disabled={!rail}>
				<Tooltip.Trigger>
					{#snippet child({ props })}
						<!-- eslint-disable svelte/no-navigation-without-resolve -- Spesr always lives at the root of its host -->
						<a
							{...props}
							href={item.url}
							aria-label={rail ? item.title : undefined}
							aria-current={active ? 'page' : undefined}
							onclick={onnavigate}
							class={cn(
								'focus-visible:outline-ring relative flex h-8 w-full overflow-hidden rounded-sm text-sm font-medium outline-offset-[-2px] transition-colors duration-(--dur-fast) focus-visible:outline-2',
								active
									? 'bg-fill-selected text-fg'
									: 'text-fg-muted hover:bg-fill-hover hover:text-fg'
							)}
						>
							<span
								class={cn(
									'flex items-center gap-3 ps-[9.5px] pe-2',
									fixedWidth ? 'w-[calc(var(--sidebar-w)-1.5rem)] shrink-0' : 'w-full'
								)}
							>
								<item.icon class="size-[17px] shrink-0" />
								<span class={cn('min-w-0 flex-1 truncate', fade)}>{item.title}</span>
							</span>
						</a>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
					{/snippet}
				</Tooltip.Trigger>
				<Tooltip.Content side="right">{item.title}</Tooltip.Content>
			</Tooltip.Root>
		</li>
	{/each}
</ul>
