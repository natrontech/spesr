import { apiAs } from './utils.ts';

// Adds what every expense needs to the empty database
export default async function setup() {
	const fiona = await apiAs('fiona');
	for (const data of [
		{ name: 'Meals', unit: 'CHF' },
		{ name: 'Car', unit: 'km' }
	]) {
		await fiona.post('/api/expense-types', { data, failOnStatusCode: true });
	}
	await fiona.post('/api/customers', { data: { name: 'Example Ltd' }, failOnStatusCode: true });
}
