import type { Expense } from '#lib/api/index.ts';
import { formatDistance, formatMoney, locale } from '#lib/utils/format.ts';
import { getLocalTimeZone, today } from '@internationalized/date';

// The amount as it stands on the receipt, or the distance for expenses counted in kilometres
export const amountLabel = ({ amount, currency }: Expense) =>
	currency ? formatMoney(amount, currency) : formatDistance(amount);

// A day as a heading, which names the year only when it isn't the current one
export function dayHeading(day: string) {
	const now = today(getLocalTimeZone());
	if (day === now.toString()) return 'Today';
	if (day === now.subtract({ days: 1 }).toString()) return 'Yesterday';
	return new Date(day).toLocaleDateString(locale, {
		weekday: 'short',
		month: 'short',
		day: 'numeric',
		year: day.startsWith(`${now.year}-`) ? undefined : 'numeric',
		timeZone: 'UTC'
	});
}
