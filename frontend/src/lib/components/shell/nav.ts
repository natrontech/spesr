import ReceiptTextIcon from '@lucide/svelte/icons/receipt-text';
import SettingsIcon from '@lucide/svelte/icons/settings';
import UsersIcon from '@lucide/svelte/icons/users';

export type NavItem = { title: string; url: string; icon: typeof UsersIcon };

export const navigation = (finance: boolean): NavItem[] => [
	{ title: 'Your expenses', url: '/', icon: ReceiptTextIcon },
	...(finance ? [{ title: 'All expenses', url: '/all-expenses', icon: UsersIcon }] : []),
	{ title: 'Settings', url: '/settings', icon: SettingsIcon }
];

// A page stays marked on the pages below it, such as the tabs of the settings
export const isActive = ({ url }: NavItem, pathname: string) =>
	pathname === url || pathname.startsWith(`${url}/`);
