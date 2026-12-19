<script lang="ts">
	import { FAQ_ITEMS } from '#lib/data/platformData.ts';
	import { systemState } from '#lib/stores/system.svelte.ts';

	// Interactive ROI Calculator State
	let currency = $state<'USD' | 'UZS'>('USD');
	const UZS_RATE = 12850;
	let machineCount = $state(36);
	let shiftsPerDay = $state(2);
	let machineHourUsd = $state(42);
	let currentLossPct = $state(22);

	const monthlyHoursPerMachine = $derived(shiftsPerDay * 8 * 25);
	const recoveredPct = $derived(Math.round(currentLossPct * 0.44 * 10) / 10);
	const unlockedHoursMonth = $derived(
		Math.round(machineCount * monthlyHoursPerMachine * (recoveredPct / 100))
	);
	const monthlyBenefitUsd = $derived(Math.round(unlockedHoursMonth * machineHourUsd));
	const annualBenefitUsd = $derived(monthlyBenefitUsd * 12);
	const annualBenefitUzsMln = $derived(Math.round((annualBenefitUsd * UZS_RATE) / 1_000_000));
	const monthlyBenefitUzsMln = $derived(Math.round((monthlyBenefitUsd * UZS_RATE) / 1_000_000));
	const estimatedPaybackMonths = $derived(
		Math.max(2.5, Math.min(7.5, Math.round((48000 / Math.max(4000, monthlyBenefitUsd)) * 10) / 10))
	);

	const rolloutSteps = [
		{
			week: 'НЕДЕЛЯ 1',
			title: 'Инженерное обследование цеха',
			detail: 'Фиксируем парк стоек ЧПУ/ПЛК, узкие места маршрутов, складскую топологию и структуру документов 1C:ERP без остановки станков.'
		},
		{
			week: 'НЕДЕЛИ 2–3',
			title: 'Развёртывание On-Premise и подключение ПЛК',
			detail: 'Устанавливаем локальный сервер в закрытом контуре предприятия, поднимаем Go-ядро PROMSYS и подключаем телеметрию OPC-UA / FOCAS / Modbus.'
		},
		{
			week: 'НЕДЕЛИ 4–5',
			title: 'Запуск цеховых терминалов MES и адресного WMS',
			detail: 'Оснащаем рабочие посты защищёнными планшетами, настраиваем штрихкодирование тары DataMatrix и двусторонний обмен с 1C.'
		},
		{
			week: 'НЕДЕЛЯ 6',
			title: 'Включение автопланировщика APS и сдача пилота',
			detail: 'Переводим планирование смены на автоматический расчёт расписания, обучаем диспетчеров и фиксируем целевой прирост OEE.'
		}
	] as const;

	let openFaqIdx = $state<string | null>('01');
</script>

