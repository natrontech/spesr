import { expect, test } from 'vitest';
import { dayRange } from './periods.ts';

test('a month and a year end on their last day', () => {
	expect(dayRange('2028-02')).toEqual({ from: '2028-02-01', to: '2028-02-29' });
	expect(dayRange('2026')).toEqual({ from: '2026-01-01', to: '2026-12-31' });
});
