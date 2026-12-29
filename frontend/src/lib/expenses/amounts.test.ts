import { expect, test } from 'vitest';
import { isSixSeven, parseAmount, toChf } from './amounts';

test.each([
	['12', 1200],
	['12.5', 1250],
	['12,50', 1250],
	["1'234.55", 123455],
	['1 234,55', 123455],
	['19.99', 1999],
	// A thousands separator that could also be a decimal one is left to the person
	['1,234', undefined],
	['1,234.50', undefined],
	['0.00', undefined],
	['-5', undefined],
	['', undefined]
])('reads %j as %j hundredths', (text, hundredths) => {
	expect(parseAmount(text)).toBe(hundredths);
});

test('converts with the units a rate is for', () => {
	const rates = {
		date: '2026-12-18',
		rates: [
			{ currency: 'EUR', units: 1, chf: 0.93276 },
			{ currency: 'JPY', units: 100, chf: 0.55012 }
		]
	};
	expect(toChf(4250, 'EUR', rates)).toBe(3964);
	expect(toChf(250000, 'JPY', rates)).toBe(1375);
	expect(toChf(100, 'XAF', rates)).toBeUndefined();
});

test.each([
	[6700, true],
	[6799, true],
	[1267, true],
	[670, false],
	[16700, false],
	[6800, false]
])('knows whether %j hundredths are a six seven', (hundredths, expected) => {
	expect(isSixSeven(hundredths)).toBe(expected);
});
