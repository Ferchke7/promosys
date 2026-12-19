<script lang="ts">
	interface IndustryProfile {
		id: string;
		tag: string;
		title: string;
		summary: string;
		equipment: string;
		painSolved: string[];
		kpiGain: string;
		demoHref: string;
	}

	const industries: IndustryProfile[] = [
		{
			id: 'machining',
			tag: 'МАШИНОСТРОЕНИЕ И ЧПУ',
			title: 'Механообработка, редукторы, насосы и нестандартное оборудование',
			summary:
				'Многопередельное дискретное производство с сотнями номенклатурных позиций, частыми переналадками оснастки и высокими требованиями к допускам.',
			equipment: 'Токарные и 5-осевые центры DMG MORI, MAZAK, FANUC, HAAS, универсальные станки, 3D-КИМ',
			painSolved: [
				'Автоматическая группировка партий по кулачкам/оправкам снижает потери времени на наладку до 41%',
				'Точный учёт плавок легированной стали и твёрдосплавных пластин на каждое изделие',
				'Пооперационный маршрут от заготовительной пилы до 3D-замера КИМ и сдачи на склад'
			],
			kpiGain: '+24% к пропускной способности ЧПУ-парка',
			demoHref: '/demo?tab=aps'
		},
		{
			id: 'electro',
			tag: 'ЭЛЕКТРОТЕХНИКА И ЭНЕРГЕТИКА',
			title: 'Производство ячейковых КРУ, щитового оборудования, шин и трансформаторов',
			summary:
				'Проектно-серийное производство под жёсткие сроки сдачи энергообъектов с контролем раскроя цветного металла и обязательной паспортизацией.',
			equipment: 'Оптоволоконные лазеры TRUMPF, координатно-пробивные прессы, листогибы, сварочные роботы KUKA',
			painSolved: [
				'Контроль коэффициента использования меди и алюминия + адресный учёт делового остатка в WMS',
				'Синхронизация изготовления металлокорпусов, медных шин и сборочного монтажа без ожидания комплектации',
				'Автоформирование цифрового паспорта качества и протоколов испытаний под требования электросетей'
			],
			kpiGain: '99.2% сдача заказов точно в договорной срок',
			demoHref: '/demo?tab=qms'
		},
		{
			id: 'stamping',
			tag: 'АВТОКОМПОНЕНТЫ И ШТАМПОВКА',
			title: 'Крупносерийная штамповка, литьё под давлением и комплектующие',
			summary:
				'Высокоскоростное поточное производство с жёсткими окнами отгрузки на конвейер (JIT) и критической зависимостью от ресурса штампов и пресс-форм.',
			equipment: 'Сервопрессы SCHULER, ТПА, машины литья алюминия, конвейерные линии и роботы-укладчики',
			painSolved: [
				'Поштучный счёт циклов штампа напрямую с ПЛК и автоматический вызов ТОиР на плановую шлифовку матриц',
				'Онлайн-калькуляция фактической себестоимости детали (сырьё + энергопотребление + амортизация оснастки)',
				'Управление тайм-слотами погрузки фур и отгрузка строго по FIFO со штрихкодами GS1 DataMatrix'
			],
			kpiGain: '-38% аварийных остановов прессовой оснастки',
			demoHref: '/demo?tab=cmms'
		},
		{
			id: 'assembly',
			tag: 'ПРИБОРОСТРОЕНИЕ И СБОРКА',
			title: 'Сборка промышленной электроники, инверторов, приводов и узлов учёта',
			summary:
				'Конвейерная и постовая сборка с глубокой спецификацией комплектующих (BOM), прослеживаемостью серийных номеров и 100% выходным стендовым контролем.',
			equipment: 'Сборочные посты с HMI-экранными инструкциями, динамометрический инструмент, EOL-стенды',
			painSolved: [
				'Пошаговая визуальная подсказка сборщику на экране терминала и блокировка пропуска технологической операции',
				'Полная генеалогия серийного номера: какие партии плат и корпусов вошли в каждое готовое устройство',
				'Автоматическая передача актов выпуска и списания комплектации в 1C:ERP каждую смену'
			],
			kpiGain: 'В 3 раза меньше возвратов и рекламаций',
			demoHref: '/demo?tab=mes'
		}
	];

	const archLayers = [
		{
			lvl: 'УРОВЕНЬ 0–1 // ЦЕХ И СТАНКИ',
			title: 'ЧПУ, ПЛК, роботы и ретрофит старых станков',
			proto: 'OPC-UA · FANUC FOCAS 2 · PROFINET S7 · Modbus TCP',
			detail:
				'К современным стойкам подключаемся программно по штатному Ethernet за 15 минут. На старые универсальные станки (16К20, 6Р12, прессы) ставим компактный модуль ввода-вывода с бесконтактным датчиком тока шпинделя — без вмешательства в силовую электрику и гарантию.'
		},
		{
			lvl: 'УРОВЕНЬ 2 // ШЛЮЗ PROMSYS EDGE',
			title: 'Локальный буфер и фильтрация телеметрии 1000 Гц',
			proto: 'Кольцевой диск WAL · Защита от обрывов сети',
			detail:
				'Промышленный мини-сервер в цеховом шкафу опрашивает контроллеры каждую секунду и буферизует сигналы. Даже если в цеху временно пропадёт локальная сеть, ни одна деталь и ни одна секунда простоя не потеряются.'
		},
		{
			lvl: 'УРОВЕНЬ 3 // СЕРВЕР PROMSYS GO CORE (ON-PREMISE)',
			title: 'Высокоскоростное ядро APS, MES, WMS, QMS и ТОиР',
			proto: 'Go Native Binary · Docker / Linux · 0% облаков',
			detail:
				'Разворачивается полностью на физическом или виртуальном сервере внутри вашего завода (закрытый контур / Air-Gapped). Потребляет минимум ресурсов, выдерживает сотни станков и мгновенно пересчитывает расписание.'
		},
		{
			lvl: 'УРОВЕНЬ 4 // РАБОЧИЕ МЕСТА И МОСТ 1C:ERP',
			title: 'Планшеты у станков, ТСД склада, пульт ПДО и 1C',
			proto: 'Браузер / Сенсорные панели · REST API · 1C:ERP 2.5 / SAP',
			detail:
				'Никакой установки тяжёлых программ на сотни ПК: терминалы операторов, складские сканеры, 3D-монитор главного инженера и сводка директора открываются в защищённом браузере внутренней сети и синхронизируются с 1C.'
		}
	] as const;

	let selectedIndId = $state<string>('machining');
	let selectedLayerIdx = $state<number>(0);

	const activeInd = $derived(
		industries.find((x) => x.id === selectedIndId) ?? industries[0]
	);
