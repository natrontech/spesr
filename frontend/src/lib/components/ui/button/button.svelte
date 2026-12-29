<script lang="ts" module>
	import { cn, type WithElementRef } from '#lib/utils.ts';
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
	import { type VariantProps, tv } from 'tailwind-variants/lite';

	const accentWash = 'bg-primary/12 text-fg before:bg-primary/6';

	export const buttonVariants = tv({
		base: "group/button relative isolate inline-flex shrink-0 items-center justify-center gap-2 rounded-sm text-control font-medium whitespace-nowrap select-none transition-motion before:absolute before:inset-0 before:-z-1 before:rounded-[inherit] before:opacity-0 before:transition-opacity before:duration-(--dur-fast) before:ease-out hover:not-disabled:before:opacity-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring active:not-disabled:scale-(--press-scale) disabled:cursor-not-allowed disabled:opacity-45 aria-disabled:pointer-events-none aria-disabled:opacity-45 aria-busy:cursor-progress aria-busy:opacity-100 aria-expanded:before:opacity-100 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
		variants: {
			variant: {
				default:
					'bg-primary text-primary-fg shadow-[inset_0_0_0_1px_var(--primary-edge)] before:bg-primary-hover',
				secondary: accentWash,
				outline: accentWash,
				ghost: 'text-fg before:bg-fill-hover',
				destructive: 'bg-danger-fill text-danger-fill-fg before:bg-danger-fill-hover',
				inverse:
					'bg-inverse-fg text-inverse before:bg-[color-mix(in_srgb,var(--inverse-fg)_88%,var(--inverse))] focus-visible:outline-inverse-fg',
				link: 'text-fg before:hidden hover:text-fg-muted active:not-disabled:scale-100'
			},
			size: {
				default: 'h-(--h-md) px-4',
				lg: 'h-(--h-xl) px-5',
				sm: "h-(--h-sm) px-3 [&_svg:not([class*='size-'])]:size-3.5",
				xs: "h-(--h-xs) gap-1.5 rounded-xs px-2 text-caption [&_svg:not([class*='size-'])]:size-3.5",
				icon: 'size-(--h-md)',
				'icon-sm': 'size-(--h-sm)',
				'icon-xs': "size-(--h-xs) [&_svg:not([class*='size-'])]:size-3.5"
			}
		},
		compoundVariants: [
			{ variant: 'link', class: 'h-auto px-0' },
			{
				variant: 'ghost',
				size: ['icon', 'icon-sm', 'icon-xs'],
				class:
					'text-fg-muted hover:text-fg aria-expanded:text-fg aria-expanded:before:bg-fill-selected'
			}
		],
		defaultVariants: {
			variant: 'default',
			size: 'default'
		}
	});

	export type ButtonVariant = VariantProps<typeof buttonVariants>['variant'];
	export type ButtonSize = VariantProps<typeof buttonVariants>['size'];

	export type ButtonProps = WithElementRef<HTMLButtonAttributes> &
		WithElementRef<HTMLAnchorAttributes> & {
			variant?: ButtonVariant;
			size?: ButtonSize;
			isLoading?: boolean;
			autofocus?: boolean;
			// A single key that clicks the button while focus is not in a text field
			shortcut?: string;
		};
</script>

<script lang="ts">
	import * as Kbd from '#lib/components/ui/kbd/index.ts';
	import { onMount } from 'svelte';

	let {
		class: className,
		variant = 'default',
		size = 'default',
		ref = $bindable(null),
		href = undefined,
		type = 'button',
		disabled,
		isLoading = false,
		autofocus = false,
		onclick,
		shortcut,
		children,
		...restProps
	}: ButtonProps = $props();

	onMount(async () => {
		// Autofocus can hurt accessibility, so it's only used where there are few choices and the button has descriptive text
		if (autofocus) {
			// Use setTimeout to make sure the element is showing
			setTimeout(() => ref?.focus(), 100);
		}
	});

	function handleKeydown(event: KeyboardEvent) {
		if (!shortcut || disabled || event.metaKey || event.ctrlKey || event.altKey) return;
		if (event.key.toLowerCase() !== shortcut.toLowerCase()) return;
		const target = event.target;
		if (
			target instanceof HTMLInputElement ||
			target instanceof HTMLTextAreaElement ||
			(target instanceof HTMLElement && target.isContentEditable)
		) {
			return;
		}
		event.preventDefault();
		ref?.click();
	}
</script>

<svelte:document onkeydown={handleKeydown} />

{#if href}
	<!-- eslint-disable svelte/no-navigation-without-resolve -- href is a caller-supplied prop -->
	<a
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		href={disabled ? undefined : href}
		aria-disabled={disabled}
		role={disabled ? 'link' : undefined}
		tabindex={disabled ? -1 : undefined}
		{...restProps}
	>
		{@render children?.()}
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
{:else}
	<button
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		{type}
		disabled={disabled || isLoading}
		aria-busy={isLoading || undefined}
		{onclick}
		{...restProps}
	>
		<!-- The label may shrink below its content, so a truncating label can end at the button's edge -->
		<span
			class={cn(
				'inline-flex max-w-full min-w-0 items-center justify-center gap-2',
				isLoading && 'animate-shimmer'
			)}
		>
			{@render children?.()}
			{#if shortcut}
				<!-- Touch devices have no keyboard to press it with -->
				<Kbd.Root
					variant={variant === 'default' ? 'default' : undefined}
					class="pointer-coarse:hidden"
				>
					{shortcut.toUpperCase()}
				</Kbd.Root>
			{/if}
		</span>
	</button>
{/if}
