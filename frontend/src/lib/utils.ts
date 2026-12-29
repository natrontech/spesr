import { clsx, type ClassValue } from 'clsx';
import { extendTailwindMerge } from 'tailwind-merge';

// The type scale defines text-* sizes that tailwind-merge would otherwise read as text colors and drop
const twMerge = extendTailwindMerge({
	extend: {
		classGroups: {
			'font-size': [
				{
					text: [
						'display-l',
						'display-m',
						'display-s',
						'title',
						'heading',
						'body-l',
						'body',
						'control',
						'caption',
						'micro',
						'mono',
						'mono-s',
						'code-cell'
					]
				}
			]
		}
	}
});

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// bits-ui gives its menus, popovers, tooltips and scroll areas dir="ltr" unless told otherwise
export function documentDir(): 'ltr' | 'rtl' {
	return typeof document !== 'undefined' && document.documentElement.dir === 'rtl' ? 'rtl' : 'ltr';
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, 'child'> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, 'children'> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };
