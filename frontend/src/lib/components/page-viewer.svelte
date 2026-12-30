<script lang="ts">
	import type { Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import ZoomControl, { type Zoom } from '#lib/components/zoom-control.svelte';

	interface Props {
		zoom?: Zoom;
		// The width of a page divided by its height
		ratio: number;
		// The width at which a page fits the viewer
		fitWidth?: number;
		scroller?: HTMLDivElement;
		controls?: boolean;
		children: Snippet;
	}

	let {
		zoom = $bindable(1),
		ratio,
		fitWidth = $bindable(0),
		scroller = $bindable(),
		controls = true,
		children
	}: Props = $props();

	// A small screen shows too little of a whole page to read it, so the page only fits its width there
	const large = new MediaQuery('width >= 64rem');

	let availableWidth = $state(0);
	let scrollerHeight = $state(0);
	$effect(() => {
		// The padding above and below the page takes 32px
		const wholePageWidth = (scrollerHeight - 32) * ratio;
		fitWidth = large.current ? Math.min(availableWidth, wholePageWidth) : availableWidth;
	});

	let scrollerWidth = $state(0);
	let scrollerClientWidth = $state(0);
</script>

<!-- The page takes its width from the viewer, so a zoomed page must never widen the viewer in turn -->
<div class="relative flex min-h-0 flex-1 flex-col contain-inline-size">
	<div
		bind:this={scroller}
		bind:offsetWidth={scrollerWidth}
		bind:offsetHeight={scrollerHeight}
		bind:clientWidth={scrollerClientWidth}
		class="min-h-0 flex-1 overflow-auto [scrollbar-gutter:stable]"
	>
		<!-- The stable gutter already spaces the page from the right edge when the system shows scrollbars -->
		<div
			class="p-4"
			style:padding-right="max(0px, calc(1rem - {scrollerWidth - scrollerClientWidth}px))"
		>
			<div bind:clientWidth={availableWidth} class="flex flex-col gap-4">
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
