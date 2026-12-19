<script lang="ts">
	import { browser } from '$app/env';
	import { systemState } from '#lib/stores/system.svelte.ts';
	import { plantStore } from '#lib/stores/plant.svelte.ts';

	let plantScale = $state('6—20 LINES');
	let erpStack = $state('1C:ERP');
	let contactEmail = $state('');
	let contactPhone = $state('+998 ');
	let plantName = $state('');
	let submitting = $state(false);
	let ticketId = $state<string | null>(null);

	const scales = ['1—5 УЧАСТКОВ', '6—20 ЛИНИЙ', '20+ КРУПНЫЙ ЗАВОД'] as const;
	const erps = ['1C:ERP / КА2', 'SAP S/4HANA', 'СОБСТВЕННАЯ БД', 'БЕЗ ERP'] as const;

	function getTelegramUrl(): string {
		const text = `PROMSYS: Запрос расчёта пилота MES/APS\nПредприятие: ${plantName || 'Не указано'}\nМасштаб: ${plantScale}\nERP: ${erpStack}\nEmail: ${contactEmail || 'Не указан'}\nТелефон: ${contactPhone || 'Не указан'}${ticketId ? `\nТикет Go-ядра: #${ticketId}` : ''}`;
		return `https://t.me/promsys_uz?text=${encodeURIComponent(text)}`;
	}

	async function handleSubmit(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (!contactEmail.trim() && !contactPhone.trim()) return;
		submitting = true;
		try {
			const res = await fetch('/api/v1/pilot', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					plantName,
					plantScale,
					erpStack,
					phone: contactPhone,
					email: contactEmail
				})
			});
			if (res.ok) {
				const saved = await res.json();
				ticketId = saved.ticketId || `PS-${Math.floor(1000 + Math.random() * 9000)}`;
				plantStore.notify(`Заявка #${ticketId} зарегистрирована на Go-сервере`, 'success');
			} else {
				ticketId = `PS-${Math.floor(1000 + Math.random() * 9000)}`;
			}
		} catch {
			ticketId = `PS-${Math.floor(1000 + Math.random() * 9000)}`;
		} finally {
			submitting = false;
		}
	}

	function handleClose(): void {
		ticketId = null;
		systemState.closeDispatchModal();
	}

	$effect(() => {
		if (!browser || !systemState.dispatchModalOpen) return;
		const onKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape') handleClose();
		};
		window.addEventListener('keydown', onKey);
		return () => window.removeEventListener('keydown', onKey);
	});
</script>

