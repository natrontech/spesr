<script lang="ts">
	import { onDestroy } from 'svelte';
	import PageViewer from '#lib/components/page-viewer.svelte';
	import PdfPreview from '#lib/components/pdf-preview.svelte';
	import { pageWidth, type Zoom } from '#lib/components/zoom-control.svelte';

	let { file }: { file: Blob } = $props();

	// A preview belongs to one file, and its parent creates another one for the next
	// svelte-ignore state_referenced_locally
	const src = URL.createObjectURL(file);
	onDestroy(() => URL.revokeObjectURL(src));

	let zoom = $state<Zoom>('fit');
	let fitWidth = $state(0);
	let naturalWidth = $state(1);
	let naturalHeight = $state(1);
</script>

{#if file.type === 'application/pdf'}
	<PdfPreview {src} />
{:else}
	<PageViewer bind:zoom bind:fitWidth ratio={naturalWidth / naturalHeight}>
		<img
			{src}
			bind:naturalWidth
			bind:naturalHeight
			alt="Receipt"
			class="mx-auto block max-w-none shadow-sm"
			style="width: {pageWidth(zoom, fitWidth)}px"
		/>
	</PageViewer>
{/if}
