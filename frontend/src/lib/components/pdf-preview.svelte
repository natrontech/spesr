<script lang="ts">
	import { tick } from 'svelte';
	import FileError from '#lib/components/file-error.svelte';
	import PageViewer from '#lib/components/page-viewer.svelte';
	import { pageWidth, type Zoom } from '#lib/components/zoom-control.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { Skeleton } from '#lib/components/ui/skeleton/index.ts';
	import workerSrc from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url';
	import type { PDFDocumentLoadingTask, PDFDocumentProxy } from 'pdfjs-dist/legacy/build/pdf.mjs';

	let { src }: { src: string } = $props();

	let zoom = $state<Zoom>('fit');
	let fitWidth = $state(0);
	// The first page decides what fits, and until it is there the placeholder has the shape of A4
	let ratio = $state(210 / 297);

	let scroller = $state<HTMLDivElement>();
	let pdf = $state.raw<PDFDocumentProxy>();
	let canvases = $state.raw<HTMLCanvasElement[]>([]);
	let failed = $state(false);
	let renderedWidth = 0;

	// The legacy build polyfills the newest JavaScript APIs pdf.js relies on.
	async function pdfjs() {
		const lib = await import('pdfjs-dist/legacy/build/pdf.mjs');
		lib.GlobalWorkerOptions.workerSrc = workerSrc;
		return lib;
	}

	$effect(() => {
		const url = src;
		let cancelled = false;
		let task: PDFDocumentLoadingTask | undefined;
		pdfjs()
			.then((lib) => {
				if (cancelled) return;
				task = lib.getDocument({ url });
				return task.promise;
			})
			.then(async (loaded) => {
				if (!loaded || cancelled) return;
				const { width, height } = (await loaded.getPage(1)).getViewport({ scale: 1 });
				if (cancelled) return;
				ratio = width / height;
				pdf = loaded;
			})
			.catch((error) => {
				if (cancelled) return;
				console.error('failed to load PDF preview', error);
				failed = true;
			});
		// A newer source aborts this one's download, unless it already shows
		return () => {
			cancelled = true;
			if (task !== pdf?.loadingTask) void task?.destroy();
		};
	});

	$effect(() => {
		const loaded = pdf;
		return () => void loaded?.loadingTask.destroy();
	});

	// Pages render off-screen and replace the previous revision in one step,
	// keeping the reader's position in the document.
	$effect(() => {
		const loaded = pdf;
		const width = pageWidth(zoom, fitWidth);
		if (!loaded || !width) return;
		let cancelled = false;
		render(loaded, width, () => cancelled)
			.then(async (pages) => {
				if (cancelled) return;
				// Zooming renders the same PDF again and stays where the reader is
				const ratio = renderedWidth ? width / renderedWidth : 0;
				const top = (scroller?.scrollTop ?? 0) * ratio;
				const left = (scroller?.scrollLeft ?? 0) * ratio;
				canvases = pages;
				await tick();
				scroller?.scrollTo(left, top);
				renderedWidth = width;
				failed = false;
			})
			.catch((error) => {
				if (cancelled) return;
				console.error('failed to render PDF preview', error);
				failed = true;
			});
		return () => {
			cancelled = true;
		};
	});

	async function render(loaded: PDFDocumentProxy, width: number, cancelled: () => boolean) {
		const canvases: HTMLCanvasElement[] = [];
		for (let number = 1; number <= loaded.numPages && !cancelled(); number++) {
			const page = await loaded.getPage(number);
			const scale = (width / page.getViewport({ scale: 1 }).width) * window.devicePixelRatio;
			const viewport = page.getViewport({ scale });
			const canvas = document.createElement('canvas');
			canvas.width = Math.floor(viewport.width);
			canvas.height = Math.floor(viewport.height);
			canvas.className = 'mx-auto block max-w-none bg-white shadow-sm';
			canvas.style.width = `${width}px`;
			await page.render({ canvas, viewport }).promise;
			canvases.push(canvas);
		}
		return canvases;
	}
</script>

<div class="relative flex min-h-0 flex-1 flex-col">
	<PageViewer
		bind:zoom
		bind:fitWidth
		{ratio}
		bind:scroller
		controls={canvases.length > 0 && !failed}
	>
		{#each canvases as canvas (canvas)}
			<div {@attach (node) => node.append(canvas)}></div>
		{:else}
			<Skeleton
				class="mx-auto aspect-[210/297] max-w-none rounded-none"
				style="width: {pageWidth(zoom, fitWidth)}px"
			/>
		{/each}
	</PageViewer>
	{#if failed}
		<div class="absolute inset-0 flex">
			<FileError title="Preview unavailable" description="This PDF can’t be shown here.">
				<Button variant="outline" size="sm" href={src} download="receipt.pdf">Download</Button>
			</FileError>
		</div>
	{/if}
</div>
