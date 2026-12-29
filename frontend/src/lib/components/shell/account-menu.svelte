<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { CurrentUser } from '#lib/api/index.ts';
	import { signOut } from '#lib/auth.ts';
	import * as Avatar from '#lib/components/ui/avatar/index.ts';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.ts';
	import * as Tooltip from '#lib/components/ui/tooltip/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, setLocale, type Locale } from '#lib/paraglide/runtime.js';
	import { cn } from '#lib/utils.ts';
	import { initials } from '#lib/utils/format.ts';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import MonitorIcon from '@lucide/svelte/icons/monitor';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';
	import { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';

	let {
		user,
		variant
	}: {
		user: CurrentUser;
		// row: the sidebar's account row; rail: the avatar at the foot of the rail; avatar: the phone top bar
		variant: 'row' | 'rail' | 'avatar';
	} = $props();

	let open = $state(false);

	const themes = [
		{ value: 'light', label: m.light(), icon: SunIcon },
		{ value: 'dark', label: m.dark(), icon: MoonIcon },
		{ value: 'system', label: m.system(), icon: MonitorIcon }
	];

	// Each language goes by its own name, so people find theirs whatever language the page is in
	const languages: { value: Locale; label: string }[] = [
		{ value: 'en', label: 'English' },
		{ value: 'de', label: 'Deutsch' }
	];

	const segment =
		'text-fg-muted data-highlighted:text-fg data-[state=checked]:bg-surface data-[state=checked]:text-fg grid cursor-pointer place-items-center rounded-xs outline-hidden transition-colors duration-(--dur-fast) data-highlighted:bg-fg/6 data-[state=checked]:shadow-xs';

	// theme.js applies the stored theme before the first paint and again when the system appearance changes
	let theme = $state(localStorage.getItem('theme') ?? 'system');

	function setTheme(value: string) {
		theme = value;
		if (value === 'system') localStorage.removeItem('theme');
		else localStorage.setItem('theme', value);
		const dark =
			value === 'system' ? matchMedia('(prefers-color-scheme: dark)').matches : value === 'dark';
		document.documentElement.classList.toggle('dark', dark);
	}

	let userInitials = $derived(initials(user.name));
</script>

<DropdownMenu.Root bind:open>
	<Tooltip.Root disabled={open || variant !== 'rail'}>
		<Tooltip.Trigger>
			{#snippet child({ props: tooltipProps })}
				<DropdownMenu.Trigger {...tooltipProps}>
					{#snippet child({ props })}
						<button
							{...props}
							type="button"
							aria-label={variant === 'row' ? undefined : m.account_menu()}
							class={cn(
								'focus-visible:outline-ring flex items-center rounded-sm outline-offset-[-2px] focus-visible:outline-2',
								variant === 'row' &&
									'text-fg hover:bg-fill-hover data-[state=open]:bg-fill-selected h-9 w-full gap-2.5 px-2.5 text-start text-sm transition-colors duration-(--dur-fast) active:scale-(--press-scale)',
								variant === 'rail' &&
									'hover:bg-fill-hover data-[state=open]:bg-fill-selected size-9 justify-center',
								variant === 'avatar' && 'rounded-full'
							)}
						>
							<Avatar.Root class={variant === 'avatar' ? 'size-8' : 'size-5'}>
								<Avatar.Fallback class={variant === 'avatar' ? undefined : 'text-[9px]'}>
									{userInitials}
								</Avatar.Fallback>
							</Avatar.Root>
							{#if variant === 'row'}
								<span class="min-w-0 truncate">{user.name}</span>
							{/if}
						</button>
					{/snippet}
				</DropdownMenu.Trigger>
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content side="right">{user.name}</Tooltip.Content>
	</Tooltip.Root>

	<DropdownMenu.Content
		class="bg-surface-raised w-60"
		side={variant === 'avatar' ? 'bottom' : 'top'}
		align={variant === 'avatar' ? 'end' : 'start'}
	>
		<div class="flex items-center gap-3 px-2 py-2">
			<Avatar.Root class="size-10">
				<Avatar.Fallback>{userInitials}</Avatar.Fallback>
			</Avatar.Root>
			<div class="flex min-w-0 flex-col">
				<span class="truncate text-[13px] font-medium">{user.name}</span>
				<span class="text-fg-muted truncate text-xs">{user.email}</span>
			</div>
		</div>
		<DropdownMenu.Separator />
		<div class="flex items-center justify-between gap-2 py-1 ps-2.5 pe-1">
			<span class="text-control">{m.theme()}</span>
			<DropdownMenuPrimitive.RadioGroup
				value={theme}
				onValueChange={setTheme}
				aria-label={m.theme()}
				data-segmented
				class="bg-fill-muted flex gap-0.5 rounded-sm p-0.5"
			>
				{#each themes as option (option.value)}
					<DropdownMenuPrimitive.RadioItem
						value={option.value}
						closeOnSelect={false}
						aria-label={option.label}
						title={option.label}
						class={cn(segment, 'size-7')}
					>
						<option.icon class="size-4" />
					</DropdownMenuPrimitive.RadioItem>
				{/each}
			</DropdownMenuPrimitive.RadioGroup>
		</div>
		<div class="flex items-center justify-between gap-2 py-1 ps-2.5 pe-1">
			<span class="text-control">{m.language()}</span>
			<DropdownMenuPrimitive.RadioGroup
				value={getLocale()}
				onValueChange={(value) => setLocale(value as Locale)}
				aria-label={m.language()}
				data-segmented
				class="bg-fill-muted flex gap-0.5 rounded-sm p-0.5"
			>
				{#each languages as option (option.value)}
					<DropdownMenuPrimitive.RadioItem
						value={option.value}
						closeOnSelect={false}
						class={cn(segment, 'text-control h-7 px-2')}
					>
						{option.label}
					</DropdownMenuPrimitive.RadioItem>
				{/each}
			</DropdownMenuPrimitive.RadioGroup>
		</div>
		<DropdownMenu.Separator />
		<DropdownMenu.Item onclick={() => signOut().then(() => goto(resolve('/auth/login')))}>
			<LogOutIcon />
			{m.sign_out()}
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
