<script lang="ts">
	import { systemState } from '#lib/stores/system.svelte.ts';
	import { plantStore } from '#lib/stores/plant.svelte.ts';

	const snap = $derived(plantStore.snapshot);
</script>

<section
	id="hero"
	class="tech-blueprint-grid relative overflow-hidden border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] pt-14"
>
	<!-- Subtle Radial Industrial Depth -->
	<div
		aria-hidden="true"
		class="pointer-events-none absolute inset-0"
		style="background: radial-gradient(circle at 75% 35%, rgba(255, 59, 0, 0.09), transparent 52%), radial-gradient(circle at 20% 80%, rgba(56, 189, 248, 0.06), transparent 45%);"
	></div>

	<!-- Top Plant Status Strip -->
	<div class="relative z-10 border-b border-[var(--border-hairline)] bg-[var(--bg-deep)]/85">
		<div class="mx-auto flex max-w-[1680px] flex-wrap items-center justify-between gap-3 px-4 py-2.5 font-mono-tech text-[11px] lg:px-8">
			<div class="flex flex-wrap items-center gap-3">
				<span class="flex items-center gap-2 font-bold text-emerald-400">
					<span class="h-2 w-2 rounded-full bg-emerald-400 animate-pulse"></span>
					<span>ЯДРО GO АКТИВНО ({snap.runtime.goVersion})</span>
				</span>
				<span class="text-[var(--text-muted)]">|</span>
				<span class="text-[var(--text-secondary)]">
					100% ON-PREMISE В КОНТУРЕ ЗАВОДА · ИНТЕГРАЦИЯ С 1C:ERP И ПЛК ЧПУ
				</span>
			</div>
			<div class="hidden items-center gap-4 text-[var(--text-secondary)] md:flex">
				<span>РАСЧЁТ ПЛАНА APS: <strong class="text-[var(--accent)]">{snap.schedule.solveTimeUs} МКС</strong></span>
				<span>ТАШКЕНТ · ПРОМЫШЛЕННАЯ АВТОМАТИЗАЦИЯ</span>
			</div>
		</div>
	</div>

	<!-- Main Hero Split Grid -->
	<div class="relative z-10 mx-auto grid max-w-[1680px] grid-cols-1 items-center gap-10 px-4 py-12 lg:grid-cols-12 lg:px-8 lg:py-20">
		<!-- Left Column: Crystal-Clear Value Proposition -->
		<div class="lg:col-span-7">
			<div class="inline-flex items-center gap-2 border border-[var(--accent)]/40 bg-[var(--accent-soft)] px-3 py-1 font-mono-tech text-xs font-bold tracking-[0.08em] text-[var(--accent)] uppercase">
				<span>PROMSYS INDUSTRIAL OS</span>
				<span>·</span>
				<span>MES + APS + WMS + SCADA</span>
			</div>

			<h1
				class="font-industrial mt-5 font-extrabold tracking-tight text-[var(--text-primary)] uppercase"
				style="font-size: clamp(2.15rem, 4.6vw, 4.4rem); line-height: 1.03;"
			>
				ПРОЗРАЧНЫЙ ЗАВОД БЕЗ ПРОСТОЕВ, БУМАГИ И ХАОСА В <span class="text-[var(--accent)]">EXCEL</span>
			</h1>

			<p class="mt-5 max-w-2xl text-base leading-relaxed text-[var(--text-secondary)] sm:text-lg">
				Единая операционная система цеха и склада: напрямую подключается к стойкам ЧПУ и контроллерам ПЛК, сама рассчитывает пооперационное расписание станков за доли миллисекунды, выдаёт задания на экраны операторов и синхронизируется с <strong class="text-[var(--text-primary)]">1C:ERP</strong>.
			</p>

			<!-- 3 Concrete Measurable Outcomes -->
			<div class="mt-7 grid grid-cols-1 gap-3 sm:grid-cols-3">
				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)]/95 p-4">
					<div class="font-industrial text-2xl font-extrabold text-[var(--accent)] sm:text-3xl">+18–26%</div>
					<div class="mt-1 text-xs font-medium text-[var(--text-secondary)]">
						рост реальной выработки парка станков без покупки нового оборудования
					</div>
				</div>
				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)]/95 p-4">
					<div class="font-industrial text-2xl font-extrabold text-emerald-400 sm:text-3xl">-41%</div>
					<div class="mt-1 text-xs font-medium text-[var(--text-secondary)]">
						сокращение времени переналадок за счёт умной группировки партий в APS
					</div>
				</div>
				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)]/95 p-4">
					<div class="font-industrial text-2xl font-extrabold text-sky-400 sm:text-3xl">6 недель</div>
					<div class="mt-1 text-xs font-medium text-[var(--text-secondary)]">
						запуск пилотного участка под ключ без остановки текущего производства
					</div>
				</div>
			</div>

			<!-- Primary CTAs -->
			<div class="mt-8 flex flex-wrap items-center gap-3.5">
				<a
					href="#demo"
					class="font-mono-tech inline-flex items-center gap-2.5 bg-[var(--accent)] px-6 py-4 text-xs font-bold tracking-[0.06em] text-white uppercase shadow-lg transition-all hover:brightness-110 sm:text-sm"
				>
					<span>Потыкать рабочую систему</span>
					<span>↓</span>
				</a>

				<a
					href="#digital-twin"
					class="font-mono-tech inline-flex items-center gap-2 border border-[var(--border-strong)] bg-[var(--bg-card)] px-5 py-4 text-xs font-bold tracking-[0.06em] text-[var(--text-primary)] uppercase transition-colors hover:border-[var(--accent)] sm:text-sm"
				>
					<span>Открыть 3D-Цех</span>
					<span>→</span>
				</a>

				<button
					type="button"
					onclick={() => systemState.openDispatchModal()}
					class="font-mono-tech inline-flex items-center gap-2 border border-[var(--border-hairline)] bg-transparent px-5 py-4 text-xs font-semibold text-[var(--text-secondary)] uppercase transition-colors hover:border-[var(--text-primary)] hover:text-[var(--text-primary)] sm:text-sm"
				>
					<span>Запросить расчёт пилота ↗</span>
				</button>
			</div>
		</div>

		<!-- Right Column: Live Connected Plant Command Snapshot (Real Go Data!) -->
		<div class="lg:col-span-5">
			<div class="border border-[var(--border-strong)] bg-[#0b0f16] p-5 text-[#f1f5f9] shadow-2xl">
				<div class="flex items-center justify-between border-b border-white/12 pb-3 font-mono-tech text-xs">
					<div class="flex items-center gap-2">
						<span class="h-2 w-2 rounded-full bg-emerald-400 animate-ping"></span>
						<span class="font-bold text-white">СВОДКА ЦЕХА В РЕАЛЬНОМ ВРЕМЕНИ</span>
					</div>
					<a href="/demo" class="text-[11px] font-bold text-[var(--accent)] hover:underline">
						Открыть пульт /demo ↗
					</a>
				</div>

				<!-- Top Live OEE + Power + Solver Row -->
				<div class="mt-4 grid grid-cols-3 gap-2 font-mono-tech">
					<div class="border border-white/10 bg-white/[0.03] p-3">
						<div class="text-[10px] text-white/50 uppercase">OEE завода</div>
						<div class="font-industrial mt-1 text-2xl font-extrabold text-emerald-400">
							{snap.kpis.plantOee}%
						</div>
					</div>
					<div class="border border-white/10 bg-white/[0.03] p-3">
						<div class="text-[10px] text-white/50 uppercase">В срок (OTD)</div>
						<div class="font-industrial mt-1 text-2xl font-extrabold text-sky-400">
							{snap.kpis.onTimeDeliveryPct}%
						</div>
					</div>
					<div class="border border-white/10 bg-white/[0.03] p-3">
						<div class="text-[10px] text-white/50 uppercase">Выпуск смены</div>
						<div class="font-industrial mt-1 text-2xl font-extrabold text-white">
							{snap.kpis.partsProducedShift}
						</div>
					</div>
				</div>

				<!-- Live Shopfloor Machine Matrix (Click any cell -> jumps to live control!) -->
				<div class="mt-4">
					<div class="mb-2 flex items-center justify-between font-mono-tech text-[10px] text-white/55 uppercase">
						<span>Подключённые рабочие центры OPC-UA / FOCAS</span>
						<span>Нажмите для управления</span>
					</div>
					<div class="grid grid-cols-2 gap-1.5 sm:grid-cols-3 font-mono-tech text-[11px]">
						{#each snap.machines.slice(0, 9) as m (m.id)}
							<a
								href="#digital-twin"
								onclick={() => (plantStore.selectedMachineId = m.id)}
								class="flex items-center justify-between border border-white/10 bg-white/[0.02] px-2.5 py-2 transition-colors hover:border-[var(--accent)] hover:bg-white/[0.06]"
							>
								<span class="flex items-center gap-1.5 font-bold text-white">
									<span
										class={`h-2 w-2 rounded-full ${
											m.status === 'FAULT'
												? 'bg-red-500 animate-ping'
												: m.status === 'SETUP'
													? 'bg-amber-400'
													: 'bg-emerald-400'
										}`}
									></span>
									<span>{m.id}</span>
								</span>
								<span class="text-[10px] text-white/65">{m.spindleLoadPct}%</span>
							</a>
						{/each}
					</div>
				</div>

				<!-- Quick Interactive Trigger right from Hero! -->
				<div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-white/10 pt-3.5 font-mono-tech text-[11px]">
					<span class="text-white/60">Живой тест аварийного пересчёта:</span>
					<button
						type="button"
						onclick={() => plantStore.toggleFault('CNC-01')}
						class="border border-amber-400/60 bg-amber-500/15 px-3 py-1.5 font-bold text-amber-300 uppercase transition-colors hover:bg-amber-400 hover:text-black"
					>
						{snap.machines.find((m) => m.id === 'CNC-01')?.status === 'FAULT'
							? '✓ Восстановить CNC-01'
							: '⚡ Сымитировать сбой CNC-01'}
					</button>
				</div>
			</div>
		</div>
	</div>
</section>
