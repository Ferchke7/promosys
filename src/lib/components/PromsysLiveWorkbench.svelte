<script lang="ts">
	import { browser } from '$app/env';
	import { onMount } from 'svelte';
	import { plantStore, type GanttTask, type TelemetryPoint } from '#lib/stores/plant.svelte.ts';
	import Factory3DStudioSection from '#lib/components/Factory3DStudioSection.svelte';
	import PrintablePassportModal from '#lib/components/PrintablePassportModal.svelte';

	interface Props {
		fullScreen?: boolean;
		initialTab?: string;
	}

	let { fullScreen = false, initialTab = '' }: Props = $props();

	export type TabId =
		| 'executive'
		| 'aps'
		| 'mes'
		| 'scada'
		| 'wms'
		| 'qms'
		| 'cmms'
		| 'erp'
		| 'twin3d';

	let activeTab = $state<TabId>('aps');
	let initializedDefaultTab = false;
	$effect(() => {
		if (initialTab) {
			activeTab = initialTab as TabId;
			initializedDefaultTab = true;
		} else if (!initializedDefaultTab) {
			activeTab = fullScreen ? 'executive' : 'aps';
			initializedDefaultTab = true;
		}
	});
	let activeRole = $state<string>('all');
	let tourStep = $state<number>(0);
	let showTour = $state<boolean>(true);
	let commandPaletteOpen = $state(false);
	let commandQuery = $state('');
	let printModalOpen = $state(false);

	// APS Form
	let newCustomer = $state('АО «Алмалыкский ГМК»');
	let newProductId = $state('PRD-101');
	let newPriority = $state('P0');
	let newQty = $state(75);
	let newDueMin = $state(240);
	let selectedGanttTask = $state<GanttTask | null>(null);

	// MES HMI Form
	let scrapReason = $state('DEF-01 Отклонение посадочного диаметра > 0.015 мм');
	let spindleOverridePct = $state(100);

	// WMS Form
	let selectedRawCell = $state('RAW-A01');
	let agvTargetMachine = $state('CNC-01');
	let truckPlateInput = $state('01 885 BKA (UZ)');
	let shipCustomerInput = $state('АО «Ташкентский Электромеханический Завод»');

	// QMS Form
	let selectedPassportOrderId = $state('ORD-2401');

	// CMMS Form
	let cmmsMachineId = $state('CNC-03');
	let cmmsTitle = $state('Замена подшипника шпинделя и лазерная выверка осей');
	let cmmsSpare = $state('Подшипник SKF 7014 ACD/P4A');

	// PLM / BOM Constructor Form
	let bomDrawing = $state('СПЕЦ-610.02.00');
	let bomName = $state('Ступица тягового электродвигателя');
	let bomMatSpec = $state('Сталь 40ХН2МА (ГОСТ 4543)');
	let bomSku = $state('MAT-STEEL-40XH');
	let bomRawQty = $state(7.2);
	let bomCost = $state(31.0);
	let bomPrice = $state(98.0);

	// API / Prometheus Inspector
	let rawApiOutput = $state<string>('');
	let rawApiEndpoint = $state<string>('/api/v1/health');

	const snap = $derived(plantStore.snapshot);
	const selectedMachine = $derived(plantStore.selectedMachine);

	const ROLES: { id: string; title: string; targetTab: TabId }[] = [
		{ id: 'all', title: 'Все модули (Полный доступ)', targetTab: 'executive' },
		{ id: 'ceo', title: 'Директор завода (OEE & Себестоимость)', targetTab: 'executive' },
		{ id: 'pdo', title: 'Диспетчер ПДО (APS Гант)', targetTab: 'aps' },
		{ id: 'operator', title: 'Оператор ЧПУ (Терминал у станка)', targetTab: 'mes' },
		{ id: 'chief', title: 'Главный инженер (3D-Цех & SCADA)', targetTab: 'twin3d' },
		{ id: 'wms', title: 'Начальник склада (WMS & AGV)', targetTab: 'wms' },
		{ id: 'qms', title: 'Инженер ОТК (КИМ & Паспорта)', targetTab: 'qms' },
		{ id: 'cmms', title: 'Главный механик (ТОиР & Ресурс)', targetTab: 'cmms' }
	];

	const GUIDED_STEPS: { title: string; hint: string; tab: TabId; cta: string; run: () => void }[] = [
		{
			title: '1. Добавьте срочный заказ P0 в план цеха',
			hint: 'Go-решатель за микросекунды встроит его в диаграмму Ганта и зарезервирует металл на складе.',
			tab: 'aps',
			cta: 'Создать тестовый VIP-заказ ⚡',
			run: () => {
				activeTab = 'aps';
				void plantStore.createOrder({
					customer: 'АО «Навоийский ГМК — Срочный заказ»',
					productId: 'PRD-102',
					priority: 'P0',
					qtyPlanned: 60,
					dueOffsetMin: 195
				});
			}
		},
		{
			title: '2. Сымитируйте поломку станка CNC-01',
			hint: 'Посмотрите, как все операции со сломанного станка автоматически перепрыгнут на исправные центры ЧПУ и откроется аварийный наряд ТОиР.',
			tab: 'aps',
			cta: 'Вызвать сбой CNC-01 ⚠',
			run: () => {
				activeTab = 'aps';
				void plantStore.toggleFault('CNC-01');
			}
		},
		{
			title: '3. Сдайте детали с цехового планшета оператора',
			hint: 'Нажмите кнопку сдачи выработки на экране рабочего у станка — обновятся прогресс заказа, OEE и остатки металла.',
			tab: 'mes',
			cta: 'Сдать +12 деталей на CNC-02 ✓',
			run: () => {
				activeTab = 'mes';
				plantStore.selectedMachineId = 'CNC-02';
				void plantStore.mesAction({ machineId: 'CNC-02', action: 'REPORT_GOOD', qty: 12 });
			}
		},
		{
			title: '4. Проверьте ремонт в службе главного механика ТОиР',
			hint: 'Закройте ремонтный наряд, чтобы восстановить ресурс шпинделя и вернуть станок в строй.',
			tab: 'cmms',
			cta: 'Открыть ТОиР / CMMS 🔧',
			run: () => {
				activeTab = 'cmms';
			}
		},
		{
			title: '5. Выпустите печатный Паспорт Качества с DataMatrix',
			hint: 'Откройте официальный сертификат прослеживаемости партии с векторным штрихкодом или скачайте сменный отчёт в Excel/CSV.',
			tab: 'qms',
			cta: 'Открыть паспорт качества 🖨',
			run: () => {
				activeTab = 'qms';
				printModalOpen = true;
			}
		}
	];

	const tabs = $derived.by(() => {
		const list: { id: TabId; code: string; label: string; badge?: string }[] = [
			{
				id: 'executive',
				code: 'BI & COST',
				label: 'Сводка и Себестоимость',
				badge: `Маржа ${snap.energy.shiftMarginPct}%`
			},
			{
				id: 'aps',
				code: 'APS',
				label: 'Планировщик и Гант',
				badge: `${snap.schedule.solveTimeUs} мкс`
			},
			{
				id: 'mes',
				code: 'MES',
				label: 'Цех и Терминал ЧПУ',
				badge: `${snap.kpis.activeOrders} зак.`
			},
			{
				id: 'scada',
				code: 'SCADA',
				label: 'Осциллограф ПЛК',
				badge: `${snap.kpis.machinesRunning}/${snap.kpis.machinesTotal}`
			},
			{
				id: 'wms',
				code: 'WMS',
				label: 'Адресный склад и AGV',
				badge: `${snap.kpis.wmsUtilizationPct}%`
			},
			{
				id: 'qms',
				code: 'QMS',
				label: 'ОТК и Паспорт QR',
				badge: `${snap.kpis.quality}%`
			},
			{
				id: 'cmms',
				code: 'ТОиР',
				label: 'Ремонты и Ресурс RUL',
				badge: `${snap.kpis.openCmmsTickets} нар.`
			},
			{
				id: 'erp',
				code: 'BOM & 1C',
				label: 'Техкарты, 1C и Go API',
				badge: 'v2.4'
			}
		];
		if (fullScreen) {
			list.splice(1, 0, {
				id: 'twin3d',
				code: '3D TWIN',
				label: '3D Цифровой Двойник',
				badge: 'GLB'
			});
		}
		return list;
	});

	onMount(() => {
		if (!browser) return;
		if (initialTab) {
			activeTab = initialTab as TabId;
		}
		const onKey = (e: KeyboardEvent) => {
			if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
				e.preventDefault();
				commandPaletteOpen = !commandPaletteOpen;
			} else if (e.key === 'Escape' && commandPaletteOpen) {
				commandPaletteOpen = false;
			}
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});

	const ganttMachines = $derived(
		snap.machines.filter((m) => m.workCenterGroup !== 'WMS_ASRS')
	);
	const horizonMin = $derived(Math.max(260, snap.schedule.makespanMin + 25));

	function tasksForMachine(machineId: string): GanttTask[] {
		return snap.schedule.tasks.filter((t) => t.machineId === machineId);
	}

	function priorityBarColor(priority: string): string {
		switch (priority) {
			case 'P0':
				return 'bg-[#ff3b00] border-[#ff6a3d] text-white';
			case 'P1':
				return 'bg-sky-600 border-sky-400 text-white';
			case 'P2':
				return 'bg-emerald-600 border-emerald-400 text-white';
			default:
				return 'bg-slate-600 border-slate-400 text-white';
		}
	}

	function buildSparklinePath(
		points: TelemetryPoint[],
		getter: (p: TelemetryPoint) => number,
		minVal: number,
		maxVal: number,
		width = 360,
		height = 76
	): string {
		if (!points || points.length === 0) return '';
		const span = Math.max(1e-3, maxVal - minVal);
		return points
			.map((pt, idx) => {
				const x = points.length === 1 ? width : (idx / (points.length - 1)) * width;
				const norm = Math.min(1, Math.max(0, (getter(pt) - minVal) / span));
				const y = height - 6 - norm * (height - 12);
				return `${idx === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`;
			})
			.join(' ');
	}

	async function submitNewOrder(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		await plantStore.createOrder({
			customer: newCustomer,
			productId: newProductId,
			priority: newPriority,
			qtyPlanned: Number(newQty),
			dueOffsetMin: Number(newDueMin)
		});
	}

	async function submitNewBom(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		const created = await plantStore.createProductBom({
			drawingNumber: bomDrawing,
			name: bomName,
			materialSpec: bomMatSpec,
			rawMaterialSku: bomSku,
			rawQtyPerUnit: Number(bomRawQty),
			materialCostUsd: Number(bomCost),
			targetPriceUsd: Number(bomPrice)
		});
		if (created) {
			newProductId = created.id;
		}
	}

	async function inspectApiEndpoint(path: string): Promise<void> {
		rawApiEndpoint = path;
		try {
			const res = await fetch(path);
			const text = await res.text();
			try {
				rawApiOutput = JSON.stringify(JSON.parse(text), null, 2).slice(0, 2800);
			} catch {
				rawApiOutput = text.slice(0, 2800);
			}
		} catch (err) {
			rawApiOutput = String(err);
		}
	}

	const quickSearchItems = $derived.by(() => {
		const q = commandQuery.trim().toLowerCase();
		const items: { label: string; sub: string; act: () => void }[] = [];

		for (const m of snap.machines) {
			items.push({
				label: `${m.id} — ${m.name}`,
				sub: `Станок · ${m.status} · OEE ${m.oee}%`,
				act: () => {
					plantStore.selectedMachineId = m.id;
					activeTab = 'scada';
					commandPaletteOpen = false;
				}
			});
		}
		for (const o of snap.orders) {
			items.push({
				label: `${o.id} — ${o.productName}`,
				sub: `Заказ · ${o.customer} (${o.qtyCompleted}/${o.qtyPlanned} шт)`,
				act: () => {
					selectedPassportOrderId = o.id;
					activeTab = 'qms';
					commandPaletteOpen = false;
				}
			});
		}

		if (!q) return items.slice(0, 10);
		return items
			.filter((x) => x.label.toLowerCase().includes(q) || x.sub.toLowerCase().includes(q))
			.slice(0, 10);
	});

	$effect(() => {
		if (activeTab === 'qms' && selectedPassportOrderId) {
			void plantStore.loadPassport(selectedPassportOrderId);
		}
	});
