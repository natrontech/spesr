<script lang="ts">
	import { cn } from '#lib/utils.ts';
	import CameraIcon from '@lucide/svelte/icons/camera';
	import FileUpIcon from '@lucide/svelte/icons/file-up';

	let { onpick, class: className }: { onpick: (file: File) => void; class?: string } = $props();

	let dragging = $state(false);

	function pick(files: FileList | null | undefined) {
		if (files?.[0]) onpick(files[0]);
	}

	const tile =
		'has-focus-visible:outline-ring flex flex-1 cursor-pointer flex-col items-center justify-center gap-2 border-border-strong/50 rounded-lg border border-dashed p-4 text-center transition-colors duration-(--dur-fast) has-focus-visible:outline-2 has-focus-visible:outline-offset-2 hover:bg-fill-row-hover [&_svg]:size-6 [&_svg]:text-fg-muted';
</script>

<div class={cn('flex gap-3', className)}>
	<!-- Some Android browsers only open the camera for an input of its own -->
	<label class={cn(tile, 'pointer-fine:hidden')}>
		<CameraIcon />
		<span class="text-control font-medium">Take a photo</span>
		<input
			type="file"
			accept="image/*"
			capture="environment"
			class="sr-only"
			onchange={(event) => pick(event.currentTarget.files)}
		/>
	</label>
	<label
		class={cn(tile, dragging && 'bg-fill-muted')}
		ondragover={(event) => {
			event.preventDefault();
			dragging = true;
		}}
		ondragleave={() => (dragging = false)}
		ondrop={(event) => {
			event.preventDefault();
			dragging = false;
			pick(event.dataTransfer?.files);
		}}
	>
		<FileUpIcon />
		<span class="text-control font-medium pointer-coarse:hidden">
			Drop a receipt or choose a file
		</span>
		<span class="text-control font-medium pointer-fine:hidden">Choose a file</span>
		<span class="text-caption text-fg-muted">A photo or a PDF</span>
		<input
			type="file"
			accept="image/*,application/pdf"
			class="sr-only"
			onchange={(event) => pick(event.currentTarget.files)}
		/>
	</label>
</div>
