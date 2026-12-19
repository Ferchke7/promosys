import assert from 'node:assert/strict';
import test from 'node:test';
import { spawn } from 'node:child_process';
import { setTimeout as sleep } from 'node:timers/promises';

const TEST_PORT = 3099;

async function startProdServer(port) {
	const server = spawn('node', ['build/index.js'], {
		env: { ...process.env, PORT: String(port), HOST: '127.0.0.1' },
		stdio: 'ignore'
	});

	let healthy = false;
	for (let i = 0; i < 30; i++) {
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

test('production server renders redesigned PROMSYS landing page and /demo workstation', async (t) => {
	const server = await startProdServer(TEST_PORT);
	t.after(() => server.kill());

	const res = await fetch(`http://127.0.0.1:${TEST_PORT}/`);
	assert.equal(res.status, 200);
	const html = await res.text();

	assert.match(html, /PROMSYS/i);
	assert.match(html, /MES/i);
	assert.match(html, /APS/i);
	assert.match(html, /WMS/i);
	assert.match(html, /\+998 \(77\) 117-66-96/);
	assert.match(html, /promsys_uz/);
	assert.match(html, /ferchke@yandex\.ru/);
	assert.match(html, /3D-Цех/i);
	assert.match(html, /РАБОЧЕЕ ДЕМО ЭКОСИСТЕМЫ ЗАВОДА/i);
	assert.doesNotMatch(html, /TAKT \/\/ OS/);
	assert.doesNotMatch(html, /Pixelify\+Sans/);

	const demoRes = await fetch(`http://127.0.0.1:${TEST_PORT}/demo`);
	assert.equal(demoRes.status, 200);
	const demoHtml = await demoRes.text();
	assert.match(demoHtml, /PROMSYS OS/i);
});

test('production server proxies real Go industrial backend APIs (APS, MES, WMS, QMS, Pilot)', async (t) => {
	const port = TEST_PORT + 3;
	const server = await startProdServer(port);
	t.after(() => server.kill());

	// 1. Health check from Go engine
	const healthRes = await fetch(`http://127.0.0.1:${port}/api/v1/health`);
	assert.equal(healthRes.status, 200);
	const health = await healthRes.json();
	assert.equal(health.status, 'ok');
	assert.equal(health.service, 'promsysd-go-industrial-core');

	// 2. Full plant snapshot
	const stateRes = await fetch(`http://127.0.0.1:${port}/api/v1/state`);
	assert.equal(stateRes.status, 200);
	const state = await stateRes.json();
	assert.ok(state.machines.length >= 10);
	assert.ok(state.schedule.tasks.length > 0);
	assert.match(state.runtime.goVersion, /^go1\./);

	// 3. Create real production order & verify Go APS reschedules
	const orderRes = await fetch(`http://127.0.0.1:${port}/api/v1/orders`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({
			customer: 'АО Алмалыкский ГМК',
			productId: 'PRD-102',
			priority: 'P0',
			qtyPlanned: 60,
			dueOffsetMin: 200
		})
	});
	assert.equal(orderRes.status, 201);
	const orderPayload = await orderRes.json();
	assert.ok(orderPayload.order.id.startsWith('ORD-'));

	// 4. Fault CNC-01 and verify Go APS reroutes operations away from CNC-01
	const faultRes = await fetch(`http://127.0.0.1:${port}/api/v1/machines/fault`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ machineId: 'CNC-01', fault: true, reason: 'Integration test fault' })
	});
	assert.equal(faultRes.status, 200);
	const faultPayload = await faultRes.json();
	const cnc01Tasks = faultPayload.snapshot.schedule.tasks.filter((x) => x.machineId === 'CNC-01');
	assert.equal(cnc01Tasks.length, 0);

	// 5. Digital Batch Genealogy Passport
	const traceRes = await fetch(
		`http://127.0.0.1:${port}/api/v1/traceability?id=${encodeURIComponent(orderPayload.order.id)}`
	);
	assert.equal(traceRes.status, 200);
	const passport = await traceRes.json();
	assert.equal(passport.order.id, orderPayload.order.id);
	assert.ok(passport.chain.length >= 4);
});

test('production server serves all 4 industrial 3D GLB models', async (t) => {
	const port = TEST_PORT + 2;
	const server = await startProdServer(port);
	t.after(() => server.kill());

	for (const model of ['cnc.glb', 'kuka.glb', 'conveyer.glb', 'factory_cell.glb']) {
		const headRes = await fetch(`http://127.0.0.1:${port}/models/${model}`, { method: 'HEAD' });
		assert.equal(headRes.status, 200, `Expected 200 for /models/${model}`);
	}
});

test('production server serves robots.txt and sitemap.xml', async (t) => {
	const port = TEST_PORT + 1;
	const server = await startProdServer(port);
	t.after(() => server.kill());

	const robotsRes = await fetch(`http://127.0.0.1:${port}/robots.txt`);
	assert.equal(robotsRes.status, 200);
	const robots = await robotsRes.text();
	assert.match(robots, /User-agent:\s*\*/i);
	assert.match(robots, /sitemap\.xml/i);

	const sitemapRes = await fetch(`http://127.0.0.1:${port}/sitemap.xml`);
	assert.equal(sitemapRes.status, 200);
	const sitemap = await sitemapRes.text();
	assert.match(sitemap, /https:\/\/promosys\.duda\.uz\//);
});
