import type { Expense } from '#lib/api/index.ts';
import { formatDistance, formatMoney } from '#lib/utils/format.ts';

// The amount as it stands on the receipt, or the distance for expenses counted in kilometres
export const amountLabel = ({ amount, currency }: Expense) =>
	currency ? formatMoney(amount, currency) : formatDistance(amount);
