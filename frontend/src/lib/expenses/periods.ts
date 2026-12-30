import { formatMonth } from '#lib/utils/format.ts';
import { getLocalTimeZone, parseDate, startOfMonth, today } from '@internationalized/date';

// A period is one of these two, a year as yyyy, or a month as yyyy-mm
export const recent = 'recent';
export const all = 'all';

export const thisMonth = startOfMonth(today(getLocalTimeZone()));

const isYear = (period: string) => /^\d{4}$/.test(period);

export function periodLabel(period: string) {
	if (period === recent) return 'Last 12 months';
	if (period === all) return 'All time';
	return isYear(period) ? period : formatMonth(period);
}

export function dayRange(period: string): { from?: string; to?: string } {
	if (period === all) return {};
	if (period === recent) return { from: thisMonth.subtract({ months: 11 }).toString() };
	if (isYear(period)) return { from: `${period}-01-01`, to: `${period}-12-31` };
	const start = parseDate(`${period}-01`);
	return { from: start.toString(), to: start.add({ months: 1, days: -1 }).toString() };
}
