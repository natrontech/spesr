import { m } from '#lib/paraglide/messages.js';
import { formatMonth } from '#lib/utils/format.ts';
import { getLocalTimeZone, parseDate, startOfMonth, today } from '@internationalized/date';

export const recent = 'recent';
export const all = 'all';

const thisMonth = startOfMonth(today(getLocalTimeZone()));

// The last twelve months, everything, and single months as yyyy-mm
export const periods = [
	{ value: recent, label: m.last_12_months() },
	{ value: all, label: m.all_time() },
	...Array.from({ length: 24 }, (_, months) => {
		const month = thisMonth.subtract({ months }).toString();
		return { value: month.slice(0, 7), label: formatMonth(month) };
	})
];

export function dayRange(period: string): { from?: string; to?: string } {
	if (period === all) return {};
	if (period === recent) return { from: thisMonth.subtract({ months: 11 }).toString() };
	const start = parseDate(`${period}-01`);
	return { from: start.toString(), to: start.add({ months: 1, days: -1 }).toString() };
}