</script>

<!-- 1. Industry Verticals Section -->
<section id="industries" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-primary)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-8 flex flex-col justify-between gap-4 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					ОТРАСЛЕВАЯ АДАПТАЦИЯ ПЛАТФОРМЫ
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					РЕШЕНИЯ ПОД СПЕЦИФИКУ ВАШЕГО ПРОИЗВОДСТВА
				</h2>
			</div>
			<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
				Выберите профиль вашего предприятия — посмотрите, какие задачи закрывает PROMSYS на конкретном парке оборудования.
			</p>
		</div>

		<!-- Industry Selector Tabs -->
		<div class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4">
			{#each industries as ind (ind.id)}
				{@const active = selectedIndId === ind.id}
				<button
					type="button"
					onclick={() => (selectedIndId = ind.id)}
					class={`border p-4 text-left transition-all ${
						active
							? 'border-[var(--accent)] bg-[var(--bg-card)] shadow-lg'
							: 'border-[var(--border-hairline)] bg-[var(--bg-deep)] opacity-80 hover:opacity-100 hover:border-[var(--border-strong)]'
					}`}
				>
					<div class="font-mono-tech text-[10px] font-bold tracking-[0.12em] {active ? 'text-[var(--accent)]' : 'text-[var(--text-muted)]'}">
						{ind.tag}
					</div>
					<div class="mt-1.5 text-sm font-bold text-[var(--text-primary)]">{ind.title}</div>
				</button>
			{/each}
		</div>

		<!-- Active Industry Detail Card -->
		<div class="mt-4 grid grid-cols-1 gap-6 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-6 sm:p-8 lg:grid-cols-12">
			<div class="space-y-4 lg:col-span-7">
				<div class="font-mono-tech inline-block bg-[var(--accent-soft)] px-2.5 py-1 text-xs font-bold text-[var(--accent)]">
					{activeInd.tag}
				</div>
				<h3 class="font-industrial text-2xl font-bold text-[var(--text-primary)] sm:text-3xl">
					{activeInd.title}
				</h3>
				<p class="text-sm leading-relaxed text-[var(--text-secondary)] sm:text-base">
					{activeInd.summary}
				</p>

				<div class="border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-4">
					<div class="font-mono-tech text-[10px] font-bold text-[var(--text-muted)] uppercase">
						Типовой парк подключаемого оборудования:
					</div>
					<div class="mt-1 font-mono-tech text-xs font-semibold text-sky-400">
						{activeInd.equipment}
					</div>
				</div>
			</div>

			<div class="flex flex-col justify-between space-y-4 lg:col-span-5">
				<div class="space-y-2.5">
					{#each activeInd.painSolved as pt (pt)}
						<div class="flex items-start gap-3 border border-[var(--border-hairline)] bg-[var(--bg-primary)] p-3.5 text-xs leading-relaxed text-[var(--text-primary)] sm:text-sm">
							<span class="mt-1 h-2 w-2 shrink-0 bg-emerald-400"></span>
							<span>{pt}</span>
						</div>
					{/each}
				</div>

				<div class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-hairline)] pt-4">
					<div>
						<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Целевой результат</div>
						<div class="font-industrial text-lg font-extrabold text-emerald-400">{activeInd.kpiGain}</div>
					</div>
					<a
						href={activeInd.demoHref}
						class="bg-[var(--accent)] px-4 py-2.5 font-mono-tech text-xs font-bold text-white uppercase hover:brightness-110"
					>
						Открыть контур в /demo ↗
					</a>
				</div>
			</div>
		</div>
	</div>
