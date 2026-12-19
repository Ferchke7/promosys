<script lang="ts">
	import ModuleSchematicPreview from './ModuleSchematicPreview.svelte';
	import type { ModulePreviewType } from '#lib/data/platformData.ts';

	interface EnterpriseModule {
		num: string;
		code: string;
		color: string;
		title: string;
		subtitle: string;
		metric: string;
		metricLabel: string;
		previewType: ModulePreviewType;
		bullets: string[];
		protocols: string[];
	}

	const modules: EnterpriseModule[] = [
		{
			num: '01',
			code: 'APS',
			color: '#FF3B00',
			title: 'APS — Конечное пооперационное планирование',
			subtitle: 'Математический решатель расписания на Go с учётом оснастки и смен',
			metric: '< 1 мс',
			metricLabel: 'ПЕРЕСЧЁТ СЕТКИ',
			previewType: 'aps-gantt',
			bullets: [
				'Автоматически группирует партии по семействам наладки — сокращает простои переналадки до 41%',
				'Мгновенно перестраивает план цеха при поломке станка или появлении срочного VIP-заказа',
				'Показывает реальную дату готовности заказа ещё на этапе согласования договора с клиентом'
			],
			protocols: ['Go CP-Solver', 'Матрица наладок', 'Конечные мощности', 'Диаграмма Ганта']
		},
		{
			num: '02',
			code: 'MES',
			color: '#38BDF8',
			title: 'MES — Цеховая диспетчеризация и терминалы ЧПУ',
			subtitle: 'Безбумажная выдача сменных заданий, контроль операций и вызов служб e-Andon',
			metric: '100%',
			metricLabel: 'ПРОЗРАЧНОСТЬ СМЕНЫ',
			previewType: 'mes-shopfloor',
			bullets: [
				'Удобный промышленный интерфейс для работы в перчатках: пуск операции, сдача годных, фиксация брака',
				'Мгновенное оповещение наладчика, механика или мастера ОТК при остановке поста (e-Andon)',
				'Честный пооперационный учёт выработки каждого станка и оператора без бумажных сводок'
			],
			protocols: ['Цеховой HMI', 'e-Andon', 'Штрихкод / RFID', 'Контроль норм']
		},
		{
			num: '03',
			code: 'SCADA / IIoT',
			color: '#10B981',
			title: 'SCADA & IIoT — Прямая телеметрия оборудования',
			subtitle: 'Сбор сигналов напрямую с контроллеров ЧПУ, роботов, прессов и универсальных станков',
			metric: '0.00%',
			metricLabel: 'ПОТЕРЬ ДАННЫХ',
			previewType: 'iiot-telemetry',
			bullets: [
				'Прямой опрос Siemens Sinumerik, FANUC FOCAS, Heidenhain, KUKA, Beckhoff и Modbus-модулей',
				'Контроль реальной нагрузки шпинделя, тока привода, температуры и вибрации по стандарту ISO 10816',
				'Ретрофит старых универсальных станков без ЧПУ через промышленные датчики тока за 1 рабочий день'
			],
			protocols: ['OPC-UA Binary', 'FANUC FOCAS 2', 'PROFINET S7', 'Modbus TCP']
		},
		{
			num: '04',
			code: 'WMS + QMS',
			color: '#F59E0B',
			title: 'WMS & QMS — Адресный склад, AGV и Цифровой паспорт',
			subtitle: 'Ячеистое хранение металла и готовой продукции, управление погрузчиками и генеалогия партий',
			metric: 'FIFO / 1C',
			metricLabel: 'СКВОЗНОЙ КОНТУР',
			previewType: 'bom-twin',
			bullets: [
				'Адресный учёт остатков в разрезе плавок и сертификатов, автоматическая комплектация под план APS',
				'Встроенный журнал инструментального контроля ОТК / 3D-КИМ с блокировкой отгрузки несоответствующей партии',
				'Двусторонняя синхронизация заказов, актов выпуска и электронных ТТН с 1C:ERP УП 2.5 и SAP'
			],
			protocols: ['DataMatrix / GS1', 'Адресные ячейки', 'Цифровой паспорт', 'Мост 1C:ERP']
		}
	];

	let openNum = $state<string>('01');
