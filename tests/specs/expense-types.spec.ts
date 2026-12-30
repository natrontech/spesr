import { expect, signIn, test } from '../utils.ts';

test('keeps showing the edited expense type while the dialog closes', async ({ page }) => {
	await signIn(page, 'fiona', '/settings/expense-types');
	await page.getByRole('button', { name: 'Car' }).click();
	const dialog = page.getByRole('dialog', { name: 'Edit expense type' });
	await expect(dialog.getByLabel('Name')).toHaveValue('Car');

	// Collect every text and name the dialog shows until it is gone, because the closing animation is too short to catch otherwise
	const shown = dialog.evaluate(
		(element) =>
			new Promise<string[]>((resolve) => {
				const seen = new Set<string>();
				const look = () => {
					if (!element.isConnected) return resolve([...seen]);
					const name = element.querySelector<HTMLInputElement>('#name')!.value;
					const unit = element.querySelector('#unit')!.textContent.trim();
					seen.add(
						[element.querySelector('[role=heading]')!.textContent.trim(), name, unit].join(', ')
					);
					requestAnimationFrame(look);
				};
				look();
			})
	);
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	expect(await shown).toEqual(['Edit expense type, Car, Kilometres']);

	// The next dialog starts out empty again
	await page.getByRole('button', { name: 'Add expense type' }).click();
	await expect(
		page.getByRole('dialog', { name: 'Add expense type' }).getByLabel('Name')
	).toHaveValue('');
});
