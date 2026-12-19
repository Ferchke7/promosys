import { ensureGoBackend } from '#lib/server/goSupervisor.ts';

export async function init(): Promise<void> {
	await ensureGoBackend().catch(() => {});
}
