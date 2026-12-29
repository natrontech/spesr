<script lang="ts">
	import { onDestroy } from 'svelte';
	import PageViewer from '#lib/components/page-viewer.svelte';
	import PdfPreview from '#lib/components/pdf-preview.svelte';
	import { pageWidth, type Zoom } from '#lib/components/zoom-control.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let { file }: { file: Blob } = $props();

	// A preview belongs to one file, and its parent creates another one for the next
	// svelte-ignore state_referenced_locally
	const src = URL.createObjectURL(file);
	onDestroy(() => URL.revokeObjectURL(src));

	let zoom = $state<Zoom>('fit');
	let fitWidth = $state(0);
</script>

{#if file.type === 'application/pdf'}
	<PdfPreview {src} />
{:else}
	<PageViewer bind:zoom bind:fitWidth>
		<img
			{src}
			alt={m.receipt()}
			class="mx-auto block max-w-none shadow-sm"
			style="width: {pageWidth(zoom, fitWidth)}px"
		/>
	</PageViewer>
{/if}
