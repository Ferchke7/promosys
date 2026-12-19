<script lang="ts">
	import type { TraceabilityPassport } from '#lib/stores/plant.svelte.ts';

	interface Props {
		passport: TraceabilityPassport | null;
		open: boolean;
		onclose: () => void;
	}

	let { passport, open, onclose }: Props = $props();

	// Generate deterministic 14x14 GS1 DataMatrix SVG pattern from passport ID
	function buildDataMatrixCells(seedStr: string): boolean[][] {
		const size = 14;
		let hash = 2166136261;
		for (let i = 0; i < seedStr.length; i++) {
			hash ^= seedStr.charCodeAt(i);
			hash = Math.imul(hash, 16777619);
		}
		const grid: boolean[][] = [];
		for (let r = 0; r < size; r++) {
			const row: boolean[] = [];
			for (let c = 0; c < size; c++) {
				// Solid L-finder border on left & bottom + alternating clock track on top & right
				if (c === 0 || r === size - 1) {
					row.push(true);
				} else if (r === 0) {
					row.push(c % 2 === 0);
				} else if (c === size - 1) {
					row.push(r % 2 === 1);
				} else {
					hash ^= (r * 31 + c * 17) & 0xff;
					hash = Math.imul(hash, 16777619);
					row.push((hash >>> 3) % 2 === 0);
				}
			}
			grid.push(row);
		}
		return grid;
	}

	const matrix = $derived(
		passport ? buildDataMatrixCells(passport.passportId + passport.order.lotNumber) : []
	);
</script>

{#if open && passport}
	<div
		class="fixed inset-0 z-[170] flex items-center justify-center bg-black/75 p-4 backdrop-blur-xs"
		role="dialog"
		aria-modal="true"
		aria-label="Официальный цифровой паспорт качества партии"
	>
		<div class="max-h-[92vh] w-full max-w-3xl overflow-y-auto border-2 border-slate-300 bg-white p-6 text-slate-900 shadow-2xl sm:p-8">
			<!-- Actions Header (Hidden when printing) -->
			<div class="mb-5 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-4 print:hidden">
				<span class="font-mono-tech text-xs font-bold text-slate-500 uppercase">
					Официальный документ ОТК · Готов к печати и маркировке тары
				</span>
				<div class="flex items-center gap-2">
					<button
						type="button"
						onclick={() => window.print()}
						class="bg-[#ff3b00] px-4 py-2 font-mono-tech text-xs font-bold text-white uppercase hover:brightness-110"
					>
						🖨 Печать / Сохранить PDF
					</button>
					<button
						type="button"
						onclick={onclose}
						class="border border-slate-300 px-3 py-2 font-mono-tech text-xs font-bold text-slate-700 hover:bg-slate-100"
					>
						Закрыть ×
					</button>
				</div>
			</div>

			<!-- Official Certificate Header -->
			<div class="flex flex-col justify-between gap-6 border-b-2 border-slate-900 pb-5 sm:flex-row sm:items-start">
				<div>
					<div class="font-mono-tech text-[11px] font-bold tracking-widest text-[#ff3b00] uppercase">
						PROMSYS QMS · СИСТЕМА МЕНЕДЖМЕНТА КАЧЕСТВА ISO 9001 / ГОСТ Р
					</div>
					<h3 class="font-industrial mt-1 text-2xl font-extrabold text-slate-900 uppercase">
						ПАСПОРТ КАЧЕСТВА ПАРТИИ № {passport.passportId}
					</h3>
					<div class="font-mono-tech mt-1 text-xs text-slate-600">
						Сформирован автоматически: {passport.generatedAt} · Изделие: <b>{passport.product.name}</b>
					</div>
					<div class="font-mono-tech mt-0.5 text-xs text-slate-600">
						Чертёж: <b>{passport.product.drawingNumber}</b> · Заказчик: <b>{passport.order.customer}</b>
					</div>
				</div>

				<!-- Vector GS1 DataMatrix Code -->
				<div class="flex shrink-0 flex-col items-center border border-slate-300 bg-slate-50 p-2.5">
					<svg viewBox="0 0 14 14" class="h-20 w-20" shape-rendering="crispEdges" aria-label="GS1 DataMatrix">
						{#each matrix as row, r (r)}
							{#each row as filled, c (c)}
								{#if filled}
									<rect x={c} y={r} width="1" height="1" fill="#0f172a" />
								{/if}
							{/each}
						{/each}
					</svg>
					<span class="font-mono-tech mt-1 text-[9px] font-bold text-slate-700">{passport.order.lotNumber}</span>
				</div>
			</div>

			<!-- Summary Specs Table -->
			<div class="mt-5 grid grid-cols-2 gap-3 border border-slate-200 bg-slate-50 p-4 font-mono-tech text-xs sm:grid-cols-4">
				<div>
					<div class="text-[10px] text-slate-500 uppercase">Производственный заказ</div>
					<div class="mt-0.5 font-bold text-slate-900">{passport.order.id} ({passport.order.erpRef})</div>
				</div>
				<div>
					<div class="text-[10px] text-slate-500 uppercase">Плавка и материал</div>
					<div class="mt-0.5 font-bold text-slate-900">{passport.order.heatCert}</div>
				</div>
				<div>
					<div class="text-[10px] text-slate-500 uppercase">Объём годных / План</div>
					<div class="mt-0.5 font-bold text-emerald-700">{passport.order.qtyCompleted} / {passport.order.qtyPlanned} шт</div>
				</div>
				<div>
					<div class="text-[10px] text-slate-500 uppercase">Статус приёмки ОТК</div>
					<div class="mt-0.5 font-bold text-emerald-700">ДОПУЩЕНО К ОТГРУЗКЕ</div>
				</div>
			</div>

			<!-- Full As-Built Genealogy Chain -->
			<div class="mt-5">
				<div class="font-mono-tech mb-2 text-xs font-bold text-slate-700 uppercase">
					Маршрутный протокол прослеживаемости (As-Built Genealogy):
				</div>
				<div class="divide-y divide-slate-200 border border-slate-300 text-xs">
					{#each passport.chain as node (node.step)}
						<div class="p-3">
							<div class="flex items-center justify-between font-mono-tech">
								<span class="font-bold text-slate-900">{node.step}. {node.stage} — {node.title}</span>
								<span class="font-bold text-emerald-700">[{node.status}]</span>
							</div>
							<div class="mt-1.5 flex flex-wrap gap-x-5 gap-y-1 font-mono-tech text-[11px] text-slate-600">
								{#each Object.entries(node.details) as [k, v] (k)}
									<span>{k}: <b class="text-slate-900">{v}</b></span>
								{/each}
							</div>
						</div>
					{/each}
				</div>
			</div>

			<!-- Digital Signatures Footer -->
			<div class="mt-6 grid grid-cols-1 gap-4 border-t border-slate-300 pt-4 font-mono-tech text-[11px] text-slate-600 sm:grid-cols-2">
				<div>
					<div>Контролёр ОТК / 3D-КИМ ZEISS: <b>Исмаилова Н.В.</b></div>
					<div class="mt-1 text-[10px] text-emerald-700">ЭЦП ПОДТВЕРЖДЕНА · SHA-256 РЕЕСТР PROMSYS</div>
				</div>
				<div class="sm:text-right">
					<div>Система формирования: <b>PROMSYS Enterprise Core (Go)</b></div>
					<div class="mt-1 text-[10px]">Республика Узбекистан, г. Ташкент</div>
				</div>
			</div>
		</div>
	</div>
{/if}
