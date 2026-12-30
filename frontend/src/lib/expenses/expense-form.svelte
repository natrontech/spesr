<script lang="ts">
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { blur } from 'svelte/transition';
	import {
		api,
		call,
		type Customer,
		type Expense,
		type ExpenseType,
		type Rates,
		type Suggestion
	} from '#lib/api/index.ts';
	import ThinkingOrb from '#lib/components/thinking-orb.svelte';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.ts';
	import { DatePicker } from '#lib/components/ui/date-picker/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { SearchableSelect } from '#lib/components/ui/searchable-select/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import { Switch } from '#lib/components/ui/switch/index.ts';
	import { Textarea } from '#lib/components/ui/textarea/index.ts';
	import { prepareReceipt } from '#lib/receipts/prepare.ts';
	import ReceiptPicker from '#lib/receipts/receipt-picker.svelte';
	import ReceiptPreview from '#lib/receipts/receipt-preview.svelte';
	import { formatDay, formatMoney } from '#lib/utils/format.ts';
	import { morph } from '#lib/utils/morph.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import { getLocalTimeZone, startOfMonth, today } from '@internationalized/date';
	import { amountText, isSixSeven, parseAmount, toChf } from './amounts.ts';
	import { currencies } from './currencies.ts';
	import SixSeven from './six-seven.svelte';

	interface Props {
		// The expense to edit, or undefined for a new one
		expense?: Expense;
		customers: Customer[];
		types: ExpenseType[];
		readsReceipts: boolean;
		onsaved: () => void;
	}

	let { expense, customers, types, readsReceipts, onsaved }: Props = $props();

	// The sheet creates a form of its own for every expense
	// svelte-ignore state_referenced_locally
	const initial = expense;

	let draft = $state({
		customerId: initial?.customer.id ?? '',
		typeId: initial?.type.id ?? '',
		date: initial?.date ?? '',
		description: initial?.description ?? '',
		amount: initial ? amountText(initial.amount) : '',
		currency: initial?.currency ?? 'CHF',
		amountChf: initial?.amountChf ? amountText(initial.amountChf) : '',
		companyCard: initial?.companyCard ?? false
	});
	type FieldName = keyof typeof draft;

	// What the person entered stays, whatever the receipt or the exchange rate says later
	const edited = new SvelteSet<FieldName>(initial ? (Object.keys(draft) as FieldName[]) : []);
	const fromReceipt = new SvelteSet<FieldName>();

	function edit<Name extends FieldName>(name: Name, value: (typeof draft)[Name]) {
		draft[name] = value;
		edited.add(name);
		fromReceipt.delete(name);
	}

	// A new expense asks for the receipt before it shows the form
	let started = $state(!!initial);
	let receipt = $state.raw<{ id?: string; file?: Blob } | undefined>(initial?.receipt);
	let reading = $state(false);
	let unreadable = $state(false);
	let saving = $state(false);
	let submitted = $state(false);

	const uploading = $derived(!!receipt && !receipt.id);

	// An expense that already has a receipt shows it as well
	onMount(async () => {
		const id = initial?.receipt?.id;
		if (!id) return;
		const file = await call(
			api.GET('/api/receipts/{id}/file', { params: { path: { id } }, parseAs: 'blob' })
		).catch((error) => showError('Failed to load the receipt', error));
		if (file && receipt?.id === id) receipt = { id, file: file as Blob };
	});

	async function attach(picked: File) {
		let file: Blob;
		try {
			file = await prepareReceipt(picked);
		} catch {
			showError(
				'This file can’t be opened',
				new Error('Use a photo, such as a JPEG or PNG, or a PDF.')
			);
			return;
		}

		// The form shows right away, while the receipt is still on its way
		const current = { file };
		await morph(() => {
			started = true;
			reading = false;
			unreadable = false;
			receipt = current;
		});
		let id: string;
		try {
			const created = await call(
				api.POST('/api/receipts', {
					params: { query: { filename: picked.name.slice(-255) } },
					// The type of the generated body is a string, although the API takes any bytes
					body: file as unknown as string,
					bodySerializer: (body) => body,
					headers: { 'Content-Type': 'application/octet-stream' }
				})
			);
			id = created.id;
		} catch (error) {
			if (receipt === current) removeReceipt();
			showError('Failed to upload the receipt', error);
			return;
		}
		// The person may have picked another receipt in the meantime
		if (receipt !== current) return;
		receipt = { id, file };

		// Every field of an existing expense counts as entered, so there is nothing to fill in
		if (readsReceipts && !initial) await read(id);
	}

	async function read(id: string) {
		reading = true;
		try {
			const suggestion = await call(
				api.POST('/api/receipts/{id}/extract', { params: { path: { id } } })
			);
			if (receipt?.id === id) fill(suggestion);
		} catch {
			if (receipt?.id === id) unreadable = true;
		} finally {
			if (receipt?.id === id) reading = false;
		}
	}

	function fill({ date, amount, currency, typeId, description }: Suggestion) {
		const values = {
			date,
			amount: amount && amountText(amount),
			currency,
			typeId,
			description
		};
		for (const [name, value] of Object.entries(values) as [keyof typeof values, string][]) {
			if (!value || edited.has(name)) continue;
			draft[name] = value;
			fromReceipt.add(name);
		}
		unreadable = !fromReceipt.size;
	}

	function continueWithout() {
		morph(() => {
			started = true;
			draft.date = today(getLocalTimeZone()).toString();
		});
	}

	function removeReceipt() {
		morph(() => {
			receipt = undefined;
			reading = false;
			unreadable = false;
		});
	}

	const distance = $derived(types.find((type) => type.id === draft.typeId)?.unit === 'km');
	const foreign = $derived(!distance && draft.currency !== 'CHF');
	const amount = $derived(parseAmount(draft.amount));

	let rates = $state.raw<Rates>();
	let ratesFailed = $state(false);

	$effect(() => {
		if (!foreign || !draft.date) return;
		let outdated = false;
		rates = undefined;
		ratesFailed = false;
		call(api.GET('/api/rates/{date}', { params: { path: { date: draft.date } } })).then(
			(value) => {
				if (!outdated) rates = value;
			},
			() => {
				if (!outdated) ratesFailed = true;
			}
		);
		return () => {
			outdated = true;
		};
	});

	const rate = $derived(rates?.rates.find((rate) => rate.currency === draft.currency));
	const convertedChf = $derived(
		foreign && amount && rates ? toChf(amount, draft.currency, rates) : undefined
	);
	// The CHF amount follows the rate until the person enters another one
	const amountChfText = $derived(
		edited.has('amountChf') ? draft.amountChf : convertedChf ? amountText(convertedChf) : ''
	);
	const amountChf = $derived(parseAmount(amountChfText));

	const firstDay = startOfMonth(today(getLocalTimeZone()));
	// An expense that already is in a past month can keep its date
	const pastMonth = $derived(draft.date < firstDay.toString() && draft.date !== initial?.date);

	const errors = $derived({
		date:
			(!draft.date && 'Pick a date') ||
			(pastMonth && 'Past months are closed, so pick a date in this month'),
		typeId: !draft.typeId && 'Choose an expense type',
		customerId: !draft.customerId && 'Choose a customer',
		amount: !amount && 'Enter an amount like 12.50',
		amountChf: foreign && !amountChf && 'Enter an amount like 12.50'
	});

	let addedCustomers = $state<Customer[]>([]);
	const customerItems = $derived(
		[...addedCustomers, ...customers].map(({ id, name }) => ({ value: id, label: name }))
	);

	async function addCustomer(name: string) {
		try {
			const customer = await call(api.POST('/api/customers', { body: { name } }));
			addedCustomers.push(customer);
			edit('customerId', customer.id);
		} catch (error) {
			showError('Failed to add the customer', error);
		}
	}

	async function save() {
		submitted = true;
		if (!amount || Object.values(errors).some(Boolean)) return;

		const body = {
			customerId: draft.customerId,
			typeId: draft.typeId,
			date: draft.date,
			description: draft.description,
			amount,
			currency: distance ? undefined : draft.currency,
			amountChf: foreign ? amountChf : undefined,
			companyCard: draft.companyCard,
			receiptId: receipt?.id
		};
		saving = true;
		try {
			await call(
				initial
					? api.PUT('/api/expenses/{id}', { params: { path: { id: initial.id } }, body })
					: api.POST('/api/expenses', { body })
			);
			onsaved();
		} catch (error) {
			showError('Failed to save the expense', error);
		} finally {
			saving = false;
		}
	}
