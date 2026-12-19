<script lang="ts">
	import { page } from '$app/state';
	import { systemState } from '#lib/stores/system.svelte.ts';
	import { plantStore } from '#lib/stores/plant.svelte.ts';

	let mobileMenuOpen = $state(false);
	let driversOpen = $state(false);

	const isDemoPage = $derived(page.url.pathname.startsWith('/demo'));

	const navItems = [
		{ label: 'Схема работы', href: '/#flow' },
		{ label: '3D-Цех', href: '/#digital-twin' },
		{ label: 'Рабочее демо', href: '/#demo' },
		{ label: 'Отрасли', href: '/#industries' },
		{ label: 'Подключение ПЛК', href: '/#isa95' },
		{ label: 'Окупаемость ROI', href: '/#roi' }
	] as const;

	const driverCatalog = [
		{ name: 'SIEMENS SINUMERIK 840D / ONE', proto: 'OPC-UA Binary / S7', badge: 'ЧПУ 5-Axis' },
		{ name: 'FANUC SERIES 0i / 31i', proto: 'FOCAS 2 Ethernet', badge: 'Токарно-фрезерные' },
		{ name: 'KUKA KR C4 / KR C5', proto: 'PROFINET / OPC-UA', badge: 'Роботы сварки' },
		{ name: 'BECKHOFF / SCHULER / TRUMPF', proto: 'EtherCAT / ADS / MTConnect', badge: 'Прессы и лазеры' },
		{ name: 'УНИВЕРСАЛЬНЫЕ СТАНКИ БЕЗ ЧПУ', proto: 'Modbus TCP + токовые датчики', badge: 'Ретрофит за 1 день' },
		{ name: '1C:ERP УП 2.5 / КА2 / SAP', proto: 'REST API / Webhooks / Kafka', badge: 'Двусторонний обмен' }
	] as const;
</script>

<header
	class="fixed inset-x-0 top-0 z-50 border-b border-[var(--border-hairline)] bg-[var(--bg-primary)]/95 backdrop-blur-md"
