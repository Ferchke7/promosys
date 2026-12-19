<script lang="ts">
	import { browser } from '$app/env';
	import { onMount, onDestroy } from 'svelte';
	import { CAMERA_PRESETS } from '#lib/three/factoryPresets.ts';
	import { factory3d } from '#lib/stores/factory3d.svelte.ts';
	import { plantStore } from '#lib/stores/plant.svelte.ts';

	interface Props {
		embedded?: boolean;
	}

	let { embedded = false }: Props = $props();

	let containerEl = $state<HTMLDivElement | null>(null);
	let canvasEl = $state<HTMLCanvasElement | null>(null);
	let inspectorOpen = $state(true);
	let engineReady = $state(false);

	onMount(() => {
		if (!browser || !containerEl || !canvasEl) return;
		let disposed = false;

		void import('#lib/three/factoryScene.ts').then(({ FactorySceneManager }) => {
			if (disposed || !containerEl || !canvasEl) return;
			const mgr = new FactorySceneManager(containerEl, canvasEl);
			mgr.onMachineSelect = (id) => {
				plantStore.selectedMachineId = id;
				inspectorOpen = true;
			};
			factory3d.setManager(mgr);
			mgr.syncFromPlant(plantStore.snapshot.machines, plantStore.snapshot.agvs);
			engineReady = true;
		});

		return () => {
			disposed = true;
			factory3d.manager?.dispose();
			factory3d.setManager(null);
		};
	});

	onDestroy(() => {
		factory3d.manager?.dispose();
		factory3d.setManager(null);
	});

	$effect(() => {
		const machines = plantStore.snapshot.machines;
		const agvs = plantStore.snapshot.agvs;
		if (factory3d.manager && machines.length > 0) {
			factory3d.manager.syncFromPlant(machines, agvs);
		}
	});

	const selectedMachine = $derived(plantStore.selectedMachine);
</script>

<section
	id="digital-twin"
	class={embedded
		? 'relative w-full'
		: 'relative border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] py-16 lg:py-24'}