</section>

<!-- 2. ISA-95 Hardware & Air-Gapped Connection Architecture -->
<section id="isa95" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-8 flex flex-col justify-between gap-4 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					ИНЖЕНЕРНАЯ АРХИТЕКТУРА ISA-95 · ЗАКРЫТЫЙ КОНТУР ПРЕДПРИЯТИЯ
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					КАК ПОДКЛЮЧАЮТСЯ СТАНКИ И 1C:ERP
				</h2>
			</div>
			<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
				Полная автономность от внешнего интернета: технологические карты, чертежи и коммерческая себестоимость хранятся исключительно на ваших серверах.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
			<div class="space-y-2.5 lg:col-span-6">
				{#each archLayers as layer, idx (layer.lvl)}
					{@const active = selectedLayerIdx === idx}
					<button
						type="button"
						onclick={() => (selectedLayerIdx = idx)}
						class={`flex w-full items-center justify-between border p-4 text-left transition-all ${
							active
								? 'border-[var(--accent)] bg-[var(--bg-card)]'
								: 'border-[var(--border-hairline)] bg-[var(--bg-primary)] hover:border-[var(--border-strong)]'
						}`}
					>
						<div>
							<div class="font-mono-tech text-[10px] font-bold {active ? 'text-[var(--accent)]' : 'text-[var(--text-muted)]'}">
								{layer.lvl}
							</div>
							<div class="mt-1 font-industrial text-base font-bold text-[var(--text-primary)] sm:text-lg">
								{layer.title}
							</div>
						</div>
						<span class="font-mono-tech text-lg font-bold text-[var(--accent)]">→</span>
					</button>
				{/each}
			</div>

			<div class="flex flex-col justify-between border border-[var(--border-strong)] bg-[#0b0f16] p-6 text-[#f1f5f9] sm:p-8 lg:col-span-6">
				<div>
					<div class="font-mono-tech text-xs font-bold text-[var(--accent)] uppercase">
						{archLayers[selectedLayerIdx].lvl}
					</div>
					<h3 class="font-industrial mt-2 text-2xl font-extrabold text-white uppercase">
						{archLayers[selectedLayerIdx].title}
					</h3>
					<div class="font-mono-tech mt-2 inline-block border border-sky-500/40 bg-sky-500/10 px-3 py-1 text-xs text-sky-300">
						{archLayers[selectedLayerIdx].proto}
					</div>
					<p class="mt-5 text-sm leading-relaxed text-white/80 sm:text-base">
						{archLayers[selectedLayerIdx].detail}
					</p>
				</div>

				<div class="mt-8 grid grid-cols-3 gap-2 border-t border-white/12 pt-4 font-mono-tech text-xs">
					<div>
						<div class="text-[10px] text-white/45 uppercase">Контур ИБ</div>
						<div class="mt-0.5 font-bold text-emerald-400">On-Premise / VLAN</div>
					</div>
					<div>
						<div class="text-[10px] text-white/45 uppercase">Отказоустойчивость</div>
						<div class="mt-0.5 font-bold text-white">Edge Offline Buffer</div>
					</div>
					<div>
						<div class="text-[10px] text-white/45 uppercase">Нагрузка на сервер</div>
						<div class="mt-0.5 font-bold text-sky-400">Go Native (&lt; 64 МБ)</div>
					</div>
				</div>
			</div>
		</div>
	</div>
</section>
