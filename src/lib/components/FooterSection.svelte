<script lang="ts">
	import { systemState } from '#lib/stores/system.svelte.ts';
</script>

<footer id="footer" class="relative border-t border-[var(--border-hairline)] bg-[var(--bg-primary)] pt-16 pb-12">
	<div class="mx-auto max-w-[1680px] px-4 lg:px-8">
		<div class="grid grid-cols-1 gap-10 border-b border-[var(--border-hairline)] pb-12 lg:grid-cols-12">
			<div class="lg:col-span-7">
				<div class="font-mono-tech text-xs font-bold tracking-[0.14em] text-[var(--accent)] uppercase">
					PROMSYS INDUSTRIAL PLATFORM · MES, APS, WMS &amp; SCADA
				</div>
				<h2 class="font-industrial mt-3 text-3xl font-extrabold tracking-tight text-[var(--text-primary)] uppercase sm:text-5xl">
					ГОТОВЫ ПОКАЗАТЬ РАСЧЁТ НА ДАННЫХ ВАШЕГО ЦЕХА
				</h2>
				<p class="mt-4 max-w-xl text-sm leading-relaxed text-[var(--text-secondary)] sm:text-base">
					Проведём техническую демонстрацию с главным инженером и начальником производства, разберём текущие узкие места и подготовим архитектуру пилотного внедрения.
				</p>

				<div class="mt-7 flex flex-wrap gap-3">
					<button
						type="button"
						onclick={() => systemState.openDispatchModal()}
						class="font-mono-tech bg-[var(--accent)] px-6 py-3.5 text-xs font-bold tracking-[0.06em] text-white uppercase hover:brightness-110"
					>
						Оставить заявку на аудит цеха ↗
					</button>
					<a
						href="/demo"
						class="font-mono-tech border border-[var(--border-strong)] bg-[var(--bg-card)] px-6 py-3.5 text-xs font-bold tracking-[0.06em] text-[var(--text-primary)] uppercase hover:border-[var(--accent)]"
					>
						Открыть полноэкранное демо (/demo)
					</a>
				</div>
			</div>

			<!-- Direct Tashkent Engineering Contacts -->
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:col-span-5">
				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
					<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Телефон инженерного отдела</div>
					<a
						href="tel:+998771176696"
						class="font-mono-tech mt-2 block text-base font-bold text-[var(--text-primary)] hover:text-[var(--accent)]"
					>
						+998 (77) 117-66-96
					</a>
					<div class="mt-1 text-xs text-[var(--text-secondary)]">Прямая связь · Пн–Сб</div>
				</div>

				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
					<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Telegram инженеров внедрения</div>
					<a
						href="https://t.me/promsys_uz"
						target="_blank"
						rel="noreferrer"
						class="font-mono-tech mt-2 block text-base font-bold text-[var(--accent)] hover:underline"
					>
						@promsys_uz ↗
					</a>
					<div class="mt-1 text-xs text-[var(--text-secondary)]">Быстрый ответ в мессенджере</div>
				</div>

				<div class="border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5 sm:col-span-2">
					<div class="font-mono-tech text-[10px] text-[var(--text-muted)] uppercase">Электронная почта и локация</div>
					<div class="mt-2 flex flex-wrap items-center justify-between gap-2">
						<a
							href="mailto:ferchke@yandex.ru"
							class="font-mono-tech text-sm font-bold text-[var(--text-primary)] hover:text-[var(--accent)]"
						>
							ferchke@yandex.ru
						</a>
						<span class="font-mono-tech text-xs text-[var(--text-secondary)]">
							Республика Узбекистан, г. Ташкент
						</span>
					</div>
				</div>
			</div>
		</div>

		<div class="mt-8 flex flex-wrap items-center justify-between gap-4 font-mono-tech text-xs text-[var(--text-muted)]">
			<div>© 2026 PROMSYS // Промышленная система MES, APS, WMS и SCADA на базе ядра Go</div>
			<div class="flex items-center gap-5">
				<a href="/#flow" class="hover:text-[var(--text-primary)]">Схема работы</a>
				<a href="/#digital-twin" class="hover:text-[var(--text-primary)]">3D-Цех</a>
				<a href="/#demo" class="hover:text-[var(--text-primary)]">Рабочее демо</a>
				<a href="/demo" class="text-[var(--accent)] font-bold hover:underline">Пульт /demo ↗</a>
			</div>
		</div>
	</div>
</footer>