</script>

{#snippet problem(name: keyof typeof errors)}
	<!-- A receipt from a past month shows its error right away, before the person fills in the rest -->
	{#if errors[name] && (submitted || fromReceipt.has(name))}
		<Field.Error>{errors[name]}</Field.Error>
	{/if}
{/snippet}

{#if !started}
	<Sheet.Header>
		<Sheet.Title>Add expense</Sheet.Title>
		<Sheet.Description>
			{readsReceipts
				? 'Start with the receipt, and Spesr fills in what it says.'
				: 'Start with the receipt, if you have one.'}
		</Sheet.Description>
	</Sheet.Header>
	<div
		data-start
		class="flex min-h-0 flex-1 flex-col gap-3 px-6 pt-2 pb-[calc(--spacing(6)+env(safe-area-inset-bottom))]"
	>
		<ReceiptPicker
			onpick={attach}
			class="[view-transition-name:receipt] max-sm:h-32 sm:min-h-0 sm:flex-1 sm:flex-col"
		/>
		<Button variant="ghost" onclick={continueWithout}>Continue without receipt</Button>
	</div>
{:else}
	<!-- The receipt picker is gone by now, and focusing the first field instead would open the keyboard of a phone -->
	<form
		tabindex="-1"
		{@attach (form) => form.focus()}
		class="flex min-h-0 flex-1 flex-col outline-none"
		onsubmit={(event) => {
			event.preventDefault();
			save();
		}}
	>
		<Sheet.Header>
			<Sheet.Title>{initial ? 'Edit expense' : 'Add expense'}</Sheet.Title>
			<Sheet.Description aria-live="polite">
				{#if unreadable}
					The receipt couldn’t be read, so please fill in the form yourself.
				{:else if reading || fromReceipt.size}
					<!-- The orb is taller than the text, and the negative margin keeps the header from growing with it -->
					<span class="-my-px flex items-center gap-1.5">
						<ThinkingOrb paused={!reading} />
						<!-- Both texts share one place, so one dissolves into the other -->
						<span class="grid *:[grid-area:1/1]">
							{#if reading}
								<span class="animate-shimmer" out:blur={{ amount: 3, duration: 250 }}>
									Reading the receipt…
								</span>
							{:else}
								<span in:blur={{ amount: 3, duration: 400 }}>
									Filled in from the receipt, please check.
								</span>
							{/if}
						</span>
					</span>
				{:else}
					Fill in what you paid and who it was for.
				{/if}
			</Sheet.Description>
		</Sheet.Header>
		<div class="flex min-h-0 flex-1 max-lg:flex-col-reverse">
			<div class={['flex min-h-0 w-full flex-1 flex-col', receipt && 'lg:max-w-md']}>
				<Sheet.Body>
					<Field.Group>
						<Field.Field>
							<Field.Label for="amount">
								{distance ? 'Distance in km' : 'Amount'}
							</Field.Label>
							<!-- The amount and its currency look like one field, and the focused half shows its whole border -->
							<div class="flex *:focus-visible:z-10">
								<Input
									id="amount"
									inputmode="decimal"
									autocomplete="off"
									placeholder="0.00"
									class={['relative', !distance && 'rounded-e-none']}
									aria-invalid={submitted && !!errors.amount}
									bind:value={() => draft.amount, (value) => edit('amount', value)}
								/>
								{#if !distance}
									<SearchableSelect
										aria-label="Currency"
										items={currencies}
										class="border-s-border text-fg-muted relative -ms-px w-24 shrink-0 rounded-s-none"
										bind:value={() => draft.currency, (value) => edit('currency', value)}
									/>
								{/if}
							</div>
							{@render problem('amount')}
						</Field.Field>

						{#if foreign}
							<Field.Field>
								<Field.Label for="amount-chf">Amount in CHF</Field.Label>
								<Input
									id="amount-chf"
									inputmode="decimal"
									autocomplete="off"
									placeholder="0.00"
									aria-invalid={submitted && !!errors.amountChf}
									bind:value={() => amountChfText, (value) => edit('amountChf', value)}
								/>
								{#if rates && rate}
									<Field.Description>
										{formatMoney(rate.units * 100, rate.currency)} = CHF {rate.chf.toFixed(4)}, rate
										of {formatDay(rates.date)}
									</Field.Description>
									{#if convertedChf && convertedChf !== amountChf}
										<Button
											variant="outline"
											size="sm"
											class="w-fit!"
											onclick={() => edited.delete('amountChf')}
										>
											Use {formatMoney(convertedChf, 'CHF')}
										</Button>
									{/if}
								{:else if rates || ratesFailed}
									<Field.Description>
										There is no exchange rate for this day, so enter the CHF amount yourself.
									</Field.Description>
								{/if}
								{@render problem('amountChf')}
							</Field.Field>
						{/if}

						<div class="grid grid-cols-2 gap-4">
							<Field.Field>
								<Field.Label for="date">Date</Field.Label>
								<DatePicker
									id="date"
									min={firstDay}
									bind:value={() => draft.date, (value) => edit('date', value)}
								/>
								{@render problem('date')}
							</Field.Field>

							<Field.Field>
								<Field.Label for="type">Expense type</Field.Label>
								<SearchableSelect
									id="type"
									items={types.map(({ id, name }) => ({ value: id, label: name }))}
									placeholder="Choose a type"
									bind:value={() => draft.typeId, (value) => edit('typeId', value)}
								/>
								{@render problem('typeId')}
							</Field.Field>
						</div>

						<Field.Field>
							<Field.Label for="customer">Customer</Field.Label>
							<SearchableSelect
								id="customer"
								items={customerItems}
								placeholder="Choose a customer"
								oncreate={addCustomer}
								bind:value={() => draft.customerId, (value) => edit('customerId', value)}
							/>
							{@render problem('customerId')}
						</Field.Field>

						<Field.Field>
							<Field.Label for="description">Description</Field.Label>
							<Textarea
								id="description"
								rows={2}
								maxlength={2000}
								bind:value={() => draft.description, (value) => edit('description', value)}
							/>
						</Field.Field>

						<Field.Field orientation="horizontal">
							<Switch id="company-card" bind:checked={draft.companyCard} />
							<Field.Label for="company-card">Paid with the company card</Field.Label>
						</Field.Field>

						{#if !receipt}
							<Field.Field>
								<Field.Title>Receipt</Field.Title>
								<ReceiptPicker onpick={attach} class="py-6" />
							</Field.Field>
						{/if}
					</Field.Group>
				</Sheet.Body>
			</div>
			{#if receipt}
				<div
					data-receipt
					class="flex min-h-0 flex-1 flex-col border-b [view-transition-name:receipt] max-lg:h-52 max-lg:flex-none lg:border-s lg:border-b-0"
				>
					{#if receipt.file}
						{#key receipt.file}
							<!-- The receipt only appears once the panel around it has almost stopped moving -->
							<div
								class="flex min-h-0 flex-1 flex-col transition-opacity delay-(--dur-base) duration-(--dur-slow) ease-out starting:opacity-0"
							>
								<ReceiptPreview file={receipt.file} />
							</div>
						{/key}
					{/if}
				</div>
			{/if}
		</div>
		<Sheet.Footer>
			{#if receipt}
				<Button variant="ghost" class="me-auto" onclick={removeReceipt}>Remove receipt</Button>
			{/if}
			<Sheet.Close class={buttonVariants({ variant: 'ghost' })}>Cancel</Sheet.Close>
			<Button type="submit" isLoading={saving || uploading}>Save</Button>
		</Sheet.Footer>
	</form>
	{#if amount && isSixSeven(amount)}<SixSeven />{/if}
{/if}
