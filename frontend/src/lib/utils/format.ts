export const locale = 'en-US';

// Days come as yyyy-mm-dd, which Date reads as midnight in UTC
const dayFormatter = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'UTC' });
const monthFormatter = new Intl.DateTimeFormat(locale, {
	month: 'long',
	year: 'numeric',
	timeZone: 'UTC'
});
const distanceFormatter = new Intl.NumberFormat(locale, {
	style: 'unit',
	unit: 'kilometer',
	maximumFractionDigits: 2
});

export const formatDay = (day: string) => dayFormatter.format(new Date(day));

export const formatMonth = (month: string) => monthFormatter.format(new Date(month));

// Money and distances are whole hundredths everywhere but on the screen
export const formatMoney = (hundredths: number, currency: string) =>
	new Intl.NumberFormat(locale, { style: 'currency', currency }).format(hundredths / 100);

// An amount in francs without the currency, for lists where francs go without saying
export const formatFrancs = (hundredths: number) =>
	(hundredths / 100).toLocaleString(locale, { minimumFractionDigits: 2 });

export const formatDistance = (hundredths: number) => distanceFormatter.format(hundredths / 100);

// The first letters of a name's first two words
export const initials = (name: string) =>
	name
		.split(/\s+/)
		.filter((part) => /^\p{L}/u.test(part))
		.slice(0, 2)
		.map((part) => part[0].toUpperCase())
		.join('');
