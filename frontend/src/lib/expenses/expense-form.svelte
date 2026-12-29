<script lang="ts">
	import { onMount } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import {
		api,
		call,
		type Customer,
		type Expense,
		type ExpenseType,
		type Rates,
		type Suggestion
	} from '#lib/api/index.ts';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.ts';
	import { DatePicker } from '#lib/components/ui/date-picker/index.ts';
	import * as Field from '#lib/components/ui/field/index.ts';
	import { Input } from '#lib/components/ui/input/index.ts';
	import { SearchableSelect } from '#lib/components/ui/searchable-select/index.ts';
	import * as Sheet from '#lib/components/ui/sheet/index.ts';
	import { Switch } from '#lib/components/ui/switch/index.ts';
	import { Textarea } from '#lib/components/ui/textarea/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { prepareReceipt } from '#lib/receipts/prepare.ts';
	import ReceiptPicker from '#lib/receipts/receipt-picker.svelte';
	import ReceiptPreview from '#lib/receipts/receipt-preview.svelte';
	import { formatDay, formatMoney } from '#lib/utils/format.ts';
	import { showError } from '#lib/utils/notifications.ts';
	import { getLocalTimeZone, today } from '@internationalized/date';
	import SparklesIcon from '@lucide/svelte/icons/sparkles';
	import { amountText, parseAmount, toChf } from './amounts.ts';
	import { currencies } from './currencies.ts';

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
		).catch((error) => showError(m.failed_to_load_the_receipt(), error));
		if (file && receipt?.id === id) receipt = { id, file: file as Blob };
	});

	async function attach(picked: File) {
		let file: Blob;
		try {
			file = await prepareReceipt(picked);
		} catch {
			showError(m.this_file_cant_be_a_receipt(), new Error(m.use_a_photo_or_a_pdf()));
			return;
		}

		// The form shows right away, while the receipt is still on its way
		started = true;
		reading = false;
		unreadable = false;
		receipt = { file };
		const current = receipt;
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
			if (receipt === current) receipt = undefined;
			showError(m.failed_to_upload_the_receipt(), error);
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
		started = true;
		draft.date = today(getLocalTimeZone()).toString();
	}

	function removeReceipt() {
		receipt = undefined;
		reading = false;
		unreadable = false;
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

	const errors = $derived({
		date: !draft.date && m.pick_a_date(),
		typeId: !draft.typeId && m.choose_an_expense_type(),
		customerId: !draft.customerId && m.choose_a_customer(),
		amount: !amount && m.enter_an_amount_like_12_50(),
		amountChf: foreign && !amountChf && m.enter_an_amount_like_12_50()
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
			showError(m.failed_to_add_the_customer(), error);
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
			showError(m.failed_to_save_the_expense(), error);
		} finally {
			saving = false;
		}
	}
</script>

{#snippet note(name: keyof typeof errors | 'description' | 'currency')}
	{const error = $derived(name in errors && errors[name as keyof typeof errors])}
	{#if submitted && error}
		<Field.Error>{error}</Field.Error>
	{:else if fromReceipt.has(name)}
		<Field.Description class="flex items-center gap-1.5">
			<SparklesIcon class="size-3" />
			{m.from_the_receipt_please_check()}
		</Field.Description>
	{/if}
{/snippet}

{#if !started}
	<Sheet.Header>
		<Sheet.Title>{m.add_expense()}</Sheet.Title>
		<Sheet.Description>
			{readsReceipts ? m.start_with_the_receipt_reads() : m.start_with_the_receipt()}
		</Sheet.Description>
	</Sheet.Header>
	<div class="flex min-h-0 flex-1 flex-col gap-3 px-6 pt-2 pb-6">
		<ReceiptPicker onpick={attach} class="min-h-0 flex-1 flex-col" />
		<Button variant="ghost" onclick={continueWithout}>{m.continue_without_receipt()}</Button>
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
			<Sheet.Title>{initial ? m.edit_expense() : m.add_expense()}</Sheet.Title>
			<Sheet.Description aria-live="polite">
				{#if reading}
					<span class="animate-shimmer">{m.reading_the_receipt()}</span>
				{:else if unreadable}
					{m.the_receipt_couldnt_be_read()}
				{:else if fromReceipt.size}
					{m.the_receipt_is_read()}
				{:else}
					{m.fill_in_the_expense()}
				{/if}
			</Sheet.Description>
		</Sheet.Header>
		<div class="flex min-h-0 flex-1 max-lg:flex-col-reverse">
			<div class="flex min-h-0 w-full flex-1 flex-col lg:max-w-md">
				<Sheet.Body>
					<Field.Group>
						<div class="grid grid-cols-[minmax(0,1fr)_7rem] gap-4">
							<Field.Field>
								<Field.Label for="amount">
									{distance ? m.distance_in_kilometres() : m.amount()}
								</Field.Label>
								<Input
									id="amount"
									inputmode="decimal"
									autocomplete="off"
									placeholder="0.00"
									aria-invalid={submitted && !!errors.amount}
									bind:value={() => draft.amount, (value) => edit('amount', value)}
								/>
							</Field.Field>
							{#if !distance}
								<Field.Field>
									<Field.Label for="currency">{m.currency()}</Field.Label>
									<SearchableSelect
										id="currency"
										items={currencies}
										bind:value={() => draft.currency, (value) => edit('currency', value)}
									/>
								</Field.Field>
							{/if}
							<div class="col-span-2 -mt-2 empty:hidden">
								{@render note('amount')}
								<!-- One hint covers both fields, unless the person entered the amount and only the currency is from the receipt -->
								{#if !fromReceipt.has('amount')}{@render note('currency')}{/if}
							</div>
						</div>

						{#if foreign}
							<Field.Field>
								<Field.Label for="amount-chf">{m.amount_in_chf()}</Field.Label>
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
										{m.exchange_rate({
											foreign: formatMoney(rate.units * 100, rate.currency),
											chf: rate.chf.toFixed(4),
											date: formatDay(rates.date)
										})}
									</Field.Description>
									{#if convertedChf && convertedChf !== amountChf}
										<Button
											variant="outline"
											size="sm"
											class="w-fit!"
											onclick={() => edited.delete('amountChf')}
										>
											{m.use_amount({ amount: formatMoney(convertedChf, 'CHF') })}
										</Button>
									{/if}
								{:else if rates || ratesFailed}
									<Field.Description>{m.no_exchange_rate()}</Field.Description>
								{/if}
								{@render note('amountChf')}
							</Field.Field>
						{/if}

						<Field.Field>
							<Field.Label for="date">{m.date()}</Field.Label>
							<DatePicker id="date" bind:value={() => draft.date, (value) => edit('date', value)} />
							{@render note('date')}
						</Field.Field>

						<Field.Field>
							<Field.Label for="type">{m.expense_type()}</Field.Label>
							<SearchableSelect
								id="type"
								items={types.map(({ id, name }) => ({ value: id, label: name }))}
								placeholder={m.choose_an_expense_type()}
								bind:value={() => draft.typeId, (value) => edit('typeId', value)}
							/>
							{@render note('typeId')}
						</Field.Field>

						<Field.Field>
							<Field.Label for="customer">{m.customer()}</Field.Label>
							<SearchableSelect
								id="customer"
								items={customerItems}
								placeholder={m.choose_a_customer()}
								oncreate={addCustomer}
								bind:value={() => draft.customerId, (value) => edit('customerId', value)}
							/>
							{@render note('customerId')}
						</Field.Field>

						<Field.Field>
							<Field.Label for="description">{m.description()}</Field.Label>
							<Textarea
								id="description"
								rows={2}
								maxlength={2000}
								bind:value={() => draft.description, (value) => edit('description', value)}
							/>
							{@render note('description')}
						</Field.Field>

						<Field.Field orientation="horizontal">
							<Switch id="company-card" bind:checked={draft.companyCard} />
							<Field.Label for="company-card">{m.paid_with_the_company_card()}</Field.Label>
						</Field.Field>

						{#if !receipt}
							<Field.Field>
								<Field.Title>{m.receipt()}</Field.Title>
								<ReceiptPicker onpick={attach} class="py-6" />
							</Field.Field>
						{/if}
					</Field.Group>
				</Sheet.Body>
			</div>
			{#if receipt}
				<div
					data-receipt
					class="flex min-h-0 flex-1 flex-col border-b max-lg:h-52 max-lg:flex-none lg:border-s lg:border-b-0"
				>
					{#if receipt.file}
						{#key receipt.file}<ReceiptPreview file={receipt.file} />{/key}
					{/if}
				</div>
			{/if}
		</div>
		<Sheet.Footer>
			{#if receipt}
				<Button variant="ghost" class="me-auto" onclick={removeReceipt}>
					{m.remove_receipt()}
				</Button>
			{/if}
			<Sheet.Close class={buttonVariants({ variant: 'ghost' })}>{m.cancel()}</Sheet.Close>
			<Button type="submit" isLoading={saving || uploading}>{m.save()}</Button>
		</Sheet.Footer>
	</form>
{/if}
