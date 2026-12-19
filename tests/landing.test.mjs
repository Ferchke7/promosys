import assert from 'node:assert/strict';
import test from 'node:test';
import { spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';

const TEST_PORT = 3099;

async function startProdServer(port, dataDir) {
	const server = spawn('node', ['build/index.js'], {
		env: {
			...process.env,
			PORT: String(port),
			HOST: '127.0.0.1',
			PROMSYS_DATA_DIR: dataDir
		},
		stdio: 'ignore'
	});

	let healthy = false;
	for (let i = 0; i < 35; i++) {
		try {
			const res = await fetch(`http://127.0.0.1:${port}/`);
			if (res.status === 200) {
				healthy = true;
				break;
			}
		} catch {
			await sleep(200);
		}
	}
	assert.ok(healthy, `Server on port ${port} did not start in time`);
	return server;
}

test('production server renders landing page, security headers, JSON-LD, and /demo OS', async (t) => {
	const dir = mkdtempSync(join(tmpdir(), 'promsys-test-1-'));
	const server = await startProdServer(TEST_PORT, dir);
	t.after(() => {
		server.kill();
		rmSync(dir, { recursive: true, force: true });
	});

	const res = await fetch(`http://127.0.0.1:${TEST_PORT}/`);
	assert.equal(res.status, 200);
	assert.equal(res.headers.get('x-content-type-options'), 'nosniff');
	assert.equal(res.headers.get('x-frame-options'), 'SAMEORIGIN');

	const html = await res.text();
	assert.match(html, /PROMSYS/i);
	assert.match(html, /MES/i);
	assert.match(html, /APS/i);
	assert.match(html, /WMS/i);
	assert.match(html, /application\/ld\+json/);
	assert.match(html, /\+998 \(77\) 117-66-96/);
	assert.match(html, /promsys_uz/);
	assert.match(html, /ferchke@yandex\.ru/);
	assert.match(html, /3D-Цех/i);
	assert.match(html, /РАБОЧЕЕ ДЕМО ЭКОСИСТЕМЫ ЗАВОДА/i);
	assert.match(html, /РЕШЕНИЯ ПОД СПЕЦИФИКУ ВАШЕГО ПРОИЗВОДСТВА/i);
	assert.doesNotMatch(html, /Pixelify\+Sans/);

	const demoRes = await fetch(`http://127.0.0.1:${TEST_PORT}/demo?tab=cmms`);
	assert.equal(demoRes.status, 200);
	const demoHtml = await demoRes.text();
	assert.match(demoHtml, /PROMSYS Enterprise OS/i);
});

test('Go v2.4 backend handles BOM, APS, Fault+CMMS, CSV exports, and Prometheus metrics', async (t) => {
	const port = TEST_PORT + 3;
	const dir = mkdtempSync(join(tmpdir(), 'promsys-test-2-'));
	const server = await startProdServer(port, dir);
	t.after(() => {
		server.kill();
		rmSync(dir, { recursive: true, force: true });
	});

	// 1. Health check v2.4.0
	const healthRes = await fetch(`http://127.0.0.1:${port}/api/v1/health`);
	assert.equal(healthRes.status, 200);
	const health = await healthRes.json();
	assert.equal(health.status, 'ok');
	assert.equal(health.version, '2.4.0');

	// 2. Prometheus metrics exposition
	const promRes = await fetch(`http://127.0.0.1:${port}/api/v1/metrics`);
	assert.equal(promRes.status, 200);
	const promText = await promRes.text();
	assert.match(promText, /promsys_plant_oee_percent/);
	assert.match(promText, /promsys_machine_vibration_mms\{machine="CNC-01"\}/);

	// 3. Create custom Product BOM
	const bomRes = await fetch(`http://127.0.0.1:${port}/api/v1/bom`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({
			drawingNumber: 'УЗ-700.01',
			name: 'Шпиндельная втулка ВТ6',
			materialSpec: 'Титан ВТ6',
			rawMaterialSku: 'MAT-TI-VT6',
			rawQtyPerUnit: 3.5,
			materialCostUsd: 45,
			targetPriceUsd: 130
		})
	});
	assert.equal(bomRes.status, 201);
	const bomPayload = await bomRes.json();
	assert.ok(bomPayload.product.id.startsWith('PRD-'));

	// 4. Create Order for custom BOM & verify unit costing
	const orderRes = await fetch(`http://127.0.0.1:${port}/api/v1/orders`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({
			customer: 'АО Алмалыкский ГМК',
			productId: bomPayload.product.id,
			priority: 'P0',
			qtyPlanned: 40,
			dueOffsetMin: 210
		})
	});
	assert.equal(orderRes.status, 201);
	const orderPayload = await orderRes.json();
	assert.ok(orderPayload.order.actualCostUsd > 0);

	// 5. Fault CNC-01 -> verify APS reroutes + emergency CMMS ticket created
	const faultRes = await fetch(`http://127.0.0.1:${port}/api/v1/machines/fault`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ machineId: 'CNC-01', fault: true, reason: 'Bearing overtemp' })
	});
	assert.equal(faultRes.status, 200);
	const faultPayload = await faultRes.json();
	assert.equal(
		faultPayload.snapshot.schedule.tasks.filter((x) => x.machineId === 'CNC-01').length,
		0
	);
	const emgTicket = faultPayload.snapshot.maintenance.find(
		(tk) => tk.machineId === 'CNC-01' && tk.type === 'EMERGENCY'
	);
	assert.ok(emgTicket, 'Expected automatic emergency CMMS ticket on fault');

	// 6. Complete CMMS repair -> restores CNC-01 to RUNNING
	const cmmsRes = await fetch(`http://127.0.0.1:${port}/api/v1/cmms/action`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ action: 'COMPLETE_REPAIR', ticketId: emgTicket.id })
	});
	assert.equal(cmmsRes.status, 200);
	const cmmsPayload = await cmmsRes.json();
	const restoredCnc = cmmsPayload.snapshot.machines.find((m) => m.id === 'CNC-01');
	assert.equal(restoredCnc.status, 'RUNNING');

	// 7. CSV Excel exports
	const csvOrders = await fetch(`http://127.0.0.1:${port}/api/v1/export/orders.csv`);
	assert.equal(csvOrders.status, 200);
	assert.match(csvOrders.headers.get('content-disposition') ?? '', /promsys_orders_report\.csv/);
	const csvText = await csvOrders.text();
	assert.match(csvText, /АО Алмалыкский ГМК/);

	const csvShift = await fetch(`http://127.0.0.1:${port}/api/v1/export/shift-report.csv`);
	assert.equal(csvShift.status, 200);
	assert.match(await csvShift.text(), /DMG MORI/);
});

