import type { Rates } from '#lib/api/index.ts';

// Reads an amount as people type it into hundredths, or returns undefined when it isn't clearly one
export function parseAmount(text: string): number | undefined {
	// Swiss amounts group thousands with an apostrophe, and German keyboards have a comma on the number pad
	const amount = text.replace(/[\s'’]/g, '').replace(',', '.');
	if (!/^\d{1,9}(\.\d{1,2})?$/.test(amount)) return undefined;
	return Math.round(Number(amount) * 100) || undefined;
}

export const amountText = (hundredths: number) => (hundredths / 100).toFixed(2);

// What an amount in another currency is in hundredths of Swiss francs, or undefined when the feed has no rate for it
export function toChf(amount: number, currency: string, rates: Rates): number | undefined {
	const rate = rates.rates.find((rate) => rate.currency === currency);
	return rate && Math.round((amount * rate.chf) / rate.units);
}

// Whether an amount is 67.xx or xx.67, which the form celebrates
export const isSixSeven = (hundredths: number) =>
	Math.floor(hundredths / 100) === 67 || hundredths % 100 === 67;