<!-- 1. Interactive Plant ROI & Payback Calculator -->
<section id="roi" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-10 flex flex-col justify-between gap-4 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					ЭКОНОМИЧЕСКИЙ ЭФФЕКТ ДЛЯ ПРЕДПРИЯТИЯ
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					КАЛЬКУЛЯТОР ОКУПАЕМОСТИ ВНЕДРЕНИЯ
				</h2>
			</div>
			<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
				Подставьте параметры вашего производства, чтобы оценить объём скрытого резерва машино-часов за счёт сокращения переналадок и простоев ожидания.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
			<!-- Left Sliders -->
			<div class="space-y-5 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-6 lg:col-span-7">
				<div>
					<div class="flex justify-between font-mono-tech text-xs">
						<label for="roi-machines" class="text-[var(--text-secondary)] uppercase">Количество станков / рабочих постов</label>
						<strong class="text-base text-[var(--accent)]">{machineCount} ед.</strong>
					</div>
					<input
						id="roi-machines"
						type="range"
						min="8"
						max="180"
						step="2"
						bind:value={machineCount}
						class="mt-2 w-full accent-[#ff3b00]"
					/>
				</div>

				<div>
					<div class="flex justify-between font-mono-tech text-xs">
						<label for="roi-shifts" class="text-[var(--text-secondary)] uppercase">Режим работы цеха (смен в сутки)</label>
						<strong class="text-base text-[var(--text-primary)]">{shiftsPerDay} смены ({shiftsPerDay * 8} ч)</strong>
					</div>
					<input
						id="roi-shifts"
						type="range"
						min="1"
						max="3"
						step="1"
						bind:value={shiftsPerDay}
						class="mt-2 w-full accent-[#ff3b00]"
					/>
				</div>

				<div>
					<div class="flex justify-between font-mono-tech text-xs">
						<label for="roi-rate" class="text-[var(--text-secondary)] uppercase">Средняя маржинальная стоимость 1 машино-часа</label>
						<strong class="text-base text-[var(--text-primary)]">${machineHourUsd} / час</strong>
					</div>
					<input
						id="roi-rate"
						type="range"
						min="20"
						max="120"
						step="2"
						bind:value={machineHourUsd}
						class="mt-2 w-full accent-[#ff3b00]"
					/>
				</div>

				<div>
					<div class="flex justify-between font-mono-tech text-xs">
						<label for="roi-loss" class="text-[var(--text-secondary)] uppercase">Текущие потери на переналадки, ожидание сырья и микропростои</label>
						<strong class="text-base text-amber-400">{currentLossPct}% времени</strong>
					</div>
					<input
						id="roi-loss"
						type="range"
						min="10"
						max="36"
						step="1"
						bind:value={currentLossPct}
						class="mt-2 w-full accent-[#ff3b00]"
					/>
				</div>
			</div>

			<!-- Right Calculated Financial Result -->
			<div class="flex flex-col justify-between border border-[var(--border-strong)] bg-[#0b0f16] p-6 text-[#f1f5f9] lg:col-span-5">
				<div>
					<div class="flex items-center justify-between gap-2">
						<div class="font-mono-tech text-xs font-bold tracking-[0.12em] text-emerald-400 uppercase">
							ПРОГНОЗИРУЕМЫЙ РЕЗУЛЬТАТ С PROMSYS
						</div>
						<div class="flex border border-white/20 font-mono-tech text-[10px]">
							<button
								type="button"
								onclick={() => (currency = 'USD')}
								class={`px-2 py-0.5 font-bold ${currency === 'USD' ? 'bg-[var(--accent)] text-white' : 'text-white/65'}`}
							>
								USD $
							</button>
							<button
								type="button"
								onclick={() => (currency = 'UZS')}
								class={`px-2 py-0.5 font-bold ${currency === 'UZS' ? 'bg-[var(--accent)] text-white' : 'text-white/65'}`}
							>
								UZS сум
							</button>
						</div>
					</div>

					<div class="mt-4 border-b border-white/12 pb-5">
						<div class="font-mono-tech text-xs text-white/55 uppercase">Дополнительный экономический эффект в год</div>
						<div class="font-industrial mt-1 text-4xl font-extrabold text-emerald-400 sm:text-5xl">
							{#if currency === 'USD'}
								+${annualBenefitUsd.toLocaleString()}
							{:else}
								+{annualBenefitUzsMln.toLocaleString()} млн сум
							{/if}
						</div>
						<div class="font-mono-tech mt-1 text-xs text-white/65">
							{#if currency === 'USD'}
								или ~${monthlyBenefitUsd.toLocaleString()} доп. выработки ежемесячно
							{:else}
								или ~{monthlyBenefitUzsMln.toLocaleString()} млн сум доп. выработки ежемесячно
							{/if}
						</div>
					</div>

					<div class="mt-5 grid grid-cols-2 gap-3 font-mono-tech text-xs">
						<div class="border border-white/10 bg-white/[0.03] p-3.5">
							<div class="text-[10px] text-white/50 uppercase">Высвобождено времени</div>
							<div class="font-industrial mt-1 text-xl font-bold text-white">
								+{unlockedHoursMonth.toLocaleString()} ч/мес
							</div>
							<div class="mt-0.5 text-[10px] text-sky-400">Возврат +{recoveredPct}% фонда</div>
						</div>
						<div class="border border-white/10 bg-white/[0.03] p-3.5">
							<div class="text-[10px] text-white/50 uppercase">Оценка окупаемости</div>
							<div class="font-industrial mt-1 text-xl font-bold text-[var(--accent)]">
								~{estimatedPaybackMonths} мес.
							</div>
							<div class="mt-0.5 text-[10px] text-white/60">Без покупки новых станков</div>
						</div>
					</div>
				</div>

				<button
					type="button"
					onclick={() => systemState.openDispatchModal()}
					class="font-mono-tech mt-6 w-full bg-[var(--accent)] py-4 text-xs font-bold tracking-[0.08em] text-white uppercase transition-all hover:brightness-110"
				>
					Получить детальный расчёт под ваш цех ↗
				</button>
			</div>
		</div>
	</div>
</section>

<!-- 2. 6-Week Industrial Rollout Plan -->
<section id="onboarding" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-10 flex flex-wrap items-end justify-between gap-4">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					РЕГЛАМЕНТ ЗАПУСКА · ON-PREMISE КОНТУР БЕЗОПАСНОСТИ
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					ВНЕДРЕНИЕ ПИЛОТА ЗА 6 НЕДЕЛЬ
				</h2>
			</div>
			<div class="font-mono-tech border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 py-2 text-xs text-emerald-400">
				✓ 100% локальная установка на серверах завода (без облаков и утечки чертежей)
			</div>
		</div>

		<div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
			{#each rolloutSteps as step, i (step.week)}
				<div class="flex flex-col justify-between border border-[var(--border-hairline)] bg-[var(--bg-card)] p-6">
					<div>
						<div class="flex items-center justify-between font-mono-tech text-xs">
							<span class="font-bold text-[var(--accent)]">{step.week}</span>
							<span class="text-[var(--text-muted)]">ЭТАП 0{i + 1}</span>
						</div>
						<h3 class="font-industrial mt-4 text-lg font-bold text-[var(--text-primary)] uppercase">
							{step.title}
						</h3>
						<p class="mt-2.5 text-sm leading-relaxed text-[var(--text-secondary)]">
							{step.detail}
						</p>
					</div>
				</div>
			{/each}
		</div>
	</div>
</section>

<!-- 3. Clear Executive FAQ -->
<section id="faq" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1160px] px-4 lg:px-8">
		<div class="mb-8">
			<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
				ОТВЕТЫ ГЛАВНОМУ ИНЖЕНЕРУ И IT-ДИРЕКТОРУ
			</div>
			<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
				ЧАСТЫЕ ВОПРОСЫ
			</h2>
		</div>

		<div class="divide-y divide-[var(--border-hairline)] border border-[var(--border-hairline)] bg-[var(--bg-card)]">
			{#each FAQ_ITEMS as item (item.index)}
				{@const isOpen = openFaqIdx === item.index}
				<div>
					<button
						type="button"
						onclick={() => (openFaqIdx = isOpen ? null : item.index)}
						aria-expanded={isOpen}
						class="flex w-full items-center justify-between gap-4 px-6 py-5 text-left transition-colors hover:bg-[var(--bg-elevated)]"
					>
						<div class="flex items-baseline gap-4">
							<span class="font-mono-tech text-xs font-bold text-[var(--accent)]">{item.index}</span>
							<span class="text-base font-bold text-[var(--text-primary)] sm:text-lg">
								{item.question}
							</span>
						</div>
						<span class="font-mono-tech text-xl font-bold text-[var(--accent)]">
							{isOpen ? '−' : '+'}
						</span>
					</button>

					{#if isOpen}
						<div class="border-t border-[var(--border-hairline)] bg-[var(--bg-primary)] px-6 py-5 pl-14">
							<p class="max-w-3xl text-sm leading-relaxed text-[var(--text-secondary)]">
								{item.answer}
							</p>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
</section>