</script>

<section
	id="demo"
	class={fullScreen
		? 'min-h-screen bg-[var(--bg-primary)] pt-16 pb-12'
		: 'relative border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] py-16 lg:py-24'}
>
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		{#if !fullScreen}
			<div class="mb-7 flex flex-col justify-between gap-6 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
				<div>
					<div class="font-mono-tech flex items-center gap-2.5 text-xs tracking-[0.14em] text-[var(--accent)] uppercase">
						<span class="signal-pulse inline-block h-2 w-2 rounded-full bg-emerald-400"></span>
						<span>PRODUCTION-READY СИСТЕМА НА GO v2.4 · 8 РАБОЧИХ ПРОМЫШЛЕННЫХ КОНТУРОВ</span>
					</div>
					<h2 class="font-industrial mt-2.5 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
						РАБОЧЕЕ ДЕМО ЭКОСИСТЕМЫ ЗАВОДА
					</h2>
				</div>

				<div class="flex flex-wrap items-center gap-2.5">
					<button
						type="button"
						onclick={() => (commandPaletteOpen = true)}
						class="font-mono-tech border border-[var(--border-strong)] bg-[var(--bg-card)] px-3.5 py-2.5 text-xs font-semibold text-[var(--text-secondary)] hover:border-[var(--accent)] hover:text-[var(--text-primary)]"
					>
						🔍 Быстрый поиск [Ctrl+K]
					</button>
					<a
						href="/demo"
						class="font-mono-tech inline-flex items-center gap-2 bg-[var(--accent)] px-4 py-2.5 text-xs font-bold tracking-[0.06em] text-white uppercase transition-all hover:brightness-110"
					>
						<span>Развернуть пульт PROMSYS OS (/demo)</span>
						<span>↗</span>
					</a>
					<button
						type="button"
						onclick={() => plantStore.resetDemo()}
						class="font-mono-tech border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3 py-2.5 text-xs text-[var(--text-muted)] hover:border-[var(--text-primary)] hover:text-[var(--text-primary)]"
					>
						Сброс ↺
					</button>
				</div>
			</div>
		{:else}
			<!-- Fullscreen Enterprise Workstation Top Toolbar -->
			<div class="mb-4 flex flex-wrap items-center justify-between gap-3 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="flex flex-wrap items-center gap-3">
					<span class="font-mono-tech text-[11px] font-bold text-[var(--accent)] uppercase">Рабочее место (Роль):</span>
					<select
						value={activeRole}
						onchange={(e) => {
							const id = (e.currentTarget as HTMLSelectElement).value;
							activeRole = id;
							const role = ROLES.find((r) => r.id === id);
							if (role) activeTab = role.targetTab;
						}}
						class="border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-1.5 font-mono-tech text-xs font-bold text-[var(--text-primary)]"
					>
						{#each ROLES as role (role.id)}
							<option value={role.id}>{role.title}</option>
						{/each}
					</select>

					<button
						type="button"
						onclick={() => (commandPaletteOpen = true)}
						class="font-mono-tech border border-[var(--border-hairline)] bg-[var(--bg-primary)] px-3 py-1.5 text-xs text-[var(--text-secondary)] hover:border-[var(--accent)] hover:text-[var(--text-primary)]"
					>
						🔍 Поиск заказа / станка [Ctrl+K]
					</button>
				</div>

				<div class="flex flex-wrap items-center gap-2 font-mono-tech text-xs">
					<a
						href="/api/v1/export/orders.csv"
						download="promsys_orders_report.csv"
						class="border border-emerald-500/50 bg-emerald-500/12 px-3 py-1.5 font-bold text-emerald-400 hover:bg-emerald-500 hover:text-black"
					>
						⬇ Ведомость заказов (.CSV)
					</a>
					<a
						href="/api/v1/export/shift-report.csv"
						download="promsys_shift_oee_report.csv"
						class="border border-sky-500/50 bg-sky-500/12 px-3 py-1.5 font-bold text-sky-400 hover:bg-sky-500 hover:text-black"
					>
						⬇ Сменный рапорт OEE (.CSV)
					</a>
					<button
						type="button"
						onclick={() => plantStore.resetDemo()}
						class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] px-3 py-1.5 text-[var(--text-secondary)] hover:border-[var(--accent)]"
					>
						Сброс стенда ↺
					</button>
				</div>
			</div>
		{/if}

		<!-- Interactive Guided Presentation Walkthrough Bar ("Что потыкать прямо сейчас") -->
		{#if showTour}
			{@const currentGuide = GUIDED_STEPS[tourStep]}
			<div class="mb-4 flex flex-col justify-between gap-4 border border-[var(--accent)]/45 bg-[var(--accent-soft)] p-4 lg:flex-row lg:items-center">
				<div>
					<div class="flex items-center gap-2 font-mono-tech text-[10px] font-bold tracking-[0.12em] text-[var(--accent)] uppercase">
						<span>ИНТЕРАКТИВНЫЙ ГИД ПО СИСТЕМЕ · ШАГ {tourStep + 1} ИЗ {GUIDED_STEPS.length}</span>
					</div>
					<div class="mt-1 text-sm font-bold text-[var(--text-primary)]">{currentGuide.title}</div>
					<p class="mt-0.5 text-xs text-[var(--text-secondary)]">{currentGuide.hint}</p>
				</div>

				<div class="flex flex-wrap items-center gap-2 font-mono-tech text-xs shrink-0">
					<button
						type="button"
						onclick={() => {
							currentGuide.run();
							if (tourStep < GUIDED_STEPS.length - 1) tourStep += 1;
						}}
						class="bg-[var(--accent)] px-4 py-2 font-bold text-white uppercase hover:brightness-110"
					>
						{currentGuide.cta}
					</button>
					<div class="flex items-center gap-1">
						{#each GUIDED_STEPS as _, idx (idx)}
							<button
								type="button"
								onclick={() => {
									tourStep = idx;
									activeTab = GUIDED_STEPS[idx].tab;
								}}
								class={`h-7 w-7 border text-[11px] font-bold ${
									tourStep === idx
										? 'border-[var(--accent)] bg-[var(--bg-primary)] text-[var(--accent)]'
										: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-muted)]'
								}`}
							>
								{idx + 1}
							</button>
						{/each}
					</div>
					<button
						type="button"
						onclick={() => (showTour = false)}
						class="px-2 py-1 text-[11px] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
						title="Скрыть подсказку"
					>
						Скрыть ×
					</button>
				</div>
			</div>
		{/if}

		<!-- Executive Top Live Status Ribbon -->
		<div class="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6">
			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Сквозной OEE цеха</div>
				<div class="font-industrial mt-1 text-2xl font-extrabold text-emerald-400">{snap.kpis.plantOee}%</div>
				<div class="font-mono-tech mt-0.5 text-[10px] text-[var(--text-secondary)]">
					Д:{snap.kpis.availability}% · П:{snap.kpis.performance}% · К:{snap.kpis.quality}%
				</div>
			</div>

			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Парк станков</div>
				<div class="font-industrial mt-1 text-2xl font-extrabold text-[var(--text-primary)]">
					{snap.kpis.machinesRunning} <span class="text-sm font-normal text-[var(--text-muted)]">/ {snap.kpis.machinesTotal}</span>
				</div>
				<div class="font-mono-tech mt-0.5 text-[10px] {snap.kpis.machinesFault > 0 ? 'text-red-400 font-bold' : 'text-emerald-400'}">
					{snap.kpis.machinesFault > 0 ? `⚠ Аварий: ${snap.kpis.machinesFault} ст.` : '● 0 аварийных простоев'}
				</div>
			</div>

			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Решатель Go APS</div>
				<div class="font-industrial mt-1 text-2xl font-extrabold text-[var(--accent)]">
					{snap.schedule.solveTimeUs} <span class="text-sm">мкс</span>
				</div>
				<div class="font-mono-tech mt-0.5 text-[10px] text-[var(--text-secondary)]">
					Наладки: -{snap.schedule.setupReductionPct}%
				</div>
			</div>

			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Экономика смены</div>
				<div class="font-industrial mt-1 text-2xl font-extrabold text-emerald-400">
					${snap.energy.shiftRevenueUsd.toLocaleString()}
				</div>
				<div class="font-mono-tech mt-0.5 text-[10px] text-[var(--text-secondary)]">
					Маржа: {snap.energy.shiftMarginPct}% · {snap.kpis.partsProducedShift} дет.
				</div>
			</div>

			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Энергоучёт EMS</div>
				<div class="font-industrial mt-1 text-2xl font-extrabold text-amber-400">
					{snap.energy.totalEnergyKwhShift} <span class="text-xs">кВт·ч</span>
				</div>
				<div class="font-mono-tech mt-0.5 text-[10px] text-[var(--text-secondary)]">
					{snap.energy.specificKwhPerPart} кВт·ч/дет.
				</div>
			</div>

			<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
				<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Ядро Go + WAL Диск</div>
				<div class="mt-1 flex items-center gap-2 font-mono-tech text-xs font-bold {plantStore.connected ? 'text-emerald-400' : 'text-amber-400'}">
					<span class="h-2 w-2 rounded-full bg-current"></span>
					<span>{plantStore.connected ? 'SSE + WAL ONLINE' : 'ПОДКЛЮЧЕНИЕ...'}</span>
				</div>
				<div class="font-mono-tech mt-1 text-[10px] text-[var(--text-secondary)]">
					RAM {snap.runtime.heapAllocMb} МБ · {snap.runtime.goroutines} горутин
				</div>
			</div>
		</div>

		{#if plantStore.lastToast}
			<div
				class={`mb-4 flex items-center justify-between border px-4 py-2.5 font-mono-tech text-xs font-semibold ${
					plantStore.lastToast.tone === 'warning'
						? 'border-amber-500 bg-amber-500/15 text-amber-200'
						: plantStore.lastToast.tone === 'info'
							? 'border-sky-500 bg-sky-500/15 text-sky-200'
							: 'border-emerald-500 bg-emerald-500/15 text-emerald-200'
				}`}
			>
				<span>● {plantStore.lastToast.text}</span>
				<button type="button" onclick={() => (plantStore.lastToast = null)} class="opacity-70 hover:opacity-100">×</button>
			</div>
		{/if}

		<!-- Subsystem Navigation Tabs -->
		<div class="flex flex-wrap border-t border-l border-[var(--border-hairline)] bg-[var(--bg-card)]">
			{#each tabs as tab (tab.id)}
				{@const active = activeTab === tab.id}
				<button
					type="button"
					onclick={() => (activeTab = tab.id)}
					class={`flex flex-1 min-w-[148px] items-center justify-between gap-2 border-r border-b px-3.5 py-3 text-left transition-colors ${
						active
							? 'border-r-[var(--border-hairline)] border-b-2 border-b-[var(--accent)] bg-[var(--bg-primary)] text-[var(--text-primary)]'
							: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[var(--text-primary)]'
					}`}
				>
					<div class="min-w-0">
						<div class="font-mono-tech text-[10px] font-bold tracking-[0.1em] {active ? 'text-[var(--accent)]' : 'text-[var(--text-muted)]'}">
							{tab.code}
						</div>
						<div class="mt-0.5 truncate text-xs font-bold">{tab.label}</div>
					</div>
					{#if tab.badge}
						<span class="shrink-0 font-mono-tech border border-[var(--border-hairline)] bg-[var(--bg-deep)] px-1.5 py-0.5 text-[9px] font-semibold text-[var(--text-secondary)]">
							{tab.badge}
						</span>
					{/if}
				</button>
			{/each}
		</div>

		<!-- Active Subsystem Workspace Panel -->
		<div class="border-x border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] p-4 sm:p-6">
			{#if activeTab === 'twin3d'}
				<Factory3DStudioSection embedded />

			{:else if activeTab === 'executive'}
				<!-- ===================================================== -->
				<!-- TAB: EXECUTIVE BI, LIVE UNIT COSTING & CSV EXPORTS    -->
				<!-- ===================================================== -->
				<div class="space-y-6">
					<div class="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] pb-4">
						<div>
							<div class="font-mono-tech text-[10px] font-bold text-[var(--accent)] uppercase">
								ПАНЕЛЬ ДИРЕКТОРА И ФИНАНСОВОГО КОНТРОЛЛЕРА ЦЕХА
							</div>
							<h3 class="font-industrial text-xl font-bold text-[var(--text-primary)] uppercase">
								Онлайн-себестоимость партий, OEE и энергобаланс смены
							</h3>
						</div>

						<div class="flex flex-wrap gap-2 font-mono-tech text-xs">
							<a
								href="/api/v1/export/orders.csv"
								download="promsys_orders_report.csv"
								class="bg-emerald-600 px-4 py-2 font-bold text-white uppercase hover:bg-emerald-500"
							>
								⬇ Выгрузить заказы и себестоимость (.CSV / Excel)
							</a>
							<a
								href="/api/v1/export/shift-report.csv"
								download="promsys_shift_oee_report.csv"
								class="border border-[var(--border-strong)] bg-[var(--bg-card)] px-4 py-2 font-bold text-[var(--text-primary)] uppercase hover:border-[var(--accent)]"
							>
								⬇ Рапорт работы станков (.CSV)
							</a>
						</div>
					</div>

					<div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
						<!-- Card 1: OEE Factors -->
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
							<div class="font-mono-tech text-xs font-bold text-[var(--text-muted)] uppercase">Декомпозиция эффективности OEE</div>
							<div class="font-industrial mt-2 text-4xl font-extrabold text-emerald-400">{snap.kpis.plantOee}%</div>
							<div class="mt-4 space-y-3 font-mono-tech text-xs">
								{#each [
									{ label: 'Доступность фонда времени', val: snap.kpis.availability, color: 'bg-sky-500' },
									{ label: 'Соблюдение скоростного такта', val: snap.kpis.performance, color: 'bg-emerald-500' },
									{ label: 'Выход годной продукции (FTQ)', val: snap.kpis.quality, color: 'bg-amber-400' }
								] as bar (bar.label)}
									<div>
										<div class="mb-1 flex justify-between">
											<span class="text-[var(--text-secondary)]">{bar.label}</span>
											<b>{bar.val}%</b>
										</div>
										<div class="h-2 w-full bg-[var(--border-hairline)]">
											<div class={`h-full ${bar.color}`} style="width: {bar.val}%;"></div>
										</div>
									</div>
								{/each}
							</div>
						</div>

						<!-- Card 2: Energy & UZS Tariff Accounting -->
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
							<div class="font-mono-tech text-xs font-bold text-[var(--text-muted)] uppercase">Энергоменеджмент цеха (АСКУЭ)</div>
							<div class="font-industrial mt-2 text-4xl font-extrabold text-amber-400">
								{snap.energy.shiftEnergyCostUzs.toLocaleString()} <span class="text-base">сум</span>
							</div>
							<div class="font-mono-tech mt-1 text-xs text-[var(--text-secondary)]">
								Тариф промплощадки: {snap.energy.tariffUzsPerKwh} сум / кВт·ч
							</div>
							<div class="mt-4 grid grid-cols-2 gap-2 font-mono-tech text-xs">
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">РАСХОД СМЕНЫ</div>
									<div class="mt-0.5 font-bold">{snap.energy.totalEnergyKwhShift} кВт·ч</div>
								</div>
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">ПИК ЛИМИТА</div>
									<div class="mt-0.5 font-bold">{snap.energy.currentLoadKw} / {snap.energy.peakLimitKw} кВт</div>
								</div>
							</div>
						</div>

						<!-- Card 3: APS Savings Proof -->
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
							<div class="font-mono-tech text-xs font-bold text-[var(--text-muted)] uppercase">Эффект математического Go APS</div>
							<div class="font-industrial mt-2 text-4xl font-extrabold text-[var(--accent)]">
								+{snap.schedule.setupSavedMin} <span class="text-base">мин</span>
							</div>
							<div class="font-mono-tech mt-1 text-xs text-[var(--text-secondary)]">
								сэкономлено машинного времени в текущей смене за счёт группировки оснастки
							</div>
							<div class="mt-4 grid grid-cols-2 gap-2 font-mono-tech text-xs">
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">ЗАКАЗЫ В СРОК</div>
									<div class="mt-0.5 font-bold text-emerald-400">{snap.kpis.onTimeDeliveryPct}%</div>
								</div>
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">ЗАГРУЗКА ЧПУ</div>
									<div class="mt-0.5 font-bold text-sky-400">{snap.schedule.avgUtilizationPct}%</div>
								</div>
							</div>
						</div>
					</div>

					<!-- Live Unit Costing Table per Order -->
					<div class="overflow-x-auto border border-[var(--border-hairline)] bg-[var(--bg-card)]">
						<table class="w-full text-left font-mono-tech text-xs">
							<thead class="border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] text-[10px] text-[var(--text-muted)] uppercase">
								<tr>
									<th class="px-4 py-3">Заказ / 1C</th>
									<th class="px-4 py-3">Заказчик</th>
									<th class="px-4 py-3">Изделие</th>
									<th class="px-4 py-3">Выпуск</th>
									<th class="px-4 py-3">Себест. План</th>
									<th class="px-4 py-3">Себест. Факт</th>
									<th class="px-4 py-3">Маржа</th>
									<th class="px-4 py-3">Паспорт</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-[var(--border-hairline)]">
								{#each snap.orders as o (o.id)}
									<tr class="hover:bg-[var(--bg-elevated)]">
										<td class="px-4 py-3 font-bold text-[var(--accent)]">{o.id} <span class="block text-[10px] font-normal text-[var(--text-muted)]">{o.erpRef}</span></td>
										<td class="px-4 py-3 text-[var(--text-secondary)]">{o.customer}</td>
										<td class="px-4 py-3 font-sans font-semibold text-[var(--text-primary)]">{o.productName}</td>
										<td class="px-4 py-3 font-bold">{o.qtyCompleted}/{o.qtyPlanned} шт</td>
										<td class="px-4 py-3 text-[var(--text-muted)]">${o.plannedCostUsd}</td>
										<td class="px-4 py-3 font-bold text-emerald-400">${o.actualCostUsd}</td>
										<td class="px-4 py-3 font-bold text-sky-400">{o.marginPct}%</td>
										<td class="px-4 py-3">
											<button
												type="button"
												onclick={async () => {
													selectedPassportOrderId = o.id;
													await plantStore.loadPassport(o.id);
													printModalOpen = true;
												}}
												class="border border-[var(--border-strong)] px-2.5 py-1 text-[10px] font-bold hover:border-[var(--accent)] hover:text-[var(--accent)]"
											>
												🖨 QR-Паспорт
											</button>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</div>

			{:else if activeTab === 'aps'}
				<!-- ===================================================== -->
				<!-- TAB: GO APS FINITE-CAPACITY SCHEDULER & GANTT CHART   -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 xl:grid-cols-12">
					<div class="space-y-5 xl:col-span-4">
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div class="font-mono-tech text-[10px] font-bold tracking-[0.12em] text-[var(--accent)] uppercase">
								Режим планирования Go-ядра
							</div>
							<p class="mt-1 text-xs text-[var(--text-secondary)]">
								Сравните ручную очередь «как в Excel» и математический планировщик PROMSYS, который группирует однотипную оснастку и обходит сломанные станки:
							</p>

							<div class="mt-3 grid grid-cols-2 gap-2 font-mono-tech text-xs">
								<button
									type="button"
									onclick={() => plantStore.solveSchedule('PROMSYS_CP')}
									class={`border px-3 py-2.5 font-bold transition-colors ${
										snap.schedule.algorithm === 'PROMSYS_CP'
											? 'border-[var(--accent)] bg-[var(--accent)] text-white'
											: 'border-[var(--border-hairline)] bg-[var(--bg-primary)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
									}`}
								>
									PROMSYS CP-Solver
								</button>
								<button
									type="button"
									onclick={() => plantStore.solveSchedule('FIFO_MANUAL')}
									class={`border px-3 py-2.5 font-bold transition-colors ${
										snap.schedule.algorithm === 'FIFO_MANUAL'
											? 'border-amber-500 bg-amber-500 text-black'
											: 'border-[var(--border-hairline)] bg-[var(--bg-primary)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
									}`}
								>
									FIFO (Ручной Excel)
								</button>
							</div>

							<div class="mt-4 grid grid-cols-2 gap-2 border-t border-[var(--border-hairline)] pt-3 font-mono-tech text-xs">
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">ВРЕМЯ НАЛАДОК</div>
									<div class="mt-0.5 text-lg font-bold text-emerald-400">
										{snap.schedule.totalSetupMin} мин
									</div>
									<div class="text-[10px] text-[var(--text-muted)]">
										В Excel FIFO: {snap.schedule.fifoSetupMin} мин
									</div>
								</div>
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5">
									<div class="text-[10px] text-[var(--text-muted)]">ГОРИЗОНТ ВЫПУСКА</div>
									<div class="mt-0.5 text-lg font-bold text-[var(--text-primary)]">
										{snap.schedule.makespanMin} мин
									</div>
									<div class="text-[10px] text-[var(--text-muted)]">
										В Excel FIFO: {snap.schedule.fifoMakespanMin} мин
									</div>
								</div>
							</div>
						</div>

						<form onsubmit={submitNewOrder} class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3">
							<div class="flex items-center justify-between">
								<div class="font-mono-tech text-[10px] font-bold tracking-[0.12em] text-[var(--accent)] uppercase">
									+ Добавить заказ в план цеха
								</div>
								<span class="font-mono-tech text-[10px] text-[var(--text-muted)]">WAL Persisted</span>
							</div>

							<div>
								<label for="ord-cust" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Предприятие-заказчик</label>
								<input
									id="ord-cust"
									type="text"
									bind:value={newCustomer}
									class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs text-[var(--text-primary)] focus:border-[var(--accent)] focus:outline-none"
								/>
							</div>

							<div>
								<label for="ord-prod" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Изделие по спецификации BOM</label>
								<select
									id="ord-prod"
									bind:value={newProductId}
									class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs text-[var(--text-primary)] focus:border-[var(--accent)] focus:outline-none"
								>
									{#each snap.products as p (p.id)}
										<option value={p.id}>{p.id} — {p.name} ({p.operations.length} оп.)</option>
									{/each}
								</select>
							</div>

							<div class="grid grid-cols-3 gap-2">
								<div>
									<label for="ord-prio" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Приоритет</label>
									<select
										id="ord-prio"
										bind:value={newPriority}
										class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2 py-2 font-mono-tech text-xs text-[var(--text-primary)]"
									>
										<option value="P0">P0 Срочный</option>
										<option value="P1">P1 Высокий</option>
										<option value="P2">P2 Плановый</option>
									</select>
								</div>
								<div>
									<label for="ord-qty" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Партия (шт)</label>
									<input
										id="ord-qty"
										type="number"
										min="10"
										max="500"
										bind:value={newQty}
										class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs text-[var(--text-primary)]"
									/>
								</div>
								<div>
									<label for="ord-due" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Дедлайн (мин)</label>
									<input
										id="ord-due"
										type="number"
										min="120"
										max="600"
										step="20"
										bind:value={newDueMin}
										class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs text-[var(--text-primary)]"
									/>
								</div>
							</div>

							<button
								type="submit"
								disabled={plantStore.busyAction === 'create-order'}
								class="font-mono-tech w-full bg-[var(--accent)] py-2.5 text-xs font-bold tracking-[0.06em] text-white uppercase transition-all hover:brightness-110 disabled:opacity-50"
							>
								⚡ Рассчитать и поставить в график ЧПУ
							</button>
						</form>
					</div>

					<div class="flex flex-col justify-between border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 xl:col-span-8">
						<div>
							<div class="mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] pb-3">
								<div>
									<div class="font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
										Интерактивная диаграмма Ганта по рабочим центрам ({snap.schedule.totalTasks} операций)
									</div>
									<div class="font-mono-tech text-[11px] text-[var(--text-muted)]">
										Нажмите на любой блок операции или проверьте мгновенный обход поломки станка:
									</div>
								</div>

								<div class="flex flex-wrap items-center gap-2 font-mono-tech text-[11px]">
									{#each ['CNC-01', 'WELD-01'] as faultTarget}
										{@const mach = snap.machines.find((m) => m.id === faultTarget)}
										{#if mach}
											<button
												type="button"
												onclick={() => plantStore.toggleFault(faultTarget)}
												class={`border px-2.5 py-1.5 font-bold transition-colors ${
													mach.status === 'FAULT'
														? 'border-emerald-400 bg-emerald-500 text-black'
														: 'border-red-500/60 bg-red-500/15 text-red-300 hover:bg-red-500 hover:text-white'
												}`}
											>
												{mach.status === 'FAULT'
													? `✓ Вернуть ${faultTarget} в работу`
													: `⚠ Сломать ${faultTarget} (тест автообхода)`}
											</button>
										{/if}
									{/each}
								</div>
							</div>

							<div class="mb-2 grid grid-cols-12 items-center font-mono-tech text-[10px] text-[var(--text-muted)]">
								<div class="col-span-3 pr-2 uppercase">Станок ЧПУ / Пост</div>
								<div class="col-span-9 flex justify-between border-b border-[var(--border-hairline)] pb-1">
									<span>0 мин</span>
									<span>{Math.round(horizonMin * 0.25)} мин</span>
									<span>{Math.round(horizonMin * 0.5)} мин</span>
									<span>{Math.round(horizonMin * 0.75)} мин</span>
									<span>{horizonMin} мин</span>
								</div>
							</div>

							<div class="space-y-2">
								{#each ganttMachines as m (m.id)}
									{@const rowTasks = tasksForMachine(m.id)}
									<div class="grid grid-cols-12 items-center gap-2">
										<button
											type="button"
											onclick={() => {
												plantStore.selectedMachineId = m.id;
												activeTab = 'mes';
											}}
											class="col-span-3 flex items-center justify-between border border-[var(--border-hairline)] bg-[var(--bg-primary)] px-2.5 py-2 text-left transition-colors hover:border-[var(--accent)]"
										>
											<div class="min-w-0">
												<div class="font-mono-tech flex items-center gap-1.5 text-[11px] font-bold text-[var(--text-primary)]">
													<span
														class={`h-2 w-2 shrink-0 rounded-full ${
															m.status === 'FAULT'
																? 'bg-red-500 animate-ping'
																: m.status === 'SETUP' || m.status === 'MAINTENANCE'
																	? 'bg-amber-400'
																	: 'bg-emerald-400'
														}`}
													></span>
													<span>{m.id}</span>
												</div>
												<div class="truncate text-[10px] text-[var(--text-muted)]">{m.name}</div>
											</div>
										</button>

										<div class="relative col-span-9 h-10 overflow-hidden border border-[var(--border-hairline)] bg-[var(--bg-primary)]">
											{#if m.status === 'FAULT' || m.status === 'MAINTENANCE'}
												<div class="flex h-full items-center justify-center bg-red-950/55 font-mono-tech text-[11px] font-bold text-red-300 uppercase">
													⛔ {m.status === 'FAULT' ? 'АВАРИЙНЫЙ ОСТАНОВ' : 'ОКНО РЕМОНТА ТОиР'} — ОПЕРАЦИИ ПЕРЕБРОШЕНЫ НА РЕЗЕРВ
												</div>
											{:else}
												{#each rowTasks as task (task.taskId)}
													{@const setupLeft = (task.setupStartMin / horizonMin) * 100}
													{@const setupWidth = Math.max(0.6, (task.setupDurationMin / horizonMin) * 100)}
													{@const runLeft = (task.runStartMin / horizonMin) * 100}
													{@const runWidth = Math.max(2.2, (task.runDurationMin / horizonMin) * 100)}

													<div
														style="left: {setupLeft}%; width: {setupWidth}%;"
														title={`Переналадка ${task.setupDurationMin} мин (${task.setupFamily})`}
														class={`absolute top-1.5 bottom-1.5 ${
															task.setupSaved ? 'bg-emerald-400/75' : 'bg-amber-400/80'
														}`}
													></div>

													<button
														type="button"
														onclick={() => (selectedGanttTask = task)}
														style="left: {runLeft}%; width: {runWidth}%;"
														class={`absolute top-1.5 bottom-1.5 flex items-center overflow-hidden border px-1.5 font-mono-tech text-[10px] font-bold transition-transform hover:z-10 hover:brightness-110 ${priorityBarColor(
															task.priority
														)}`}
													>
														<span class="truncate">{task.orderId}·Оп.{task.opCode}</span>
													</button>
												{/each}
											{/if}
										</div>
									</div>
								{/each}
							</div>
						</div>

						<div class="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-hairline)] pt-3 font-mono-tech text-xs">
							{#if selectedGanttTask}
								<div class="flex flex-wrap items-center gap-3">
									<span class="bg-[var(--accent)] px-2 py-0.5 font-bold text-white">{selectedGanttTask.orderId}</span>
									<span class="font-bold text-[var(--text-primary)]">{selectedGanttTask.opTitle}</span>
									<span class="text-[var(--text-secondary)]">
										Станок: <b>{selectedGanttTask.machineId}</b> · Наладка: <b>{selectedGanttTask.setupDurationMin} мин</b>
										{selectedGanttTask.setupSaved ? '(⚡ сэкономлено группировкой!)' : ''} · Работа: <b>{selectedGanttTask.runDurationMin} мин</b>
									</span>
								</div>
								<button
									type="button"
									onclick={() => {
										selectedPassportOrderId = selectedGanttTask!.orderId;
										activeTab = 'qms';
									}}
									class="text-[var(--accent)] underline hover:brightness-125"
								>
									Открыть цифровой паспорт партии →
								</button>
							{:else}
								<div class="flex flex-wrap items-center gap-4 text-[11px] text-[var(--text-muted)]">
									<span class="flex items-center gap-1.5"><i class="inline-block h-2.5 w-2.5 bg-[#ff3b00]"></i> P0 Срочный</span>
									<span class="flex items-center gap-1.5"><i class="inline-block h-2.5 w-2.5 bg-sky-600"></i> P1 Высокий</span>
									<span class="flex items-center gap-1.5"><i class="inline-block h-2.5 w-2.5 bg-emerald-600"></i> P2 Плановый</span>
									<span class="flex items-center gap-1.5"><i class="inline-block h-2.5 w-2.5 bg-amber-400"></i> Наладка (26 мин)</span>
									<span class="flex items-center gap-1.5"><i class="inline-block h-2.5 w-2.5 bg-emerald-400"></i> Групповая наладка (4 мин)</span>
								</div>
							{/if}
						</div>
					</div>
				</div>

			{:else if activeTab === 'mes'}
				<!-- ===================================================== -->
				<!-- TAB: MES DISPATCHER & GLOVE-READY OPERATOR HMI        -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
					<div class="space-y-5 lg:col-span-6">
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div class="mb-3 flex items-center justify-between">
								<h3 class="font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
									Сменная ведомость заказов ({snap.orders.length})
								</h3>
								<span class="font-mono-tech text-[10px] text-emerald-400">БЕЗБУМАЖНЫЙ КОНТУР MES</span>
							</div>

							<div class="space-y-2.5 max-h-[380px] overflow-y-auto pr-1">
								{#each snap.orders as ord (ord.id)}
									{@const pct = Math.min(100, Math.round((ord.qtyCompleted / Math.max(1, ord.qtyPlanned)) * 100))}
									<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-3">
										<div class="flex flex-wrap items-center justify-between gap-2 font-mono-tech text-xs">
											<div class="flex items-center gap-2">
												<span class="font-bold text-[var(--accent)]">{ord.id}</span>
												<span class="text-[10px] text-[var(--text-muted)]">{ord.erpRef}</span>
												<span class="border border-[var(--border-hairline)] px-1.5 py-0.5 text-[10px] font-bold">{ord.priority}</span>
											</div>
											<span class="text-[10px] font-bold text-emerald-400">Себест.: ${ord.actualCostUsd}</span>
										</div>

										<div class="mt-1.5 text-sm font-bold text-[var(--text-primary)]">{ord.productName}</div>
										<div class="font-mono-tech text-[11px] text-[var(--text-secondary)]">
											{ord.customer} · Плавка: {ord.heatCert}
										</div>

										<div class="mt-2.5 flex items-center gap-3">
											<div class="h-2 flex-1 bg-[var(--border-hairline)]">
												<div class="h-full bg-emerald-500 transition-all duration-300" style="width: {pct}%;"></div>
											</div>
											<span class="font-mono-tech text-xs font-bold text-[var(--text-primary)]">
												{ord.qtyCompleted}/{ord.qtyPlanned} шт ({pct}%)
											</span>
										</div>
									</div>
								{/each}
							</div>
						</div>

						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div class="mb-3 flex items-center justify-between font-mono-tech text-xs">
								<span class="font-bold text-[var(--text-primary)] uppercase">Сигналы e-Andon</span>
								<span class="text-[var(--accent)] font-bold">Открыто: {snap.kpis.openAndonAlerts}</span>
							</div>
							<div class="space-y-2 max-h-48 overflow-y-auto">
								{#each snap.andonAlerts as alert (alert.id)}
									<div class="flex items-center justify-between gap-3 border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5 font-mono-tech text-xs">
										<div>
											<div class="flex items-center gap-2">
												<span
													class={`px-1.5 py-0.5 text-[10px] font-bold ${
														alert.resolved
															? 'bg-white/10 text-[var(--text-muted)]'
															: alert.severity === 'CRITICAL'
																? 'bg-red-500 text-white'
																: 'bg-amber-400 text-black'
													}`}
												>
													{alert.resolved ? 'ЗАКРЫТ' : alert.category}
												</span>
												<span class="font-bold text-[var(--text-primary)]">{alert.machineId}</span>
											</div>
											<div class="mt-1 text-[11px] text-[var(--text-secondary)]">{alert.message}</div>
										</div>
										{#if !alert.resolved}
											<button
												type="button"
												onclick={() =>
													plantStore.mesAction({
														machineId: alert.machineId,
														action: 'RESOLVE_ANDON',
														andonId: alert.id
													})}
												class="shrink-0 border border-emerald-500/60 bg-emerald-500/15 px-2.5 py-1.5 text-[10px] font-bold text-emerald-300 hover:bg-emerald-500 hover:text-black"
											>
												Принять ✓
											</button>
										{/if}
									</div>
								{/each}
							</div>
						</div>
					</div>

					<div class="border-2 border-[var(--border-strong)] bg-[#0b0f15] p-5 text-[#f4f2ec] lg:col-span-6">
						<div class="flex flex-wrap items-center justify-between gap-3 border-b border-white/12 pb-3">
							<div>
								<div class="font-mono-tech text-[10px] font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
									ЦЕХОВОЙ ТЕРМИНАЛ ОПЕРАТОРА (HMI У СТАНКА)
								</div>
								<div class="mt-0.5 text-xs text-white/65">
									Экран рабочего у стойки ЧПУ — выберите пост и сдайте выработку в 1 клик:
								</div>
							</div>

							<select
								value={plantStore.selectedMachineId}
								onchange={(e) => (plantStore.selectedMachineId = (e.currentTarget as HTMLSelectElement).value)}
								class="border border-white/25 bg-[#131923] px-3 py-2 font-mono-tech text-xs font-bold text-white"
							>
								{#each snap.machines as m (m.id)}
									<option value={m.id}>{m.id} — {m.name}</option>
								{/each}
							</select>
						</div>

						{#if selectedMachine}
							<div class="mt-4 grid grid-cols-3 gap-2 font-mono-tech text-xs">
								<div class="border border-white/10 bg-white/[0.03] p-3">
									<div class="text-[10px] text-white/45 uppercase">Статус ПЛК</div>
									<div
										class={`mt-1 text-base font-bold ${
											selectedMachine.status === 'FAULT'
												? 'text-red-400'
												: selectedMachine.status === 'SETUP' || selectedMachine.status === 'MAINTENANCE'
													? 'text-amber-300'
													: 'text-emerald-400'
										}`}
									>
										{selectedMachine.status}
									</div>
								</div>
								<div class="border border-white/10 bg-white/[0.03] p-3">
									<div class="text-[10px] text-white/45 uppercase">Наряд / Оп.</div>
									<div class="mt-1 text-base font-bold text-white">
										{selectedMachine.currentOrderId} · {selectedMachine.currentOpCode}
									</div>
								</div>
								<div class="border border-white/10 bg-white/[0.03] p-3">
									<div class="text-[10px] text-white/45 uppercase">Выпуск смены</div>
									<div class="mt-1 text-base font-bold text-sky-400">
										{selectedMachine.partsShift} шт <span class="text-xs text-red-300">({selectedMachine.scrapShift} бр.)</span>
									</div>
								</div>
							</div>

							<div class="mt-3 border border-white/10 bg-white/[0.02] p-3.5">
								<div class="font-mono-tech text-[10px] text-white/50 uppercase">Обрабатываемая деталь</div>
								<div class="mt-0.5 text-base font-bold text-white">{selectedMachine.currentProduct}</div>
								<div class="mt-1 flex flex-wrap gap-4 font-mono-tech text-xs text-white/65">
									<span>Оператор: <b class="text-white">{selectedMachine.operatorName}</b></span>
									<span>Износ: <b class={selectedMachine.toolWearPct > 75 ? 'text-amber-400' : 'text-emerald-400'}>{selectedMachine.toolWearPct}%</b></span>
									<span>Ресурс RUL: <b class="text-sky-400">{selectedMachine.rulHours} ч</b></span>
								</div>
							</div>

							<div class="mt-4 grid grid-cols-2 gap-2.5 font-mono-tech text-xs">
								<button
									type="button"
									onclick={() =>
										plantStore.mesAction({
											machineId: selectedMachine.id,
											action: 'START_OP'
										})}
									class="border border-sky-500/60 bg-sky-500/20 py-3.5 font-bold text-sky-200 uppercase transition-colors hover:bg-sky-500 hover:text-black"
								>
									▶ Пуск операции ЧПУ
								</button>

								<button
									type="button"
									onclick={() =>
										plantStore.mesAction({
											machineId: selectedMachine.id,
											action: 'REPORT_GOOD',
											qty: 12
										})}
									class="border border-emerald-500 bg-emerald-600 py-3.5 font-bold text-white uppercase transition-colors hover:bg-emerald-500"
								>
									✓ Сдать +12 годных дет.
								</button>

								<button
									type="button"
									onclick={() =>
										plantStore.mesAction({
											machineId: selectedMachine.id,
											action: 'REPLACE_TOOL'
										})}
									class="border border-white/20 bg-white/5 py-3 font-bold text-white uppercase hover:border-white hover:bg-white/15"
								>
									🔧 Смена пластины (Sandvik)
								</button>

								<button
									type="button"
									onclick={() =>
										plantStore.mesAction({
											machineId: selectedMachine.id,
											action: 'RAISE_ANDON',
											reason: 'ВЫЗОВ НАЛАДЧИКА / КОНТРОЛЬ ОТК'
										})}
									class="border border-amber-500/60 bg-amber-500/20 py-3 font-bold text-amber-200 uppercase hover:bg-amber-500 hover:text-black"
								>
									🔔 Вызвать наладчика (Andon)
								</button>
							</div>

							<div class="mt-4 grid grid-cols-1 gap-3 border-t border-white/10 pt-3 sm:grid-cols-2">
								<div>
									<label for="hmi-scrap" class="font-mono-tech block text-[10px] text-white/50 uppercase">Фиксация брака ОТК</label>
									<div class="mt-1 flex gap-1.5">
										<select
											id="hmi-scrap"
											bind:value={scrapReason}
											class="min-w-0 flex-1 border border-white/20 bg-[#131923] px-2 py-2 text-[11px] text-white"
										>
											<option value="DEF-01 Биение диаметра > 0.015 мм">Биение &gt; 0.015 мм</option>
											<option value="DEF-02 Скол режущей кромки">Скол кромки</option>
											<option value="DEF-03 Пористость сварного шва">Дефект шва</option>
										</select>
										<button
											type="button"
											onclick={() =>
												plantStore.mesAction({
													machineId: selectedMachine.id,
													action: 'REPORT_SCRAP',
													qty: 1,
													reason: scrapReason
												})}
											class="border border-red-500/60 bg-red-500/20 px-3 py-2 font-mono-tech text-xs font-bold text-red-200 hover:bg-red-500 hover:text-white"
										>
											+1 Брак
										</button>
									</div>
								</div>

								<div>
									<label for="hmi-ovr" class="font-mono-tech flex justify-between text-[10px] text-white/50 uppercase">
										<span>Коррекция шпинделя ЧПУ</span>
										<b class="text-sky-400">{spindleOverridePct}%</b>
									</label>
									<div class="mt-1.5 flex items-center gap-2">
										<input
											id="hmi-ovr"
											type="range"
											min="75"
											max="120"
											step="5"
											bind:value={spindleOverridePct}
											onchange={() =>
												plantStore.mesAction({
													machineId: selectedMachine.id,
													action: 'SPINDLE_OVERRIDE',
													override: spindleOverridePct / 100
												})}
											class="w-full accent-[#ff3b00]"
										/>
									</div>
								</div>
							</div>
						{/if}
					</div>
				</div>

			{:else if activeTab === 'scada'}
				<!-- ===================================================== -->
				<!-- TAB: SCADA / PLC LIVE OSCILLOSCOPE TELEMETRY          -->
				<!-- ===================================================== -->
				<div class="space-y-5">
					<div class="flex flex-wrap gap-1.5">
						{#each snap.machines as m (m.id)}
							{@const sel = selectedMachine?.id === m.id}
							<button
								type="button"
								onclick={() => (plantStore.selectedMachineId = m.id)}
								class={`font-mono-tech flex items-center gap-2 border px-3 py-2 text-xs font-bold transition-colors ${
									sel
										? 'border-[var(--accent)] bg-[var(--accent)] text-white'
										: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
								}`}
							>
								<span
									class={`h-2 w-2 rounded-full ${
										m.status === 'FAULT'
											? 'bg-red-400'
											: m.status === 'SETUP' || m.status === 'MAINTENANCE'
												? 'bg-amber-400'
												: 'bg-emerald-400'
									}`}
								></span>
								<span>{m.id}</span>
								<span class="text-[10px] opacity-75">{m.spindleLoadPct}%</span>
							</button>
						{/each}
					</div>

					{#if selectedMachine}
						<div class="flex flex-wrap items-center justify-between gap-4 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div>
								<div class="font-mono-tech text-[11px] text-[var(--accent)] uppercase">
									ПРЯМОЙ ПОТОК ТЕЛЕМЕТРИИ КОНТРОЛЛЕРА · {selectedMachine.protocol} · {selectedMachine.ipAddress}
								</div>
								<h3 class="font-industrial mt-0.5 text-xl font-bold text-[var(--text-primary)] uppercase">
									{selectedMachine.name} ({selectedMachine.brand})
								</h3>
							</div>

							<button
								type="button"
								onclick={() => plantStore.toggleFault(selectedMachine.id)}
								class={`font-mono-tech border px-4 py-2 text-xs font-bold uppercase ${
									selectedMachine.status === 'FAULT'
										? 'border-emerald-400 bg-emerald-500 text-black'
										: 'border-red-500 bg-red-500/15 text-red-400 hover:bg-red-500 hover:text-white'
								}`}
							>
								{selectedMachine.status === 'FAULT' ? '✓ Сбросить аварию ПЛК' : '⚠ Вызвать перегрузку шпинделя'}
							</button>
						</div>

						<div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
							<div class="border border-[var(--border-hairline)] bg-[#090d12] p-4 text-white">
								<div class="flex items-baseline justify-between font-mono-tech">
									<span class="text-[10px] text-white/50 uppercase">Нагрузка привода (%)</span>
									<span class="text-xl font-bold text-sky-400">{selectedMachine.spindleLoadPct}%</span>
								</div>
								<svg viewBox="0 0 360 76" class="mt-3 h-24 w-full overflow-visible border-b border-white/10">
									<path
										d={buildSparklinePath(selectedMachine.history, (p) => p.loadPct, 0, 100)}
										fill="none"
										stroke="#38bdf8"
										stroke-width="2.2"
									/>
								</svg>
								<div class="mt-2 flex justify-between font-mono-tech text-[10px] text-white/50">
									<span>Ток: {selectedMachine.motorCurrentA} A</span>
									<span>Обороты: {selectedMachine.spindleRpm} RPM</span>
								</div>
							</div>

							<div class="border border-[var(--border-hairline)] bg-[#090d12] p-4 text-white">
								<div class="flex items-baseline justify-between font-mono-tech">
									<span class="text-[10px] text-white/50 uppercase">Вибрация узла (ISO 10816)</span>
									<span class="text-xl font-bold {selectedMachine.vibrationMmS > 4.5 ? 'text-red-400' : 'text-emerald-400'}">
										{selectedMachine.vibrationMmS} мм/с
									</span>
								</div>
								<svg viewBox="0 0 360 76" class="mt-3 h-24 w-full overflow-visible border-b border-white/10">
									<line x1="0" y1="32" x2="360" y2="32" stroke="#ef4444" stroke-dasharray="4 4" stroke-width="1" />
									<path
										d={buildSparklinePath(selectedMachine.history, (p) => p.vibration, 0, 8)}
										fill="none"
										stroke={selectedMachine.vibrationMmS > 4.5 ? '#ef4444' : '#10b981'}
										stroke-width="2.2"
									/>
								</svg>
								<div class="mt-2 flex justify-between font-mono-tech text-[10px] text-white/50">
									<span>Порог тревоги: 4.50 мм/с</span>
									<span>Индекс здоровья: {selectedMachine.healthScore}%</span>
								</div>
							</div>

							<div class="border border-[var(--border-hairline)] bg-[#090d12] p-4 text-white">
								<div class="flex items-baseline justify-between font-mono-tech">
									<span class="text-[10px] text-white/50 uppercase">Температура / Энергия</span>
									<span class="text-xl font-bold text-amber-400">
										{selectedMachine.temperatureC}°C · {selectedMachine.powerKw} кВт
									</span>
								</div>
								<svg viewBox="0 0 360 76" class="mt-3 h-24 w-full overflow-visible border-b border-white/10">
									<path
										d={buildSparklinePath(selectedMachine.history, (p) => p.tempC, 18, 80)}
										fill="none"
										stroke="#f59e0b"
										stroke-width="2.2"
									/>
								</svg>
								<div class="mt-2 flex justify-between font-mono-tech text-[10px] text-white/50">
									<span>Смена: {selectedMachine.energyKwhShift} кВт·ч</span>
									<span>Такт: {selectedMachine.cycleTimeSec} с</span>
								</div>
							</div>
						</div>
					{/if}
				</div>

			{:else if activeTab === 'wms'}
				<!-- ===================================================== -->
				<!-- TAB: WMS ADDRESS WAREHOUSE, LOTS & AGV DISPATCH       -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 xl:grid-cols-12">
					<div class="space-y-4 xl:col-span-8">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<h3 class="font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
								Топология адресного хранения WMS (Сырьё · НЗП · Готовая продукция)
							</h3>
							<span class="font-mono-tech text-[11px] text-[var(--text-muted)]">
								FIFO резервирование под заказы APS · Штрихкодирование DataMatrix
							</span>
						</div>

						<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
							{#each snap.warehouse as cell (cell.cellId)}
								{@const fillPct = Math.min(100, Math.round((cell.qty / Math.max(1, cell.capacity)) * 100))}
								<div class="flex flex-col justify-between border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
									<div>
										<div class="flex items-center justify-between font-mono-tech text-[11px]">
											<span class="font-bold text-[var(--accent)]">{cell.cellId}</span>
											<span class="border border-[var(--border-hairline)] px-1.5 py-0.5 text-[9px] uppercase">
												{cell.zoneLabel}
											</span>
										</div>
										<div class="mt-1.5 text-xs font-bold text-[var(--text-primary)]">{cell.materialName}</div>
										<div class="font-mono-tech mt-1 text-[10px] text-[var(--text-muted)]">
											Партия: {cell.lotNumber} · {cell.heatCert}
										</div>
									</div>

									<div class="mt-3">
										<div class="flex justify-between font-mono-tech text-[11px]">
											<span>Остаток: <b>{cell.qty} {cell.unit}</b></span>
											<span class="text-amber-400">Резерв: {cell.reservedQty}</span>
										</div>
										<div class="mt-1.5 h-2 w-full bg-[var(--border-hairline)]">
											<div
												class={`h-full transition-all ${
													cell.zone === 'RAW'
														? 'bg-sky-500'
														: cell.zone === 'WIP'
															? 'bg-amber-500'
															: 'bg-emerald-500'
												}`}
												style="width: {fillPct}%;"
											></div>
										</div>
									</div>
								</div>
							{/each}
						</div>
					</div>

					<div class="space-y-4 xl:col-span-4">
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3">
							<div class="font-mono-tech text-[10px] font-bold text-sky-400 uppercase">
								1. Приёмка плавки металла на склад сырья
							</div>
							<div class="flex gap-2">
								<select
									bind:value={selectedRawCell}
									class="flex-1 border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs"
								>
									{#each snap.warehouse.filter((c) => c.zone === 'RAW') as c (c.cellId)}
										<option value={c.cellId}>{c.cellId} — {c.materialName}</option>
									{/each}
								</select>
								<button
									type="button"
									onclick={() =>
										plantStore.wmsAction({
											action: 'RECEIVE_LOT',
											cellId: selectedRawCell,
											qty: 600
										})}
									class="bg-sky-600 px-3.5 py-2 font-mono-tech text-xs font-bold text-white uppercase hover:bg-sky-500"
								>
									+600 кг
								</button>
							</div>
						</div>

						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3">
							<div class="font-mono-tech text-[10px] font-bold text-amber-400 uppercase">
								2. Внутрицеховая логистика (Флот AGV)
							</div>
							<div class="space-y-2">
								{#each snap.agvs as agv (agv.id)}
									<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2 font-mono-tech text-[11px]">
										<div class="flex justify-between">
											<span class="font-bold text-[var(--text-primary)]">{agv.id} · {agv.fromNode} → {agv.toNode}</span>
											<span class="text-emerald-400">🔋 {agv.batteryPct}%</span>
										</div>
										<div class="mt-1 h-1.5 w-full bg-[var(--border-hairline)]">
											<div class="h-full bg-amber-400 transition-all" style="width: {agv.progressPct}%;"></div>
										</div>
									</div>
								{/each}
							</div>
							<div class="flex gap-2">
								<select
									bind:value={agvTargetMachine}
									class="flex-1 border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs"
								>
									{#each ganttMachines as m (m.id)}
										<option value={m.id}>Подать заготовки на {m.id}</option>
									{/each}
								</select>
								<button
									type="button"
									onclick={() =>
										plantStore.wmsAction({
											action: 'DISPATCH_AGV',
											cellId: selectedRawCell,
											targetMachine: agvTargetMachine
										})}
									class="bg-amber-500 px-3.5 py-2 font-mono-tech text-xs font-bold text-black uppercase hover:bg-amber-400"
								>
									Отправить
								</button>
							</div>
						</div>

						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-2.5">
							<div class="font-mono-tech text-[10px] font-bold text-emerald-400 uppercase">
								3. Отгрузка готовой продукции (Док №1 + ЭДО ТТН)
							</div>
							<input
								type="text"
								bind:value={truckPlateInput}
								placeholder="Госномер тягача"
								class="w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 font-mono-tech text-xs"
							/>
							<input
								type="text"
								bind:value={shipCustomerInput}
								placeholder="Грузополучатель"
								class="w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs"
							/>
							<button
								type="button"
								onclick={() =>
									plantStore.wmsAction({
										action: 'SHIP_TRUCK',
										truckPlate: truckPlateInput,
										customer: shipCustomerInput
									})}
								class="w-full bg-emerald-600 py-2.5 font-mono-tech text-xs font-bold text-white uppercase hover:bg-emerald-500"
							>
								🚛 Опломбировать фуру и выгрузить ТТН в 1C
							</button>
						</div>
					</div>
				</div>

			{:else if activeTab === 'qms'}
				<!-- ===================================================== -->
				<!-- TAB: QMS CMM INSPECTION & PRINTABLE QR PASSPORT       -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
					<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5 lg:col-span-7">
						<div class="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] pb-4">
							<div>
								<div class="font-mono-tech text-[10px] font-bold text-[var(--accent)] uppercase">
									СКВОЗНАЯ ПРОСЛЕЖИВАЕМОСТЬ (AS-BUILT DIGITAL PASSPORT)
								</div>
								<h3 class="font-industrial mt-0.5 text-xl font-bold text-[var(--text-primary)] uppercase">
									Цифровой паспорт партии
								</h3>
							</div>

							<div class="flex flex-wrap items-center gap-2">
								<select
									bind:value={selectedPassportOrderId}
									onchange={() => plantStore.loadPassport(selectedPassportOrderId)}
									class="border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 font-mono-tech text-xs font-bold"
								>
									{#each snap.orders as o (o.id)}
										<option value={o.id}>{o.id} · {o.lotNumber}</option>
									{/each}
								</select>
								<button
									type="button"
									onclick={() => (printModalOpen = true)}
									class="bg-[var(--accent)] px-3.5 py-2 font-mono-tech text-xs font-bold text-white uppercase hover:brightness-110"
								>
									🖨 Печатный паспорт (QR)
								</button>
							</div>
						</div>

						{#if plantStore.passport}
							{@const pass = plantStore.passport}
							<div class="mt-4 space-y-3">
								{#each pass.chain as node (node.step)}
									<div class="relative border-l-2 border-[var(--accent)] bg-[var(--bg-primary)] p-3.5 pl-4">
										<div class="flex flex-wrap items-center justify-between gap-2 font-mono-tech text-[11px]">
											<span class="font-bold text-[var(--accent)]">{node.step} // {node.stage}</span>
											<span class="border border-[var(--border-hairline)] px-2 py-0.5 text-[10px] text-emerald-400">
												{node.status}
											</span>
										</div>
										<div class="mt-1 text-sm font-bold text-[var(--text-primary)]">{node.title}</div>
										<div class="mt-2 grid grid-cols-1 gap-1.5 sm:grid-cols-3 font-mono-tech text-[11px]">
											{#each Object.entries(node.details) as [k, v] (k)}
												<div class="bg-[var(--bg-card)] px-2 py-1">
													<span class="text-[var(--text-muted)]">{k}: </span>
													<b class="text-[var(--text-primary)]">{v}</b>
												</div>
											{/each}
										</div>
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<div class="space-y-4 lg:col-span-5">
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3">
							<div class="font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
								Стенд 3D-контроля геометрии КИМ ZEISS Contura
							</div>
							<p class="text-xs text-[var(--text-secondary)]">
								Запустите инструментальный замер выбранной партии — протокол мгновенно попадёт в цифровой паспорт и статистику SPC:
							</p>
							<div class="grid grid-cols-2 gap-2 font-mono-tech text-xs">
								<button
									type="button"
									onclick={() => plantStore.runInspection(selectedPassportOrderId, false)}
									class="bg-emerald-600 py-2.5 font-bold text-white uppercase hover:bg-emerald-500"
								>
									✓ Провести замер КИМ
								</button>
								<button
									type="button"
									onclick={() => plantStore.runInspection(selectedPassportOrderId, true)}
									class="border border-amber-500/60 bg-amber-500/15 py-2.5 font-bold text-amber-300 uppercase hover:bg-amber-500 hover:text-black"
								>
									⚠ Тест выхода за допуск
								</button>
							</div>
						</div>

						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div class="mb-3 font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
								Журнал протоколов измерений ОТК ({snap.qualityChecks.length})
							</div>
							<div class="space-y-2 max-h-[360px] overflow-y-auto">
								{#each snap.qualityChecks as qc (qc.id)}
									<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-3 font-mono-tech text-xs">
										<div class="flex items-center justify-between">
											<span class="font-bold text-[var(--text-primary)]">{qc.id} · {qc.orderId}</span>
											<span
												class={`px-2 py-0.5 text-[10px] font-bold ${
													qc.passed ? 'bg-emerald-500/20 text-emerald-300' : 'bg-red-500/25 text-red-300'
												}`}
											>
												{qc.passed ? `ГОДЕН · Cpk ${qc.cpk}` : 'БРАК / УДЕРЖАНИЕ'}
											</span>
										</div>
										<div class="mt-1 text-[11px] text-[var(--text-secondary)]">{qc.parameter}</div>
										<div class="mt-1 text-[11px] text-[var(--text-muted)]">
											Номинал: <b>{qc.nominalMm}±{qc.toleranceMm} мм</b> · Факт: <b class="text-[var(--text-primary)]">{qc.measuredMm} мм</b> ({qc.deviationMm > 0 ? `+${qc.deviationMm}` : qc.deviationMm} мм)
										</div>
									</div>
								{/each}
							</div>
						</div>
					</div>
				</div>

			{:else if activeTab === 'cmms'}
				<!-- ===================================================== -->
				<!-- TAB: CMMS / ТОиР MAINTENANCE & PREDICTIVE RUL         -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
					<!-- Left: Predictive Reliability & Health Matrix -->
					<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 lg:col-span-6">
						<div class="mb-3 font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
							Мониторинг остаточного ресурса узлов (RUL &amp; MTBF)
						</div>
						<div class="space-y-2.5 max-h-[460px] overflow-y-auto">
							{#each snap.machines as m (m.id)}
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-3 font-mono-tech text-xs">
									<div class="flex items-center justify-between">
										<span class="font-bold text-[var(--text-primary)]">{m.id} — {m.name}</span>
										<span class={m.healthScore < 80 ? 'text-amber-400 font-bold' : 'text-emerald-400 font-bold'}>
											Здоровье: {m.healthScore}%
										</span>
									</div>
									<div class="mt-1.5 flex flex-wrap justify-between text-[11px] text-[var(--text-secondary)]">
										<span>Прогноз RUL: <b>{m.rulHours} ч</b></span>
										<span>MTBF: <b>{m.mtbfHours} ч</b></span>
										<span>MTTR: <b>{m.mttrMin} мин</b></span>
										<span>Износ: <b>{m.toolWearPct}%</b></span>
									</div>
									<div class="mt-2 h-1.5 w-full bg-[var(--border-hairline)]">
										<div
											class={`h-full ${m.healthScore < 50 ? 'bg-red-500' : m.healthScore < 88 ? 'bg-amber-400' : 'bg-emerald-500'}`}
											style="width: {m.healthScore}%;"
										></div>
									</div>
								</div>
							{/each}
						</div>
					</div>

					<!-- Right: CMMS Work Orders & Dispatch -->
					<div class="space-y-4 lg:col-span-6">
						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3">
							<div class="font-mono-tech text-xs font-bold text-[var(--accent)] uppercase">
								+ Создать ремонтный наряд службы главного механика (ТОиР)
							</div>
							<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
								<select
									bind:value={cmmsMachineId}
									class="border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 font-mono-tech text-xs"
								>
									{#each snap.machines as m (m.id)}
										<option value={m.id}>{m.id} — {m.name}</option>
									{/each}
								</select>
								<input
									type="text"
									bind:value={cmmsSpare}
									placeholder="Требуемая запчасть со склада"
									class="border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs"
								/>
							</div>
							<input
								type="text"
								bind:value={cmmsTitle}
								placeholder="Регламентная работа"
								class="w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs"
							/>
							<button
								type="button"
								onclick={() =>
									plantStore.cmmsAction({
										action: 'CREATE_TICKET',
										machineId: cmmsMachineId,
										title: cmmsTitle,
										sparePart: cmmsSpare
									})}
								class="w-full bg-[var(--accent)] py-2.5 font-mono-tech text-xs font-bold text-white uppercase hover:brightness-110"
							>
								Зарегистрировать наряд ППР / ТОиР
							</button>
						</div>

						<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
							<div class="mb-3 font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
								Журнал нарядов ТОиР ({snap.maintenance.length})
							</div>
							<div class="space-y-2.5 max-h-[300px] overflow-y-auto">
								{#each snap.maintenance as tk (tk.id)}
									<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-3 font-mono-tech text-xs">
										<div class="flex flex-wrap items-center justify-between gap-2">
											<span class="font-bold text-[var(--accent)]">{tk.id} · {tk.machineId} ({tk.type})</span>
											<span
												class={`px-2 py-0.5 text-[10px] font-bold ${
													tk.status === 'COMPLETED'
														? 'bg-emerald-500/20 text-emerald-300'
														: tk.status === 'IN_PROGRESS'
															? 'bg-amber-500/20 text-amber-300'
															: 'bg-sky-500/20 text-sky-300'
												}`}
											>
												{tk.status}
											</span>
										</div>
										<div class="mt-1 font-sans text-xs font-semibold text-[var(--text-primary)]">{tk.title}</div>
										<div class="mt-1 text-[11px] text-[var(--text-muted)]">З/Ч: {tk.sparePart} · Исполнитель: {tk.technician}</div>

										{#if tk.status !== 'COMPLETED'}
											<div class="mt-2.5 flex gap-2">
												{#if tk.status === 'OPEN'}
													<button
														type="button"
														onclick={() => plantStore.cmmsAction({ action: 'START_REPAIR', ticketId: tk.id })}
														class="border border-amber-500/60 bg-amber-500/15 px-3 py-1 text-[10px] font-bold text-amber-300 hover:bg-amber-500 hover:text-black"
													>
														Вывести в ремонт
													</button>
												{/if}
												<button
													type="button"
													onclick={() => plantStore.cmmsAction({ action: 'COMPLETE_REPAIR', ticketId: tk.id })}
													class="bg-emerald-600 px-3 py-1 text-[10px] font-bold text-white hover:bg-emerald-500"
												>
													✓ Завершить ремонт и вернуть в строй
												</button>
											</div>
										{/if}
									</div>
								{/each}
							</div>
						</div>
					</div>
				</div>

			{:else if activeTab === 'erp'}
				<!-- ===================================================== -->
				<!-- TAB: PLM/BOM BUILDER, 1C:ERP & GO PROMETHEUS METRICS  -->
				<!-- ===================================================== -->
				<div class="grid grid-cols-1 gap-6 xl:grid-cols-12">
					<!-- Column 1: PLM / BOM Technological Constructor -->
					<form onsubmit={submitNewBom} class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 space-y-3 xl:col-span-4">
						<div class="font-mono-tech text-[10px] font-bold text-[var(--accent)] uppercase">
							Конструктор техкарт изделий (PLM / BOM)
						</div>
						<p class="text-xs text-[var(--text-secondary)]">
							Добавьте собственное изделие в каталог завода — оно сразу станет доступно для планирования в APS:
						</p>
						<div>
							<label for="bom-draw" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Номер чертежа</label>
							<input id="bom-draw" type="text" bind:value={bomDrawing} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 font-mono-tech text-xs" />
						</div>
						<div>
							<label for="bom-name" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Наименование детали / узла</label>
							<input id="bom-name" type="text" bind:value={bomName} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-3 py-2 text-xs" />
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div>
								<label for="bom-sku" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Сырьё WMS</label>
								<select id="bom-sku" bind:value={bomSku} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2 py-2 font-mono-tech text-xs">
									<option value="MAT-STEEL-40XH">Сталь 40ХН2МА</option>
									<option value="MAT-ALU-AK9">Сплав АК9ч</option>
									<option value="MAT-COPPER-M1">Медь М1Т</option>
									<option value="MAT-TI-VT6">Титан ВТ6</option>
								</select>
							</div>
							<div>
								<label for="bom-qty" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Норма (кг/шт)</label>
								<input id="bom-qty" type="number" step="0.2" bind:value={bomRawQty} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs" />
							</div>
						</div>
						<div class="grid grid-cols-2 gap-2">
							<div>
								<label for="bom-cost" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Сырьё ($)</label>
								<input id="bom-cost" type="number" bind:value={bomCost} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs" />
							</div>
							<div>
								<label for="bom-price" class="font-mono-tech block text-[10px] text-[var(--text-muted)] uppercase">Отпускная ($)</label>
								<input id="bom-price" type="number" bind:value={bomPrice} class="mt-1 w-full border border-[var(--border-strong)] bg-[var(--bg-primary)] px-2.5 py-2 font-mono-tech text-xs" />
							</div>
						</div>
						<button type="submit" class="w-full bg-[var(--accent)] py-2.5 font-mono-tech text-xs font-bold text-white uppercase hover:brightness-110">
							+ Утвердить техкарту в Go-ядре
						</button>
					</form>

					<!-- Column 2: 1C:ERP Sync Log -->
					<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 xl:col-span-4">
						<div class="mb-3 flex items-center justify-between border-b border-[var(--border-hairline)] pb-3">
							<div class="font-mono-tech text-xs font-bold text-[var(--text-primary)] uppercase">
								Обмен с 1C:ERP УП 2.5
							</div>
							<button
								type="button"
								onclick={() => plantStore.syncErp()}
								class="bg-sky-600 px-3 py-1.5 font-mono-tech text-[11px] font-bold text-white uppercase hover:bg-sky-500"
							>
								⇄ Сверка 1C
							</button>
						</div>
						<div class="space-y-2 max-h-[340px] overflow-y-auto">
							{#each snap.erpSyncLog as rec (rec.id)}
								<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-2.5 font-mono-tech text-xs">
									<div class="flex justify-between">
										<span class="font-bold text-sky-400">{rec.direction}</span>
										<span class="text-[10px] text-emerald-400">{rec.latencyMs} мс</span>
									</div>
									<div class="mt-1 font-bold text-[var(--text-primary)]">{rec.docType} № {rec.docNumber}</div>
									<div class="mt-0.5 text-[11px] text-[var(--text-secondary)]">{rec.summary}</div>
								</div>
							{/each}
						</div>
					</div>

					<!-- Column 3: Go Native Runtime + Prometheus Metrics -->
					<div class="border border-[var(--border-hairline)] bg-[#090d12] p-4 text-white xl:col-span-4">
						<div class="font-mono-tech text-[10px] font-bold text-emerald-400 uppercase">
							МОНИТОР СЕРВЕРА GO &amp; PROMETHEUS METRICS
						</div>
						<div class="mt-3 grid grid-cols-2 gap-2 font-mono-tech text-xs">
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45">GO TOOLCHAIN</div>
								<div class="mt-0.5 font-bold text-emerald-400">{snap.runtime.goVersion}</div>
							</div>
							<div class="border border-white/10 bg-white/[0.03] p-2">
								<div class="text-[9px] text-white/45">RAM / ГОРУТИНЫ</div>
								<div class="mt-0.5 font-bold">{snap.runtime.heapAllocMb} МБ · {snap.runtime.goroutines}</div>
							</div>
						</div>

						<div class="mt-3 flex flex-wrap gap-1.5 font-mono-tech text-[10px]">
							{#each ['/api/v1/metrics', '/api/v1/health', '/api/v1/traceability?id=ORD-2401'] as ep (ep)}
								<button
									type="button"
									onclick={() => inspectApiEndpoint(ep)}
									class="border border-white/20 bg-white/5 px-2 py-1 text-sky-300 hover:border-sky-400"
								>
									GET {ep}
								</button>
							{/each}
						</div>

						{#if rawApiOutput}
							<pre class="mt-3 max-h-56 overflow-auto border border-white/10 bg-black/70 p-2.5 font-mono-tech text-[10px] text-emerald-300">{rawApiOutput}</pre>
						{:else}
							<div class="mt-3 border border-white/10 bg-black/40 p-3 font-mono-tech text-[11px] text-white/50">
								Нажмите <code class="text-sky-300">GET /api/v1/metrics</code> для просмотра живых метрик Prometheus или проверки JSON-ответов ядра ({rawApiEndpoint}).
							</div>
						{/if}
					</div>
				</div>
			{/if}
		</div>

		<!-- Live Unified ISA-95 Event Log Stream Footer -->
		<div class="mt-4 border border-[var(--border-hairline)] bg-[#090c10] p-3.5 font-mono-tech text-xs text-[#f4f2ec]">
			<div class="mb-2 flex items-center justify-between border-b border-white/10 pb-2 text-[10px] text-white/50 uppercase">
				<span>ЖУРНАЛ СОБЫТИЙ ПРОМЫШЛЕННОЙ ШИНЫ (ISA-95 AUDIT STREAM · WAL PERSISTED)</span>
				<span class="text-emerald-400">● ВРЕМЯ СЕРВЕРА: {snap.serverTime}</span>
			</div>
			<div class="grid grid-cols-1 gap-1.5 max-h-28 overflow-y-auto md:grid-cols-2">
				{#each snap.eventLogs.slice(0, 8) as ev (ev.id)}
					<div class="truncate text-[11px]">
						<span class="text-white/40">[{ev.timestamp}]</span>
						<span
							class={`ml-1 font-bold ${
								ev.severity === 'critical'
									? 'text-red-400'
									: ev.severity === 'warning'
										? 'text-amber-300'
										: ev.severity === 'success'
											? 'text-emerald-400'
											: 'text-sky-400'
							}`}
						>
							[{ev.subsystem}]
						</span>
						<span class="text-white/85"> {ev.message}</span>
					</div>
				{/each}
			</div>
		</div>
	</div>
</section>

<!-- Command Palette Modal (Ctrl+K) -->
{#if commandPaletteOpen}
	<div class="fixed inset-0 z-[165] flex items-start justify-center bg-black/70 pt-20 p-4 backdrop-blur-xs">
		<div class="w-full max-w-xl border border-[var(--border-strong)] bg-[var(--bg-primary)] shadow-2xl">
			<div class="flex items-center border-b border-[var(--border-hairline)] px-4 py-3">
				<span class="mr-3 text-[var(--accent)]">🔍</span>
				<input
					type="text"
					bind:value={commandQuery}
					placeholder="Введите код станка (CNC-01), заказа (ORD-2401) или изделия..."
					class="w-full bg-transparent font-mono-tech text-xs text-[var(--text-primary)] focus:outline-none"
				/>
				<button
					type="button"
					onclick={() => (commandPaletteOpen = false)}
					class="font-mono-tech text-xs text-[var(--text-muted)] hover:text-[var(--text-primary)]"
				>
					ESC
				</button>
			</div>
			<div class="divide-y divide-[var(--border-hairline)] max-h-80 overflow-y-auto">
				{#each quickSearchItems as item (item.label)}
					<button
						type="button"
						onclick={item.act}
						class="flex w-full items-center justify-between px-4 py-3 text-left transition-colors hover:bg-[var(--bg-elevated)]"
					>
						<span class="font-mono-tech text-xs font-bold text-[var(--text-primary)]">{item.label}</span>
						<span class="font-mono-tech text-[11px] text-[var(--text-muted)]">{item.sub}</span>
					</button>
				{/each}
			</div>
		</div>
	</div>
{/if}

<PrintablePassportModal
	passport={plantStore.passport}
	open={printModalOpen}
	onclose={() => (printModalOpen = false)}
/>
