<script lang="ts">
	import type { Snippet } from 'svelte';
	import ZoomControl, { type Zoom } from '#lib/components/zoom-control.svelte';

	interface Props {
		zoom?: Zoom;
		// The width the viewer has for a page
		fitWidth?: number;
		scroller?: HTMLDivElement;
		controls?: boolean;
		children: Snippet;
	}

	let {
		zoom = $bindable(1),
		fitWidth = $bindable(0),
		scroller = $bindable(),
		controls = true,
		children
	}: Props = $props();

	let scrollerWidth = $state(0);
	let scrollerClientWidth = $state(0);
</script>

<!-- The page takes its width from the viewer, so a zoomed page must never widen the viewer in turn -->
<div class="relative flex min-h-0 flex-1 flex-col contain-inline-size">
	<div
		bind:this={scroller}
		bind:offsetWidth={scrollerWidth}
		bind:clientWidth={scrollerClientWidth}
		class="bg-surface-sunken min-h-0 flex-1 overflow-auto [scrollbar-gutter:stable]"
	>
		<!-- The stable gutter already spaces the page from the right edge when the system shows scrollbars -->
		<div
			class="p-4"
			style:padding-right="max(0px, calc(1rem - {scrollerWidth - scrollerClientWidth}px))"
		>
			<div bind:clientWidth={fitWidth} class="flex flex-col gap-4">
				{@render children()}
			</div>
		</div>
	</div>
	{#if controls}
		<ZoomControl
			bind:zoom
			{fitWidth}
			class="bg-surface-raised shadow-popover absolute right-6 bottom-4"
		/>
	{/if}
</div>
