<script lang="ts" module>
	import { m } from '#lib/paraglide/messages.js';

	export type Zoom = number | 'fit';

	const zoomLevels = [0.5, 0.75, 1, 1.25, 1.5, 2, 3];

	// A4 at 96 dpi, the size a page has at 100%
	const a4Width = (210 * 96) / 25.4;

	// The width a page shows at, where 100% is A4's real size unless the viewer is narrower
	export function pageWidth(zoom: Zoom, fitWidth: number) {
		return Math.floor(zoom === 'fit' ? fitWidth : Math.min(a4Width, fitWidth) * zoom);
	}
</script>

<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as ButtonGroup from '#lib/components/ui/button-group/index.ts';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.ts';
	import ZoomInIcon from '@lucide/svelte/icons/zoom-in';
	import ZoomOutIcon from '@lucide/svelte/icons/zoom-out';
	import { cn } from '#lib/utils.ts';

	interface Props {
		zoom: Zoom;
		fitWidth: number;
		class?: string;
	}

	let { zoom = $bindable(), fitWidth, class: className }: Props = $props();

	// Fit width is a level like any other when stepping in or out
	let level = $derived(zoom === 'fit' ? fitWidth / Math.min(a4Width, fitWidth) : zoom);
</script>

<ButtonGroup.Root aria-label={m.zoom()} class={cn('rounded-sm', className)}>
	<Button
		variant="outline"
		size="icon-sm"
		aria-label={m.zoom_out()}
		disabled={level <= zoomLevels[0]}
		onclick={() => (zoom = zoomLevels.findLast((value) => value < level - 0.001) ?? zoom)}
	>
		<ZoomOutIcon />
	</Button>
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="outline" size="sm" class="w-16 tabular-nums">
					{zoom === 'fit' ? m.fit() : `${Math.round(zoom * 100)}%`}
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="w-36">
			<DropdownMenu.RadioGroup
				bind:value={() => String(zoom), (value) => (zoom = value === 'fit' ? 'fit' : Number(value))}
			>
				<DropdownMenu.RadioItem value="fit">{m.fit_width()}</DropdownMenu.RadioItem>
				<DropdownMenu.Separator />
				{#each zoomLevels as value (value)}
					<DropdownMenu.RadioItem value={String(value)}>{value * 100}%</DropdownMenu.RadioItem>
				{/each}
			</DropdownMenu.RadioGroup>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
	<Button
		variant="outline"
		size="icon-sm"
		aria-label={m.zoom_in()}
		disabled={level >= zoomLevels[zoomLevels.length - 1]}
		onclick={() => (zoom = zoomLevels.find((value) => value > level + 0.001) ?? zoom)}
	>
		<ZoomInIcon />
	</Button>
</ButtonGroup.Root>
