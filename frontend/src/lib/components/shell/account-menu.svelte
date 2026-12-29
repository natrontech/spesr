<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { CurrentUser } from '#lib/api/index.ts';
	import { signOut } from '#lib/auth.ts';
	import * as Avatar from '#lib/components/ui/avatar/index.ts';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.ts';
	import { initials } from '#lib/utils/format.ts';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import MonitorIcon from '@lucide/svelte/icons/monitor';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';
	import { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';

	let { user }: { user: CurrentUser } = $props();

	const themes = [
		{ value: 'light', label: 'Light', icon: SunIcon },
		{ value: 'dark', label: 'Dark', icon: MoonIcon },
		{ value: 'system', label: 'System', icon: MonitorIcon }
	];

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

<DropdownMenu.Root>
	<DropdownMenu.Trigger
		class="focus-visible:outline-ring rounded-full focus-visible:outline-2 focus-visible:outline-offset-2"
		aria-label="Account menu"
	>
		<Avatar.Root class="size-8">
			<Avatar.Fallback>{userInitials}</Avatar.Fallback>
		</Avatar.Root>
	</DropdownMenu.Trigger>

	<DropdownMenu.Content class="bg-surface-raised w-60" align="end">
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
			<span class="text-control">Theme</span>
			<DropdownMenuPrimitive.RadioGroup
				value={theme}
				onValueChange={setTheme}
				aria-label="Theme"
				data-segmented
				class="bg-fill-muted flex gap-0.5 rounded-sm p-0.5"
			>
				{#each themes as option (option.value)}
					<DropdownMenuPrimitive.RadioItem
						value={option.value}
						closeOnSelect={false}
						aria-label={option.label}
						title={option.label}
						class="text-fg-muted data-highlighted:text-fg data-[state=checked]:bg-surface data-[state=checked]:text-fg grid cursor-pointer place-items-center rounded-xs outline-hidden transition-colors duration-(--dur-fast) data-highlighted:bg-fg/6 data-[state=checked]:shadow-xs size-7"
					>
						<option.icon class="size-4" />
					</DropdownMenuPrimitive.RadioItem>
				{/each}
			</DropdownMenuPrimitive.RadioGroup>
		</div>
		<DropdownMenu.Separator />
		<DropdownMenu.Item onclick={() => signOut().then(() => goto(resolve('/auth/login')))}>
			<LogOutIcon />
			Sign out
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>