>
	<div class={embedded ? 'w-full' : 'mx-auto max-w-[1680px] px-4 lg:px-8'}>
		{#if !embedded}
			<div class="mb-8 flex flex-col justify-between gap-6 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
				<div>
					<div class="font-mono-tech flex items-center gap-2.5 text-xs tracking-[0.14em] text-[var(--accent)] uppercase">
						<span class="signal-pulse inline-block h-2 w-2 rounded-full bg-[var(--accent)]"></span>
						<span>3D-ЦЕХ · ЦИФРОВОЙ ДВОЙНИК ПРОИЗВОДСТВА С ЖИВОЙ ШИНОЙ GO SCADA</span>
					</div>
					<h2 class="font-industrial mt-2.5 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
						ИНЖЕНЕРНЫЙ 3D ЦИФРОВОЙ ДВОЙНИК ЦЕХА
					</h2>
				</div>
				<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
					Интерактивная модель корпуса: 5-осевые станки ЧПУ, сварочные роботы KUKA, оптоволоконный лазер TRUMPF, мостовой кран 25Т с заготовкой, высотный склад AS/RS, роботы AGV и погрузочный док с еврофурой. Наведите и кликните на любой станок в 3D — управляйте им напрямую.
				</p>
			</div>
		{/if}

		<!-- Camera Zone Quick-Jump Bar -->
		<div class="mb-3 flex flex-wrap items-center justify-between gap-2">
			<div class="flex flex-wrap items-center gap-1.5">
				{#each CAMERA_PRESETS as preset (preset.id)}
					{@const active = factory3d.activePresetId === preset.id}
					<button
						type="button"
						onclick={() => {
							factory3d.selectPreset(preset);
							if (preset.machineId) {
								plantStore.selectedMachineId = preset.machineId;
								inspectorOpen = true;
							}
						}}
						class={`font-mono-tech flex items-center gap-2 border px-3 py-1.5 text-[11px] font-semibold transition-all ${
							active
								? 'border-[var(--accent)] bg-[var(--accent)] text-white'
								: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-secondary)] hover:border-[var(--border-strong)] hover:text-[var(--text-primary)]'
						}`}
					>
						<span class={active ? 'text-white/80' : 'text-[var(--accent)]'}>{preset.num}</span>
						<span>{preset.title}</span>
					</button>
				{/each}
			</div>

			<div class="font-mono-tech hidden items-center gap-2 text-[11px] text-[var(--text-muted)] xl:flex">
				<span>Клик по станку: фокус + ПЛК</span>
				<span>·</span>
				<span>ЛКМ: вращение</span>
				<span>·</span>
				<span>Колесо: зум</span>
			</div>
		</div>

		<!-- Main 3D WebGL Digital Twin Stage -->
		<div
			bind:this={containerEl}
			class={`relative w-full overflow-hidden border border-[var(--border-strong)] bg-[#090c10] shadow-2xl select-none ${
				embedded ? 'h-[540px] sm:h-[640px]' : 'h-[560px] sm:h-[680px]'
			}`}
		>
			<canvas bind:this={canvasEl} class="block h-full w-full"></canvas>

			{#if !engineReady}
				<div class="pointer-events-none absolute inset-0 z-30 flex items-center justify-center bg-[#090c10]/80 font-mono-tech text-xs text-sky-400">
					Инициализация WebGL 3D-цеха и промышленных моделей GLB...
				</div>
			{/if}

			<!-- Top Live Plant Telemetry Bar inside Viewport -->
			<div class="pointer-events-none absolute top-3 left-3 right-3 z-20 flex flex-wrap items-center justify-between gap-2 font-mono-tech text-[11px]">
				<div class="flex flex-wrap items-center gap-3 border border-white/12 bg-[#090c10]/88 px-3.5 py-2 text-[#f4f2ec] backdrop-blur-md">
					<span class="flex items-center gap-2 font-bold text-emerald-400">
						<span class="h-2 w-2 rounded-full bg-emerald-400 animate-pulse"></span>
						<span>GO ENGINE v2.4</span>
					</span>
					<span class="text-white/25">|</span>
					<span>OEE: <strong class="text-sky-400">{plantStore.snapshot.kpis.plantOee}%</strong></span>
					<span class="hidden sm:inline">В РАБОТЕ: <strong class="text-white">{plantStore.snapshot.kpis.machinesRunning}/{plantStore.snapshot.kpis.machinesTotal}</strong></span>
					{#if plantStore.snapshot.kpis.machinesFault > 0}
						<span class="border border-red-500 bg-red-500/25 px-2 py-0.5 font-bold text-red-300 animate-pulse">
							АВАРИЯ: {plantStore.snapshot.kpis.machinesFault} СТ.
						</span>
					{/if}
					<span class="hidden md:inline text-white/60">НАГРУЗКА: <strong class="text-amber-300">{plantStore.snapshot.energy.currentLoadKw} кВт</strong></span>
				</div>

				<div class="pointer-events-auto flex items-center gap-1.5 border border-white/12 bg-[#090c10]/88 p-1 backdrop-blur-md">
					<button
						type="button"
						onclick={() => factory3d.setShaderMode('pbr')}
						class={`px-2.5 py-1 text-[10px] font-bold uppercase transition-colors ${
							factory3d.shaderMode === 'pbr'
								? 'bg-[var(--accent)] text-white'
								: 'text-white/70 hover:text-white'
						}`}
					>
						PBR Цех
					</button>
					<button
						type="button"
						onclick={() => factory3d.setShaderMode('heatmap')}
						class={`px-2.5 py-1 text-[10px] font-bold uppercase transition-colors ${
							factory3d.shaderMode === 'heatmap'
								? 'bg-amber-500 text-black'
								: 'text-white/70 hover:text-white'
						}`}
					>
						Теплокарта нагрузки
					</button>
					<button
						type="button"
						onclick={() => factory3d.setShaderMode('wireframe')}
						class={`px-2.5 py-1 text-[10px] font-bold uppercase transition-colors ${
							factory3d.shaderMode === 'wireframe'
								? 'bg-sky-500 text-black'
								: 'text-white/70 hover:text-white'
						}`}
					>
						CAD Сетка
					</button>
				</div>
			</div>

			<!-- Floating 3D Machine Status Pins -->
			{#if factory3d.showPins}
				<div class="pointer-events-none absolute inset-0 z-10">
					{#each plantStore.snapshot.machines as m (m.id)}
						{@const pin = factory3d.pins[m.id]}
						{@const isSelected = selectedMachine?.id === m.id}
						{#if pin && pin.visible}
							<button
								type="button"
								style="left: {pin.x}px; top: {pin.y}px;"
								onclick={() => {
									plantStore.selectedMachineId = m.id;
									inspectorOpen = true;
									factory3d.focusMachine(m.id);
								}}
								class={`pointer-events-auto absolute -translate-x-1/2 -translate-y-1/2 flex items-center gap-1.5 border px-2 py-0.5 font-mono-tech text-[10px] font-bold shadow-lg backdrop-blur-md transition-transform hover:scale-110 ${
									m.status === 'FAULT'
										? 'border-red-500 bg-red-950/95 text-red-200 animate-bounce'
										: isSelected
											? 'border-[var(--accent)] bg-[var(--accent)] text-white scale-105'
											: m.status === 'SETUP' || m.status === 'MAINTENANCE'
												? 'border-amber-400/70 bg-[#090c10]/90 text-amber-200'
												: 'border-white/20 bg-[#090c10]/85 text-white/90 hover:border-sky-400'
								}`}
							>
								<span
									class={`h-1.5 w-1.5 rounded-full ${
										m.status === 'FAULT'
											? 'bg-red-400'
											: m.status === 'SETUP' || m.status === 'MAINTENANCE'
												? 'bg-amber-400'
												: 'bg-emerald-400'
									}`}
								></span>
								<span>{m.id}</span>
								<span class="hidden sm:inline text-[9px] opacity-75">{m.oee}%</span>
							</button>
						{/if}
					{/each}
				</div>
			{/if}

			<!-- Right Live Machine Telemetry & Control Inspector -->
			{#if selectedMachine && inspectorOpen}
				<aside
					class="pointer-events-auto absolute top-16 right-3 bottom-16 z-20 flex w-[92%] max-w-[355px] flex-col justify-between overflow-y-auto border border-white/16 bg-[#0b0f16]/94 p-4 text-[#f4f2ec] shadow-2xl backdrop-blur-xl"
				>
					<div>
						<div class="flex items-start justify-between gap-2 border-b border-white/10 pb-3">
							<div>
								<div class="flex items-center gap-2 font-mono-tech text-[10px] uppercase">
									<span
										class={`px-1.5 py-0.5 font-bold ${
											selectedMachine.status === 'FAULT'
												? 'bg-red-500 text-white'
												: selectedMachine.status === 'SETUP' || selectedMachine.status === 'MAINTENANCE'
													? 'bg-amber-400 text-black'
													: 'bg-emerald-500 text-black'
										}`}
									>
										{selectedMachine.status === 'FAULT'
											? 'АВАРИЯ ПЛК'
											: selectedMachine.status === 'MAINTENANCE'
												? 'РЕМОНТ ТОиР'
												: selectedMachine.status === 'SETUP'
													? 'НАЛАДКА'
													: 'В РАБОТЕ'}
									</span>
									<span class="text-white/55">{selectedMachine.id} · {selectedMachine.ipAddress}</span>
								</div>
								<h3 class="font-industrial mt-1.5 text-base font-bold text-white uppercase">
									{selectedMachine.name}
								</h3>
								<div class="font-mono-tech text-[11px] text-sky-400">
									{selectedMachine.brand} · {selectedMachine.protocol}
								</div>
							</div>
							<button
								type="button"
								onclick={() => (inspectorOpen = false)}
								class="border border-white/15 px-2 py-0.5 font-mono-tech text-xs text-white/60 hover:border-white hover:text-white"
								aria-label="Свернуть панель станка"
							>
								×
							</button>
						</div>

						{#if selectedMachine.status === 'FAULT' && selectedMachine.faultReason}
							<div class="mt-3 border border-red-500/60 bg-red-500/15 p-2.5 font-mono-tech text-[11px] text-red-200">
								<strong class="block text-red-400 uppercase">Причина останова:</strong>
								{selectedMachine.faultReason}
							</div>
						{/if}

						<div class="mt-3 grid grid-cols-2 gap-1.5 font-mono-tech text-[11px]">
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45 uppercase">Шпиндель / Привод</div>
								<div class="mt-0.5 font-bold text-white">
									{selectedMachine.spindleRpm > 0
										? `${selectedMachine.spindleRpm.toLocaleString()} об/мин`
										: `${selectedMachine.feedRateMmMin} мм/мин`}
								</div>
							</div>
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45 uppercase">Нагрузка / Ток</div>
								<div class="mt-0.5 font-bold text-sky-300">
									{selectedMachine.spindleLoadPct}% · {selectedMachine.motorCurrentA}A
								</div>
							</div>
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45 uppercase">Вибрация / Темп.</div>
								<div class="mt-0.5 font-bold text-white">
									{selectedMachine.vibrationMmS} мм/с · {selectedMachine.temperatureC}°C
								</div>
							</div>
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45 uppercase">Ресурс RUL / OEE</div>
								<div class="mt-0.5 font-bold text-emerald-400">
									{selectedMachine.rulHours}ч · OEE {selectedMachine.oee}%
								</div>
							</div>
						</div>

						<div class="mt-3 border border-white/10 bg-white/[0.02] p-2.5 font-mono-tech text-[11px]">
							<div class="flex items-center justify-between text-[10px] text-white/50 uppercase">
								<span>Текущий заказ</span>
								<span class="text-[var(--accent)] font-bold">{selectedMachine.currentOrderId} · Оп.{selectedMachine.currentOpCode}</span>
							</div>
							<div class="mt-1 font-sans text-xs font-semibold text-white">
								{selectedMachine.currentProduct}
							</div>
							<div class="mt-1 flex items-center justify-between text-[10px] text-white/60">
								<span>{selectedMachine.operatorName}</span>
								<span>Энергия: {selectedMachine.energyKwhShift} кВт·ч</span>
							</div>
						</div>
					</div>

					<div class="mt-3 space-y-1.5 border-t border-white/10 pt-3 font-mono-tech text-[11px]">
						<div class="text-[9px] tracking-wider text-white/45 uppercase">
							Живое управление через Go-сервер:
						</div>
						<div class="grid grid-cols-2 gap-1.5">
							<button
								type="button"
								onclick={() =>
									plantStore.mesAction({
										machineId: selectedMachine.id,
										action: 'REPORT_GOOD',
										qty: 10
									})}
								class="border border-emerald-500/50 bg-emerald-500/15 px-2.5 py-2 font-bold text-emerald-300 transition-colors hover:bg-emerald-500 hover:text-black"
							>
								+10 годных дет.
							</button>
							<button
								type="button"
								onclick={() => plantStore.toggleFault(selectedMachine.id)}
								class={`border px-2.5 py-2 font-bold transition-colors ${
									selectedMachine.status === 'FAULT'
										? 'border-sky-400 bg-sky-500 text-black hover:bg-sky-400'
										: 'border-red-500/60 bg-red-500/15 text-red-300 hover:bg-red-500 hover:text-white'
								}`}
							>
								{selectedMachine.status === 'FAULT' ? '✓ Ввести в строй' : '⚠ Сбой ПЛК'}
							</button>
							<button
								type="button"
								onclick={() =>
									plantStore.mesAction({
										machineId: selectedMachine.id,
										action: 'REPLACE_TOOL'
									})}
								class="border border-white/15 bg-white/5 px-2.5 py-1.5 text-white/80 hover:border-white hover:text-white"
							>
								Смена пластины
							</button>
							<button
								type="button"
								onclick={() =>
									plantStore.wmsAction({
										action: 'DISPATCH_AGV',
										cellId: 'RAW-A01',
										targetMachine: selectedMachine.id
									})}
								class="border border-amber-500/40 bg-amber-500/10 px-2.5 py-1.5 text-amber-300 hover:bg-amber-500 hover:text-black"
							>
								Подать AGV
							</button>
						</div>
					</div>
				</aside>
			{:else if selectedMachine}
				<button
					type="button"
					onclick={() => (inspectorOpen = true)}
					class="pointer-events-auto absolute top-16 right-3 z-20 border border-white/20 bg-[#0b0f16]/90 px-3 py-2 font-mono-tech text-xs font-bold text-white backdrop-blur-md hover:border-[var(--accent)]"
				>
					Панель станка {selectedMachine.id} ←
				</button>
			{/if}

			<!-- Bottom Viewport Controls Dock -->
			<div class="pointer-events-none absolute bottom-3 left-3 right-3 z-20 flex flex-wrap items-center justify-between gap-2 font-mono-tech text-[11px]">
				<div class="pointer-events-auto flex flex-wrap items-center gap-1.5">
					<button
						type="button"
						onclick={() => factory3d.toggleKinematics()}
						class={`border px-3 py-1.5 font-semibold backdrop-blur-md transition-colors ${
							factory3d.isKinematics
								? 'border-emerald-500/60 bg-emerald-500/20 text-emerald-200'
								: 'border-white/15 bg-[#090c10]/85 text-white/70'
						}`}
					>
						{factory3d.isKinematics ? '▶ Кинематика ВКЛ' : '⏸ Пауза'}
					</button>
					<button
						type="button"
						onclick={() => factory3d.toggleRoof()}
						class={`border px-3 py-1.5 font-semibold backdrop-blur-md transition-colors ${
							!factory3d.isRoofCutaway
								? 'border-sky-400 bg-sky-500/20 text-sky-200'
								: 'border-white/15 bg-[#090c10]/85 text-white/70 hover:text-white'
						}`}
					>
						{factory3d.isRoofCutaway ? 'Показать фермы крыши' : 'Скрыть крышу (разрез)'}
					</button>
					<button
						type="button"
						onclick={() => (factory3d.showPins = !factory3d.showPins)}
						class="hidden sm:inline-block border border-white/15 bg-[#090c10]/85 px-3 py-1.5 text-white/75 backdrop-blur-md hover:text-white"
					>
						{factory3d.showPins ? 'Метки: ВКЛ' : 'Метки: ВЫКЛ'}
					</button>
					<button
						type="button"
						onclick={() => factory3d.toggleAutoRotate()}
						class={`hidden md:inline-block border px-3 py-1.5 backdrop-blur-md ${
							factory3d.isAutoRotate
								? 'border-[var(--accent)] bg-[var(--accent)]/25 text-white'
								: 'border-white/15 bg-[#090c10]/85 text-white/70 hover:text-white'
						}`}
					>
						↻ Облёт 360°
					</button>
				</div>

				<div class="pointer-events-auto flex items-center gap-1.5">
					<span class="hidden lg:inline border border-white/10 bg-[#090c10]/85 px-2.5 py-1.5 text-[10px] text-white/55">
						GLB: {factory3d.telemetry.loadedGlbs}/4 · {factory3d.telemetry.fps} FPS
					</span>
					<button
						type="button"
						onclick={() => factory3d.zoom(-3.2)}
						class="border border-white/15 bg-[#090c10]/85 px-2.5 py-1.5 font-bold text-white hover:border-[var(--accent)]"
						aria-label="Приблизить"
					>
						+
					</button>
					<button
						type="button"
						onclick={() => factory3d.zoom(3.2)}
						class="border border-white/15 bg-[#090c10]/85 px-2.5 py-1.5 font-bold text-white hover:border-[var(--accent)]"
						aria-label="Отдалить"
					>
						−
					</button>
					<button
						type="button"
						onclick={() => factory3d.resetView()}
						class="border border-white/15 bg-[#090c10]/85 px-3 py-1.5 text-white/80 hover:border-[var(--accent)] hover:text-white"
					>
						Сброс камеры ↺
					</button>
					{#if !embedded}
						<a
							href="/demo"
							class="bg-[var(--accent)] px-3.5 py-1.5 font-bold text-white uppercase hover:brightness-110"
						>
							Открыть всю систему ↗
						</a>
					{/if}
				</div>
			</div>
		</div>
	</div>
</section>
