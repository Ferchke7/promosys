import { browser } from '$app/env';

export type MachineStatus = 'RUNNING' | 'SETUP' | 'IDLE' | 'FAULT' | 'MAINTENANCE';

export interface TelemetryPoint {
	ts: string;
	rpm: number;
	loadPct: number;
	currentA: number;
	vibration: number;
	tempC: number;
	powerKw: number;
}

export interface Machine {
	id: string;
	code: string;
	name: string;
	brand: string;
	department: string;
	workCenterGroup: string;
	protocol: string;
	ipAddress: string;
	zone3d: string;
	position3d: [number, number, number];
	status: MachineStatus;
	faultReason?: string;
	currentOrderId: string;
	currentOpCode: string;
	currentProduct: string;
	operatorName: string;
	spindleRpm: number;
	targetRpm: number;
	feedRateMmMin: number;
	spindleLoadPct: number;
	motorCurrentA: number;
	vibrationMmS: number;
	temperatureC: number;
	coolantBar: number;
	powerKw: number;
	energyKwhShift: number;
	toolWearPct: number;
	cycleTimeSec: number;
	partsShift: number;
	scrapShift: number;
	availability: number;
	performance: number;
	quality: number;
	oee: number;
	mtbfHours: number;
	mttrMin: number;
	rulHours: number;
	healthScore: number;
	history: TelemetryPoint[];
}

export interface RoutingStep {
	opCode: string;
	title: string;
	workCenterGroup: string;
	setupFamily: string;
	baseCycleSec: number;
	nominalDimMm: number;
	toleranceMm: number;
}

export interface ProductBOM {
	id: string;
	drawingNumber: string;
	name: string;
	materialSpec: string;
	rawMaterialSku: string;
	rawQtyPerUnit: number;
	rawUnit: string;
	unitWeightKg: number;
	materialCostUsd: number;
	targetPriceUsd: number;
	operations: RoutingStep[];
}

export interface WorkOrder {
	id: string;
	erpRef: string;
	customer: string;
	productId: string;
	productName: string;
	lotNumber: string;
	heatCert: string;
	priority: string;
	qtyPlanned: number;
	qtyCompleted: number;
	qtyScrap: number;
	status: string;
	currentOpCode: string;
	createdAt: string;
	dueOffsetMin: number;
	estimatedFinishMin: number;
	onTime: boolean;
	plannedCostUsd: number;
	actualCostUsd: number;
	marginPct: number;
}

export interface GanttTask {
	taskId: string;
	orderId: string;
	customer: string;
	productId: string;
	productName: string;
	priority: string;
	opCode: string;
	opTitle: string;
	machineId: string;
	machineName: string;
	setupFamily: string;
	setupStartMin: number;
	runStartMin: number;
	endMin: number;
	setupDurationMin: number;
	runDurationMin: number;
	qty: number;
	progressPct: number;
	status: string;
	dueOffsetMin: number;
	isLate: boolean;
	setupSaved: boolean;
}

export interface ScheduleResult {
	algorithm: string;
	lastSolvedAt: string;
	solveTimeUs: number;
	totalTasks: number;
	makespanMin: number;
	totalSetupMin: number;
	setupSavedMin: number;
	setupReductionPct: number;
	onTimeOrdersPct: number;
	lateOrdersCount: number;
	avgUtilizationPct: number;
	fifoMakespanMin: number;
	fifoSetupMin: number;
	fifoLateOrdersCount: number;
	tasks: GanttTask[];
	fifoTasks: GanttTask[];
}

export interface WarehouseCell {
	cellId: string;
	zone: 'RAW' | 'WIP' | 'FG';
	zoneLabel: string;
	sku: string;
	materialName: string;
	unit: string;
	lotNumber: string;
	heatCert: string;
	qty: number;
	reservedQty: number;
	capacity: number;
	minThreshold: number;
	updatedAt: string;
}

export interface AGVUnit {
	id: string;
	name: string;
	status: string;
	batteryPct: number;
	fromNode: string;
	toNode: string;
	cargoLabel: string;
	progressPct: number;
}

