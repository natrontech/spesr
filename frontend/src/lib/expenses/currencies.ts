import { locale } from '#lib/utils/format.ts';

// The currencies most receipts are in come first
const common = ['CHF', 'EUR', 'USD', 'GBP'];

const names = new Intl.DisplayNames(locale, { type: 'currency' });

export const currencies = [...new Set([...common, ...Intl.supportedValuesOf('currency')])].map(
	(code) => ({ value: code, label: code, description: names.of(code) })
);
