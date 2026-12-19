<script lang="ts">
	const stages = [
		{
			num: '01',
			tag: '1C:ERP / ОТДЕЛ ПРОДАЖ',
			title: 'Поступает заказ клиента',
			desc: 'Менеджер заводит заказ в 1C:ERP. PROMSYS автоматически забирает спецификацию изделия (BOM), чертежи, нормы времени и проверяет наличие металла на складе.',
			metric: 'Задержка обмена < 40 мс'
		},
		{
			num: '02',
			tag: 'GO APS РЕШАТЕЛЬ',
			title: 'Строится точный график станков',
			desc: 'Алгоритм раскладывает все операции по реальным станкам с учётом их текущей загрузки, смен и оснастки — склеивая однотипные детали подряд, чтобы не тратить часы на переналадку.',
			metric: 'Расчёт за ~0.12 мс'
		},
		{
			num: '03',
			tag: 'WMS СКЛАД И AGV',
			title: 'Резервируется сырьё и оснастка',
			desc: 'Система резервирует конкретную плавку металла по принципу FIFO, формирует задание кладовщику или роботу-тележке AGV и подаёт заготовки ровно к началу операции.',
			metric: '0 простоев из-за нехватки заготовок'
		},
		{
			num: '04',
			tag: 'MES ЦЕХ И ОПРОС ЧПУ',
			title: 'Станки выполняют план вживую',
			desc: 'На планшете у станка оператор видит ровно одну следующую деталь. Контроллер ЧПУ по OPC-UA сам передаёт обороты, нагрузку, вибрацию и фактический выпуск без бумажных рапортов.',
			metric: 'Прямой сигнал с ПЛК 1 Гц'
		},
		{
			num: '05',
			tag: 'ОТК, ПАСПОРТ И ТТН',
			title: 'Контроль качества и отгрузка в срок',
			desc: 'Каждая партия получает цифровой паспорт (от сертификата плавки до замера 3D-КИМ), упаковывается по DataMatrix на адресном складе и уезжает клиенту с электронной ТТН в 1C.',
			metric: '100% прослеживаемость партий'
		}
	] as const;

	const comparisons = [
		{
			problem: 'План цеха ведут в Excel: при поломке одного станка график рушится, а пересчёт занимает полдня',
			solution: 'Go-решатель APS автоматически перекидывает операции на исправные станки за доли секунды без срыва даты отгрузки'
		},
		{
			problem: 'Реальные причины простоев неизвестны — в бумажных сменных рапортах пишут «всё работало» постфактум',
			solution: 'Прямое чтение сигналов со стоек ЧПУ и токовых датчиков фиксирует каждый микроостанов и износ инструмента в реальном времени'
		},
		{
			problem: 'Станки стоят в ожидании заготовок, режущих пластин или крана, хотя металл числится на складе',
			solution: 'Адресный WMS заранее комплектует тару и инструмент под конкретную операцию в графике APS'
		},
		{
			problem: 'При рекламации невозможно быстро понять, из какой партии металла и на каком режиме сделана деталь',
			solution: 'Цифровой паспорт за 2 секунды показывает сертификат плавки, станок, оператора, режимы резания и протокол ОТК'
		}
	] as const;
</script>

<section id="flow" class="relative border-b border-[var(--border-hairline)] bg-[var(--bg-deep)] py-16 lg:py-24">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="mb-10 flex flex-col justify-between gap-4 border-b border-[var(--border-hairline)] pb-7 lg:flex-row lg:items-end">
			<div>
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					КАК УСТРОЕНА ПЛАТФОРМА · ПОНЯТНАЯ СХЕМА БЕЗ «ВОДЫ»
				</div>
				<h2 class="font-industrial mt-2 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					ОТ ЗАКАЗА В 1C ДО ОТГРУЗКИ ФУРЫ
				</h2>
			</div>
			<p class="max-w-xl text-sm leading-relaxed text-[var(--text-secondary)]">
				PROMSYS закрывает разрыв между бухгалтерской учётной системой (1C/SAP) и реальными станками в цеху — связывая планирование, склад, оборудование и контроль качества в единый замкнутый цикл.
			</p>
		</div>

		<!-- 5-Step End-to-End Industrial Loop -->
		<div class="grid grid-cols-1 gap-3 md:grid-cols-3 lg:grid-cols-5">
			{#each stages as st (st.num)}
				<div class="relative flex flex-col justify-between border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5 transition-colors hover:border-[var(--border-strong)]">
					<div>
						<div class="flex items-center justify-between font-mono-tech text-xs">
							<span class="bg-[var(--accent)] px-2 py-0.5 font-bold text-white">ШАГ {st.num}</span>
							<span class="text-[10px] text-[var(--text-muted)]">{st.tag}</span>
						</div>
						<h3 class="font-industrial mt-4 text-lg font-bold text-[var(--text-primary)] uppercase">
							{st.title}
						</h3>
						<p class="mt-2.5 text-xs leading-relaxed text-[var(--text-secondary)] sm:text-sm">
							{st.desc}
						</p>
					</div>

					<div class="mt-5 border-t border-[var(--border-hairline)] pt-3 font-mono-tech text-[11px] font-semibold text-emerald-400">
						✓ {st.metric}
					</div>
				</div>
			{/each}
		</div>

		<!-- Crystal-Clear Before vs After Comparison Matrix -->
		<div class="mt-10 border border-[var(--border-hairline)] bg-[var(--bg-card)]">
			<div class="grid grid-cols-1 border-b border-[var(--border-hairline)] font-mono-tech text-xs font-bold uppercase md:grid-cols-2">
				<div class="border-b border-[var(--border-hairline)] bg-red-500/8 px-6 py-3.5 text-red-400 md:border-r md:border-b-0">
					✕ Как обычно происходит без MES / APS (ручной режим)
				</div>
				<div class="bg-emerald-500/8 px-6 py-3.5 text-emerald-400">
					✓ Как работает производство на платформе PROMSYS
				</div>
			</div>

			<div class="divide-y divide-[var(--border-hairline)]">
				{#each comparisons as row (row.problem)}
					<div class="grid grid-cols-1 md:grid-cols-2">
						<div class="border-b border-[var(--border-hairline)] px-6 py-4 text-sm text-[var(--text-secondary)] md:border-r md:border-b-0">
							{row.problem}
						</div>
						<div class="px-6 py-4 text-sm font-medium text-[var(--text-primary)]">
							{row.solution}
						</div>
					</div>
				{/each}
			</div>
		</div>
	</div>
</section>