export interface ShipmentManifest {
	id: string;
	truckPlate: string;
	carrier: string;
	customer: string;
	orderId: string;
	lotNumber: string;
	pallets: number;
	weightKg: number;
	dock: string;
	status: string;
	dispatchedAt: string;
}

export interface MaintenanceTicket {
	id: string;
	machineId: string;
	machineName: string;
	type: 'PREVENTIVE' | 'PREDICTIVE' | 'EMERGENCY';
	priority: string;
	title: string;
	sparePart: string;
	technician: string;
	estMin: number;
	status: 'OPEN' | 'IN_PROGRESS' | 'COMPLETED';
	createdAt: string;
	completedAt?: string;
}

export interface EnergySummary {
	totalEnergyKwhShift: number;
	currentLoadKw: number;
	peakLimitKw: number;
	specificKwhPerPart: number;
	tariffUzsPerKwh: number;
	shiftEnergyCostUzs: number;
	shiftRevenueUsd: number;
	shiftMarginPct: number;
}

export interface AndonAlert {
	id: string;
	machineId: string;
	machineName: string;
	severity: 'CRITICAL' | 'WARNING' | 'INFO';
	category: string;
	message: string;
	createdAt: string;
	resolved: boolean;
	resolvedBy?: string;
}

export interface QualityCheck {
	id: string;
	timestamp: string;
	orderId: string;
	lotNumber: string;
	productName: string;
	opCode: string;
	machineId: string;
	inspector: string;
	parameter: string;
	nominalMm: number;
	toleranceMm: number;
	measuredMm: number;
	deviationMm: number;
	cpk: number;
	passed: boolean;
}

export interface ERPSyncRecord {
	id: string;
	timestamp: string;
	direction: string;
	system: string;
	docType: string;
	docNumber: string;
	summary: string;
	latencyMs: number;
	status: string;
}

export interface EventLog {
	id: number;
	timestamp: string;
	subsystem: 'APS' | 'MES' | 'WMS' | 'SCADA' | 'QMS' | 'CMMS' | 'ERP';
	severity: 'info' | 'success' | 'warning' | 'critical';
	actor: string;
	message: string;
}

export interface PlantKPIs {
	plantOee: number;
	availability: number;
	performance: number;
	quality: number;
	machinesRunning: number;
	machinesSetup: number;
	machinesFault: number;
	machinesTotal: number;
	activeOrders: number;
	completedOrders: number;
	partsProducedShift: number;
	scrapPartsShift: number;
	totalPowerKw: number;
	wmsUtilizationPct: number;
	openAndonAlerts: number;
	openCmmsTickets: number;
	onTimeDeliveryPct: number;
}

export interface EngineRuntimeStats {
	engineName: string;
	goVersion: string;
	arch: string;
	goroutines: number;
	heapAllocMb: number;
	uptimeSec: number;
	simulationTicks: number;
	activeSseClients: number;
	totalApiCalls: number;
	lastSolveTimeUs: number;
	persistedOnDisk: boolean;
}

export interface TraceNode {
	step: string;
	stage: string;
	title: string;
	timestamp: string;
	status: string;
	details: Record<string, string>;
}

export interface TraceabilityPassport {
	passportId: string;
	generatedAt: string;
	order: WorkOrder;
	product: ProductBOM;
	rawCell?: WarehouseCell;
	scheduledOps: GanttTask[];
	qualityChecks: QualityCheck[];
	shipment?: ShipmentManifest;
	chain: TraceNode[];
}

export interface PlantSnapshot {
	serverTime: string;
	kpis: PlantKPIs;
	energy: EnergySummary;
	runtime: EngineRuntimeStats;
	products: ProductBOM[];
	machines: Machine[];
	orders: WorkOrder[];
	schedule: ScheduleResult;
	warehouse: WarehouseCell[];
	agvs: AGVUnit[];
	shipments: ShipmentManifest[];
	maintenance: MaintenanceTicket[];
	andonAlerts: AndonAlert[];
	qualityChecks: QualityCheck[];
	erpSyncLog: ERPSyncRecord[];
	eventLogs: EventLog[];
}

