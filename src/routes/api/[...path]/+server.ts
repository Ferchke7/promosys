import type { RequestHandler } from './$types';
import { ensureGoBackend } from '#lib/server/goSupervisor.ts';

const proxy: RequestHandler = async ({ params, request, url }) => {
	const upstreamBase = await ensureGoBackend();
	const subPath = params.path ?? '';
	const targetUrl = `${upstreamBase}/api/${subPath}${url.search}`;

	const headers = new Headers();
	const contentType = request.headers.get('content-type');
	if (contentType) headers.set('content-type', contentType);
	const accept = request.headers.get('accept');
	if (accept) headers.set('accept', accept);

	const init: RequestInit = {
		method: request.method,
		headers
	};

	if (request.method !== 'GET' && request.method !== 'HEAD') {
		init.body = await request.arrayBuffer();
	}

	try {
		const upstreamRes = await fetch(targetUrl, init);
		const outHeaders = new Headers();
		const upType = upstreamRes.headers.get('content-type');
		if (upType) outHeaders.set('content-type', upType);
		const upDisp = upstreamRes.headers.get('content-disposition');
		if (upDisp) outHeaders.set('content-disposition', upDisp);
		const upCache = upstreamRes.headers.get('cache-control');
		if (upCache) outHeaders.set('cache-control', upCache);
		if (upType?.includes('text/event-stream')) {
			outHeaders.set('x-accel-buffering', 'no');
			outHeaders.set('connection', 'keep-alive');
		}

		return new Response(upstreamRes.body, {
			status: upstreamRes.status,
			headers: outHeaders
		});
	} catch (err) {
		return new Response(
			JSON.stringify({
				error: 'Go industrial backend unavailable',
				detail: err instanceof Error ? err.message : String(err)
			}),
			{
				status: 502,
				headers: { 'content-type': 'application/json' }
			}
		);
	}
};

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const DELETE = proxy;
export const OPTIONS = proxy;