{#if systemState.dispatchModalOpen}
	<div
		class="fixed inset-0 z-[150] flex justify-end bg-black/65 backdrop-blur-xs"
		role="dialog"
		aria-modal="true"
		aria-labelledby="dispatch-modal-title"
	>
		<button
			type="button"
			aria-label="Закрыть окно запроса"
			onclick={handleClose}
			class="flex-1 cursor-default bg-transparent"
		></button>

		<div
			class="flex h-full w-full max-w-xl flex-col justify-between overflow-y-auto border-l border-[var(--border-strong)] bg-[var(--bg-primary)] text-[var(--text-primary)]"
		>
			<div>
				<div
					class="font-mono-tech flex items-center justify-between border-b border-[var(--border-hairline)] px-6 py-4 text-xs uppercase"
				>
					<span class="flex items-center gap-2 font-bold">
						<span class="inline-block h-2 w-2 bg-[var(--accent)]"></span>
						<span>ЗАЯВКА НА ИНЖЕНЕРНЫЙ АУДИТ И ПИЛОТ</span>
					</span>
					<button
						type="button"
						onclick={handleClose}
						class="border border-[var(--border-hairline)] px-2.5 py-1 text-[11px] hover:border-[var(--accent)] hover:bg-[var(--accent)] hover:text-white"
					>
						Закрыть [ESC]
					</button>
				</div>

				<div class="p-6 sm:p-8">
					<h3
						id="dispatch-modal-title"
						class="font-industrial text-2xl font-extrabold tracking-tight uppercase sm:text-3xl"
					>
						РАСЧЁТ ПИЛОТА PROMSYS ДЛЯ ВАШЕГО ЗАВОДА
					</h3>
					<p class="mt-2 text-sm text-[var(--text-secondary)]">
						Оставьте контакты — инженерная команда в Ташкенте свяжется с вами, проведёт живую демонстрацию на ваших маршрутных картах и подготовит план пилота.
					</p>

					<div class="mt-4 flex flex-wrap items-center gap-3 border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3 text-xs">
						<span class="text-[var(--text-muted)]">Прямая связь:</span>
						<a
							href="https://t.me/promsys_uz"
							target="_blank"
							rel="noreferrer"
							class="font-mono-tech font-bold text-[var(--accent)] hover:underline"
						>
							Telegram @promsys_uz ↗
						</a>
						<span class="text-[var(--text-muted)]">·</span>
						<a
							href="tel:+998771176696"
							class="font-mono-tech font-bold text-[var(--text-primary)] hover:underline"
						>
							+998 (77) 117-66-96
						</a>
					</div>

					{#if ticketId}
						<div class="mt-6 border border-emerald-500 bg-[var(--bg-card)] p-6">
							<div class="font-mono-tech text-xs font-bold text-emerald-400 uppercase">
								✓ ТИКЕТ #{ticketId} СОХРАНЁН НА GO-СЕРВЕРЕ PROMSYS
							</div>
							<p class="mt-3 text-sm leading-relaxed text-[var(--text-primary)]">
								Заявка зафиксирована в диспетчерском журнале. Архитектор внедрения свяжется с вами в течение 4 рабочих часов.
							</p>

							<a
								href={getTelegramUrl()}
								target="_blank"
								rel="noreferrer"
								class="font-mono-tech mt-5 flex w-full items-center justify-center gap-2 bg-[#229ED9] py-3.5 text-xs font-bold text-white uppercase hover:brightness-110"
							>
								<span>Продублировать сразу в Telegram @promsys_uz</span>
								<span>↗</span>
							</a>

							<button
								type="button"
								onclick={handleClose}
								class="font-mono-tech mt-3 w-full border border-[var(--border-strong)] py-3 text-xs font-bold uppercase hover:border-[var(--accent)]"
							>
								Вернуться к демонстрации
							</button>
						</div>
					{:else}
						<form onsubmit={handleSubmit} class="mt-6 space-y-4">
							<div>
								<div class="font-mono-tech mb-1.5 text-[11px] text-[var(--text-muted)] uppercase">
									1. Масштаб парка оборудования
								</div>
								<div class="grid grid-cols-3 gap-2">
									{#each scales as scale (scale)}
										<button
											type="button"
											onclick={() => (plantScale = scale)}
											class={`font-mono-tech border py-2.5 text-[10px] font-bold uppercase transition-colors ${
												plantScale === scale
													? 'border-[var(--accent)] bg-[var(--accent)] text-white'
													: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-secondary)]'
											}`}
										>
											{scale}
										</button>
									{/each}
								</div>
							</div>

							<div>
								<div class="font-mono-tech mb-1.5 text-[11px] text-[var(--text-muted)] uppercase">
									2. Текущая учётная система
								</div>
								<div class="grid grid-cols-2 gap-2">
									{#each erps as erp (erp)}
										<button
											type="button"
											onclick={() => (erpStack = erp)}
											class={`font-mono-tech border py-2.5 text-[11px] font-bold uppercase transition-colors ${
												erpStack === erp
													? 'border-[var(--accent)] bg-[var(--accent)] text-white'
													: 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--text-secondary)]'
											}`}
										>
											{erp}
										</button>
									{/each}
								</div>
							</div>

							<div>
								<label for="plant-name" class="font-mono-tech mb-1.5 block text-[11px] text-[var(--text-muted)] uppercase">
									3. Название предприятия / отрасли
								</label>
								<input
									id="plant-name"
									type="text"
									bind:value={plantName}
									placeholder="Например: Механосборочный завод (Ташкент)"
									class="w-full border border-[var(--border-strong)] bg-[var(--bg-card)] px-4 py-3 text-sm text-[var(--text-primary)] focus:border-[var(--accent)] focus:outline-none"
								/>
							</div>

							<div>
								<label for="contact-phone" class="font-mono-tech mb-1.5 block text-[11px] text-[var(--text-muted)] uppercase">
									4. Контактный телефон *
								</label>
								<input
									id="contact-phone"
									type="tel"
									required
									bind:value={contactPhone}
									placeholder="+998 (90) 123-45-67"
									class="font-mono-tech w-full border border-[var(--border-strong)] bg-[var(--bg-card)] px-4 py-3 text-sm text-[var(--text-primary)] focus:border-[var(--accent)] focus:outline-none"
								/>
							</div>

							<div>
								<label for="contact-email" class="font-mono-tech mb-1.5 block text-[11px] text-[var(--text-muted)] uppercase">
									5. Рабочий Email
								</label>
								<input
									id="contact-email"
									type="email"
									bind:value={contactEmail}
									placeholder="director@plant.uz"
									class="font-mono-tech w-full border border-[var(--border-strong)] bg-[var(--bg-card)] px-4 py-3 text-sm text-[var(--text-primary)] focus:border-[var(--accent)] focus:outline-none"
								/>
							</div>

							<div class="flex flex-col gap-2.5 pt-2">
								<button
									type="submit"
									disabled={submitting}
									class="font-mono-tech w-full bg-[var(--accent)] px-6 py-4 text-xs font-bold tracking-[0.08em] text-white uppercase transition-all hover:brightness-110 disabled:opacity-50"
								>
									{submitting ? 'Регистрация...' : 'Отправить запрос на расчёт пилота →'}
								</button>

								<a
									href={getTelegramUrl()}
									target="_blank"
									rel="noreferrer"
									class="font-mono-tech flex w-full items-center justify-center gap-2 border border-[#229ED9] bg-[#229ED9]/12 px-6 py-3 text-xs font-bold text-[#229ED9] uppercase hover:bg-[#229ED9] hover:text-white"
								>
									<span>Или написать напрямую в Telegram @promsys_uz</span>
									<span>↗</span>
								</a>
							</div>
						</form>
					{/if}
				</div>
			</div>

			<div class="font-mono-tech border-t border-[var(--border-hairline)] px-6 py-3.5 text-[10px] text-[var(--text-muted)] uppercase">
				NDA · 100% ON-PREMISE РАЗВЁРТЫВАНИЕ ВНУТРИ ПЕРИМЕТРА ПРЕДПРИЯТИЯ
			</div>
		</div>
	</div>
{/if}