const DEFAULT_SNAPSHOT: PlantSnapshot = {
	serverTime: '12:00:00',
	kpis: {
		plantOee: 95.4,
		availability: 97.9,
		performance: 97.8,
		quality: 99.7,
		machinesRunning: 10,
		machinesSetup: 1,
		machinesFault: 0,
		machinesTotal: 11,
		activeOrders: 6,
		completedOrders: 0,
		partsProducedShift: 2878,
		scrapPartsShift: 7,
		totalPowerKw: 266.7,
		wmsUtilizationPct: 68.4,
		openAndonAlerts: 1,
		openCmmsTickets: 2,
		onTimeDeliveryPct: 100
	},
	energy: {
		totalEnergyKwhShift: 1518.7,
		currentLoadKw: 266.7,
		peakLimitKw: 420.0,
		specificKwhPerPart: 0.53,
		tariffUzsPerKwh: 900,
		shiftEnergyCostUzs: 1366830,
		shiftRevenueUsd: 16420,
		shiftMarginPct: 42.3
	},
	runtime: {
		engineName: 'PROMSYS Enterprise Core v2.4 (Go Native)',
		goVersion: 'go1.23+',
		arch: 'linux/amd64',
		goroutines: 8,
		heapAllocMb: 2.6,
		uptimeSec: 1,
		simulationTicks: 1,
		activeSseClients: 1,
		totalApiCalls: 1,
		lastSolveTimeUs: 118,
		persistedOnDisk: true
	},
	products: [],
	machines: [],
	orders: [],
	schedule: {
		algorithm: 'PROMSYS_CP',
		lastSolvedAt: '12:00:00 UTC',
		solveTimeUs: 118,
		totalTasks: 18,
		makespanMin: 215,
		totalSetupMin: 98,
		setupSavedMin: 164,
		setupReductionPct: 62.6,
		onTimeOrdersPct: 100,
		lateOrdersCount: 0,
		avgUtilizationPct: 89.4,
		fifoMakespanMin: 312,
		fifoSetupMin: 262,
		fifoLateOrdersCount: 2,
		tasks: [],
		fifoTasks: []
	},
	warehouse: [],
	agvs: [],
	shipments: [],
	maintenance: [],
	andonAlerts: [],
	qualityChecks: [],
	erpSyncLog: [],
	eventLogs: []
};

class PlantStore {
	snapshot = $state<PlantSnapshot>(DEFAULT_SNAPSHOT);
	connected = $state(false);
	busyAction = $state<string | null>(null);
	selectedMachineId = $state<string>('CNC-01');
	passport = $state<TraceabilityPassport | null>(null);
	lastToast = $state<{ text: string; tone: 'success' | 'warning' | 'info' } | null>(null);

	private es: EventSource | null = null;
	private reconnectTimer: number | null = null;
	private toastTimer: number | null = null;
	private subscribers = 0;

	get selectedMachine(): Machine | null {
		return (
			this.snapshot.machines.find((m) => m.id === this.selectedMachineId) ??
			this.snapshot.machines[0] ??
			null
		);
	}

	connect(): () => void {
		if (!browser) return () => {};
		this.subscribers += 1;
		if (this.subscribers === 1) {
			void this.fetchInitial();
			this.openStream();
		}
		return () => {
			this.subscribers = Math.max(0, this.subscribers - 1);
			if (this.subscribers === 0) {
				this.closeStream();
			}
		};
	}

	private async fetchInitial(): Promise<void> {
		try {
			const res = await fetch('/api/v1/state');
			if (res.ok) {
				const data = (await res.json()) as PlantSnapshot;
				this.snapshot = data;
				this.connected = true;
				if (!this.passport && data.orders.length > 0) {
					void this.loadPassport(data.orders[0].id);
				}
			}
		} catch {
			// SSE reconnect handles transient failures
		}
	}

	private openStream(): void {
		if (!browser || this.es) return;
		const es = new EventSource('/api/v1/stream');
		this.es = es;

		es.addEventListener('snapshot', (ev) => {
			try {
				const parsed = JSON.parse((ev as MessageEvent).data) as PlantSnapshot;
				this.snapshot = parsed;
				this.connected = true;
			} catch {
				// ignore malformed frame
			}
		});

		es.onerror = () => {
			this.connected = false;
			this.closeStream();
			if (browser && this.subscribers > 0) {
				this.reconnectTimer = window.setTimeout(() => this.openStream(), 2000);
			}
		};
	}