</script>

<section id="modules" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-10 flex flex-col justify-between gap-4 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					АРХИТЕКТУРА ПРОМЫШЛЕННОЙ ПЛАТФОРМЫ
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					МОДУЛИ ЕДИНОЙ СИСТЕМЫ PROMSYS
				</h2>
			</div>
			<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
				Можно внедрять поэтапно — начать с мониторинга станков ЧПУ и сменных заданий MES, а затем подключить автоматический планировщик APS и адресный склад WMS.
			</p>
		</div>

		<div class="divide-y divide-[var(--border-hairline)] border border-[var(--border-hairline)] bg-[var(--bg-card)]">
			{#each modules as mod (mod.num)}
				{@const expanded = openNum === mod.num}
				<div>
					<button
						type="button"
						onclick={() => (openNum = expanded ? '' : mod.num)}
						aria-expanded={expanded}
						class="grid w-full grid-cols-12 items-center gap-4 px-5 py-5 text-left transition-colors hover:bg-[var(--bg-elevated)] sm:px-7"
					>
						<div class="col-span-12 flex items-center gap-3 md:col-span-8">
							<span
								class="font-mono-tech px-2.5 py-1 text-xs font-bold text-black"
								style="background-color: {mod.color};"
							>
								{mod.code}
							</span>
							<div>
								<h3 class="font-industrial text-lg font-bold text-[var(--text-primary)] sm:text-2xl">
									{mod.title}
								</h3>
								<p class="mt-0.5 text-xs text-[var(--text-secondary)] sm:text-sm">{mod.subtitle}</p>
							</div>
						</div>

						<div class="col-span-12 flex items-center justify-between gap-4 md:col-span-4 md:justify-end">
							<div class="text-left md:text-right">
								<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">{mod.metricLabel}</div>
								<div class="font-industrial text-xl font-extrabold" style="color: {mod.color};">{mod.metric}</div>
							</div>
							<span class="flex h-8 w-8 items-center justify-center border border-[var(--border-strong)] font-mono-tech text-sm font-bold">
								{expanded ? '−' : '+'}
							</span>
						</div>
					</button>

					{#if expanded}
						<div class="grid grid-cols-1 gap-6 border-t border-[var(--border-hairline)] bg-[var(--bg-deep)] p-5 sm:p-7 lg:grid-cols-12">
							<div class="space-y-4 lg:col-span-7">
								<div class="space-y-2.5">
									{#each mod.bullets as b (b)}
										<div class="flex items-start gap-3 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5 text-sm text-[var(--text-primary)]">
											<span class="mt-1.5 h-2 w-2 shrink-0" style="background-color: {mod.color};"></span>
											<span>{b}</span>
										</div>
									{/each}
								</div>

								<div class="flex flex-wrap items-center justify-between gap-3 pt-2">
									<div class="flex flex-wrap gap-1.5">
										{#each mod.protocols as proto (proto)}
											<span class="font-mono-tech border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2.5 py-1 text-[11px] text-[var(--text-secondary)]">
												{proto}
											</span>
										{/each}
									</div>

									<a
										href="#demo"
										class="font-mono-tech inline-flex items-center gap-1.5 border border-[var(--accent)] bg-[var(--accent)]/15 px-3.5 py-2 text-xs font-bold text-[var(--accent)] uppercase hover:bg-[var(--accent)] hover:text-white"
									>
										<span>Проверить модуль в живом демо ↑</span>
									</a>
								</div>
							</div>

							<div class="lg:col-span-5">
								<div class="border" style="border-color: {mod.color};">
									<ModuleSchematicPreview type={mod.previewType} accentColor={mod.color} />
								</div>
							</div>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
</section>