>
	<div class="pointer-events-none absolute inset-x-0 bottom-0 h-[2px]">
		<div
			class="h-full origin-left bg-[var(--accent)] transition-transform duration-75"
			style="transform: scaleX({systemState.scrollProgress});"
		></div>
	</div>

	<div class="mx-auto flex h-14 max-w-[1680px] items-center justify-between px-4 lg:px-8">
		<!-- Brand + Main Navigation -->
		<div class="flex items-center gap-6 lg:gap-8">
			<a href="/" class="flex items-center gap-2.5">
				<span class="flex h-7 w-7 items-center justify-center bg-[var(--accent)] font-industrial text-sm font-extrabold text-white">
					P
				</span>
				<div class="leading-none">
					<span class="font-industrial text-lg font-extrabold tracking-tight text-[var(--text-primary)] uppercase">
						PROMSYS
					</span>
					<span class="font-mono-tech ml-1.5 hidden text-[10px] font-semibold text-[var(--text-muted)] sm:inline">
						MES · APS · WMS
					</span>
				</div>
			</a>

			{#if isDemoPage}
				<div class="flex items-center gap-3">
					<a
						href="/"
						class="font-mono-tech border border-[var(--border-hairline)] px-3 py-1 text-xs text-[var(--text-secondary)] hover:border-[var(--accent)] hover:text-[var(--text-primary)]"
					>
						← На главную страницу
					</a>
					<span class="font-mono-tech hidden text-xs font-bold text-emerald-400 md:inline">
						● ПОЛНОЭКРАННЫЙ ПУЛЬТ ДИСПЕТЧЕРА PROMSYS OS (GO CORE)
					</span>
				</div>
			{:else}
				<nav aria-label="Основная навигация" class="hidden items-center gap-5 xl:flex">
					{#each navItems as item (item.href)}
						<a
							href={item.href}
							class="font-mono-tech text-xs font-medium text-[var(--text-secondary)] transition-colors hover:text-[var(--text-primary)]"
						>
							{item.label}
						</a>
					{/each}
					<button
						type="button"
						onclick={() => (driversOpen = !driversOpen)}
						class="font-mono-tech flex items-center gap-1 text-xs font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
					>
						<span>Оборудование</span>
						<span class="text-[var(--accent)] font-bold">{driversOpen ? '×' : '+'}</span>
					</button>
				</nav>
			{/if}
		</div>

		<!-- Live Go Status + Contacts + Actions -->
		<div class="flex items-center gap-2.5 sm:gap-3.5">
			<div class="font-mono-tech hidden items-center gap-2 border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-[11px] font-semibold text-emerald-400 md:flex">
				<span class="h-1.5 w-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
				<span>OEE {plantStore.snapshot.kpis.plantOee}%</span>
			</div>

			<a
				href="tel:+998771176696"
				class="font-mono-tech hidden text-xs font-semibold text-[var(--text-secondary)] hover:text-[var(--text-primary)] 2xl:inline"
			>
				+998 (77) 117-66-96
			</a>

			{#if !isDemoPage}
				<a
					href="/demo"
					class="font-mono-tech hidden items-center gap-1.5 border border-[var(--accent)] bg-[var(--accent)]/12 px-3 py-1.5 text-xs font-bold text-[var(--accent)] uppercase transition-colors hover:bg-[var(--accent)] hover:text-white sm:inline-flex"
				>
					<span>Пульт Демо</span>
					<span>↗</span>
				</a>
			{/if}

			<button
				type="button"
				onclick={() => systemState.toggleTheme()}
				aria-label="Переключить тему оформления"
				class="font-mono-tech border border-[var(--border-hairline)] px-2.5 py-1.5 text-[10px] font-semibold text-[var(--text-secondary)] uppercase hover:border-[var(--border-strong)] hover:text-[var(--text-primary)]"
			>
				{systemState.theme === 'dark' ? 'Светлая' : 'Тёмная'}
			</button>

			<button
				type="button"
				onclick={() => systemState.openDispatchModal()}
				class="font-mono-tech bg-[var(--bg-inverted)] px-3.5 py-1.5 text-xs font-bold text-[var(--text-inverted)] uppercase transition-colors hover:bg-[var(--accent)] hover:text-white"
			>
				Пилот на заводе
			</button>

			{#if !isDemoPage}
				<button
					type="button"
					onclick={() => (mobileMenuOpen = !mobileMenuOpen)}
					aria-label="Меню"
					class="border border-[var(--border-hairline)] px-2.5 py-1.5 font-mono-tech text-xs xl:hidden"
				>
					{mobileMenuOpen ? '×' : '☰'}
				</button>
			{/if}
		</div>
	</div>

	<!-- Supported CNC / PLC / ERP Matrix Dropdown -->
	{#if driversOpen && !isDemoPage}
		<div class="border-t border-[var(--border-hairline)] bg-[var(--bg-deep)] px-4 py-5 lg:px-8">
			<div class="mx-auto max-w-[1680px]">
				<div class="mb-3 flex items-center justify-between font-mono-tech text-xs">
					<span class="font-bold text-[var(--accent)] uppercase">
						Подключаемые контроллеры ЧПУ, ПЛК и учётные системы из коробки
					</span>
					<button type="button" onclick={() => (driversOpen = false)} class="text-[var(--text-muted)] hover:text-[var(--text-primary)]">
						[ Закрыть × ]
					</button>
				</div>
				<div class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
					{#each driverCatalog as drv (drv.name)}
						<div class="flex items-center justify-between border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
							<div>
								<div class="font-industrial text-sm font-bold text-[var(--text-primary)]">{drv.name}</div>
								<div class="font-mono-tech mt-0.5 text-[11px] text-[var(--text-muted)]">{drv.proto}</div>
							</div>
							<span class="font-mono-tech border border-[var(--border-hairline)] px-2 py-0.5 text-[10px] font-semibold text-[var(--accent)]">
								{drv.badge}
							</span>
						</div>
					{/each}
				</div>
			</div>
		</div>
	{/if}

	<!-- Mobile Navigation Drawer -->
	{#if mobileMenuOpen && !isDemoPage}
		<div class="border-t border-[var(--border-hairline)] bg-[var(--bg-deep)] px-4 py-4 xl:hidden">
			<div class="flex flex-col gap-2 font-mono-tech text-xs">
				{#each navItems as item (item.href)}
					<a
						href={item.href}
						onclick={() => (mobileMenuOpen = false)}
						class="border-b border-[var(--border-hairline)] py-2 text-[var(--text-primary)]"
					>
						{item.label}
					</a>
				{/each}
				<a
					href="/demo"
					onclick={() => (mobileMenuOpen = false)}
					class="mt-1 bg-[var(--accent)] py-2.5 text-center font-bold text-white uppercase"
				>
					Открыть полноэкранное демо (/demo) ↗
				</a>
			</div>
		</div>
	{/if}
</header>