	private closeStream(): void {
		if (this.reconnectTimer !== null && browser) {
			window.clearTimeout(this.reconnectTimer);
			this.reconnectTimer = null;
		}
		if (this.es) {
			this.es.close();
			this.es = null;
		}
	}

	notify(text: string, tone: 'success' | 'warning' | 'info' = 'success'): void {
		this.lastToast = { text, tone };
		if (browser) {
			if (this.toastTimer) window.clearTimeout(this.toastTimer);
			this.toastTimer = window.setTimeout(() => {
				this.lastToast = null;
			}, 4200);
		}
	}

	private async postAction<T>(
		actionKey: string,
		endpoint: string,
		body: Record<string, unknown>,
		toastMsg?: string,
		tone: 'success' | 'warning' | 'info' = 'success'
	): Promise<T | null> {
		this.busyAction = actionKey;
		try {
			const res = await fetch(endpoint, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body)
			});
			if (!res.ok) return null;
			const data = await res.json();
			if (data && data.snapshot) {
				this.snapshot = data.snapshot as PlantSnapshot;
			}
			if (toastMsg) this.notify(toastMsg, tone);
			return data as T;
		} finally {
			this.busyAction = null;
		}
	}

	async createOrder(input: {
		customer: string;
		productId: string;
		priority: string;
		qtyPlanned: number;
		dueOffsetMin: number;
	}): Promise<WorkOrder | null> {
		const res = await this.postAction<{ order: WorkOrder }>(
			'create-order',
			'/api/v1/orders',
			input,
			`Заказ принят в Go APS и сохранён на диск (${this.snapshot.schedule.solveTimeUs} мкс)`
		);
		if (res?.order) {
			void this.loadPassport(res.order.id);
			return res.order;
		}
		return null;
	}

	async createProductBom(input: {
		drawingNumber: string;
		name: string;
		materialSpec: string;
		rawMaterialSku: string;
		rawQtyPerUnit: number;
		materialCostUsd: number;
		targetPriceUsd: number;
		operations?: RoutingStep[];
	}): Promise<ProductBOM | null> {
		const res = await this.postAction<{ product: ProductBOM }>(
			'create-bom',
			'/api/v1/bom',
			input as unknown as Record<string, unknown>,
			`Утверждена новая техкарта BOM: ${input.name}`
		);
		return res?.product ?? null;
	}

	async cmmsAction(input: {
		action: 'CREATE_TICKET' | 'START_REPAIR' | 'COMPLETE_REPAIR';
		ticketId?: string;
		machineId?: string;
		type?: string;
		priority?: string;
		title?: string;
		sparePart?: string;
	}): Promise<void> {
		const msgs: Record<string, string> = {
			CREATE_TICKET: `Наряд ТОиР создан для станка ${input.machineId ?? 'CNC-03'}`,
			START_REPAIR: 'Станок переведён в окно регламентного ТО · очередь перераспределена',
			COMPLETE_REPAIR: 'Ремонт ТОиР завершён · ресурс узла восстановлен до 98.5%'
		};
		await this.postAction(
			`cmms-${input.action}`,
			'/api/v1/cmms/action',
			input as unknown as Record<string, unknown>,
			msgs[input.action],
			input.action === 'START_REPAIR' ? 'warning' : 'success'
		);
	}

	async solveSchedule(algorithm: 'PROMSYS_CP' | 'FIFO_MANUAL'): Promise<void> {
		await this.postAction(
			'solve',
			'/api/v1/aps/solve',
			{ algorithm },
			algorithm === 'PROMSYS_CP'
				? 'Go CP-Solver: расписание оптимизировано по оснастке и срокам'
				: 'Включён режим сравнения FIFO (как в ручном Excel)',
			algorithm === 'PROMSYS_CP' ? 'success' : 'info'
		);
	}

	async toggleFault(machineId: string, reason?: string): Promise<void> {
		const m = this.snapshot.machines.find((x) => x.id === machineId);
		const willFault = m?.status !== 'FAULT';
		await this.postAction(
			`fault-${machineId}`,
			'/api/v1/machines/fault',
			{ machineId, reason: reason ?? '' },
			willFault
				? `Авария ${machineId}: Go APS перебросил операции + открыл аварийный наряд ТОиР`
				: `Станок ${machineId} восстановлен и возвращён в производственный график`,
			willFault ? 'warning' : 'success'
		);
	}

	async mesAction(input: {
		machineId: string;
		action:
			| 'START_OP'
			| 'REPORT_GOOD'
			| 'REPORT_SCRAP'
			| 'REPLACE_TOOL'
			| 'RAISE_ANDON'
			| 'RESOLVE_ANDON'
			| 'SPINDLE_OVERRIDE';
		qty?: number;
		reason?: string;
		andonId?: string;
		override?: number;
	}): Promise<void> {
		const labels: Record<string, string> = {
			START_OP: `Запущена операция ЧПУ на ${input.machineId}`,
			REPORT_GOOD: `Принята годная выработка (+${input.qty ?? 10} шт) на ${input.machineId}`,
			REPORT_SCRAP: `Брак зафиксирован на ${input.machineId} · себестоимость партии пересчитана`,
			REPLACE_TOOL: `Режущая пластина заменена на ${input.machineId} (износ 2%)`,
			RAISE_ANDON: `Вызов e-Andon отправлен службе цеха (${input.machineId})`,
			RESOLVE_ANDON: 'Инцидент e-Andon закрыт мастером смены',
			SPINDLE_OVERRIDE: `Коррекция оборотов шпинделя ${input.machineId} применена`
		};
		await this.postAction(
			`mes-${input.action}`,
			'/api/v1/mes/action',
			input as unknown as Record<string, unknown>,
			labels[input.action],
			input.action === 'REPORT_SCRAP' || input.action === 'RAISE_ANDON' ? 'warning' : 'success'
		);
	}

	async wmsAction(input: {
		action: 'RECEIVE_LOT' | 'DISPATCH_AGV' | 'SHIP_TRUCK';
		cellId?: string;
		qty?: number;
		targetMachine?: string;
		customer?: string;
		truckPlate?: string;
	}): Promise<void> {
		const labels: Record<string, string> = {
			RECEIVE_LOT: `Партия сырья принята на адресное хранение (${input.cellId ?? 'RAW-A01'})`,
			DISPATCH_AGV: `Робот AGV отправлен на подачу заготовок к ${input.targetMachine ?? 'CNC-01'}`,
			SHIP_TRUCK: 'Фура опломбирована на Доке №1 · ЭДО ТТН отправлена в 1C:ERP'
		};
		await this.postAction(
			`wms-${input.action}`,
			'/api/v1/wms/action',
			input as unknown as Record<string, unknown>,
			labels[input.action]
		);
	}

	async runInspection(orderId: string, forceFail = false): Promise<void> {
		await this.postAction(
			'qms-inspect',
			'/api/v1/qms/inspect',
			{ orderId, forceFail },
			forceFail
				? `КИМ ZEISS: зафиксирован выход за допуск по заказу ${orderId}`
				: `КИМ ZEISS: 3D-замер геометрии ${orderId} в допуске (Cpk > 1.67)`,
			forceFail ? 'warning' : 'success'
		);
		void this.loadPassport(orderId);
	}

	async syncErp(): Promise<void> {
		await this.postAction(
			'erp-sync',
			'/api/v1/erp/sync',
			{},
			'Двусторонняя синхронизация с 1C:ERP УП 2.5 выполнена (расхождений 0)'
		);
	}

	async loadPassport(queryId: string): Promise<void> {
		if (!browser) return;
		try {
			const res = await fetch(`/api/v1/traceability?id=${encodeURIComponent(queryId)}`);
			if (res.ok) {
				this.passport = (await res.json()) as TraceabilityPassport;
			}
		} catch {
			// ignore
		}
	}

	async resetDemo(): Promise<void> {
		this.busyAction = 'reset';
		try {
			const res = await fetch('/api/v1/reset', { method: 'POST' });
			if (res.ok) {
				this.snapshot = (await res.json()) as PlantSnapshot;
				this.notify('Демо-завод сброшен к эталонному состоянию смены', 'info');
			}
		} finally {
			this.busyAction = null;
		}
	}
}

export const plantStore = new PlantStore();
