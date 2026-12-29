import BuildingIcon from '@lucide/svelte/icons/building-2';
import ReceiptTextIcon from '@lucide/svelte/icons/receipt-text';
import TagsIcon from '@lucide/svelte/icons/tags';

export type NavItem = { title: string; url: string; icon: typeof TagsIcon };

export const navigation = (finance: boolean): NavItem[] => [
	{ title: 'Expenses', url: '/', icon: ReceiptTextIcon },
	{ title: 'Customers', url: '/customers', icon: BuildingIcon },
	...(finance ? [{ title: 'Expense types', url: '/expense-types', icon: TagsIcon }] : [])
];