test('production server serves all 4 industrial 3D GLB models', async (t) => {
	const port = TEST_PORT + 2;
	const dir = mkdtempSync(join(tmpdir(), 'promsys-test-3-'));
	const server = await startProdServer(port, dir);
	t.after(() => {
		server.kill();
		rmSync(dir, { recursive: true, force: true });
	});

	for (const model of ['cnc.glb', 'kuka.glb', 'conveyer.glb', 'factory_cell.glb']) {
		const headRes = await fetch(`http://127.0.0.1:${port}/models/${model}`, { method: 'HEAD' });
		assert.equal(headRes.status, 200, `Expected 200 for /models/${model}`);
	}
});

test('production server serves robots.txt and sitemap.xml', async (t) => {
	const port = TEST_PORT + 1;
	const dir = mkdtempSync(join(tmpdir(), 'promsys-test-4-'));
	const server = await startProdServer(port, dir);
	t.after(() => {
		server.kill();
		rmSync(dir, { recursive: true, force: true });
	});

	const robotsRes = await fetch(`http://127.0.0.1:${port}/robots.txt`);
	assert.equal(robotsRes.status, 200);
	assert.match(await robotsRes.text(), /sitemap\.xml/i);

	const sitemapRes = await fetch(`http://127.0.0.1:${port}/sitemap.xml`);
	assert.equal(sitemapRes.status, 200);
	assert.match(await sitemapRes.text(), /https:\/\/promosys\.duda\.uz\/demo/);
});
