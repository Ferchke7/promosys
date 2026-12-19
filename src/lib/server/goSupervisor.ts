import { spawn, type ChildProcess } from 'node:child_process';
import { existsSync } from 'node:fs';
import { resolve } from 'node:path';

let goChild: ChildProcess | null = null;
let bootPromise: Promise<string> | null = null;

function resolveGoAddr(): { hostPort: string; baseUrl: string } {
	if (process.env.PROMSYS_GO_URL) {
		const url = process.env.PROMSYS_GO_URL.replace(/\/+$/, '');
		const hostPort = url.replace(/^https?:\/\//, '');
		return { hostPort, baseUrl: url };
	}
	const appPort = Number(process.env.PORT || 8080);
	const goPort = Number.isFinite(appPort) && appPort > 0 ? appPort + 10000 : 18080;
	const hostPort = `127.0.0.1:${goPort}`;
	return { hostPort, baseUrl: `http://${hostPort}` };
}

async function isHealthy(baseUrl: string): Promise<boolean> {
	try {
		const res = await fetch(`${baseUrl}/api/v1/health`, {
			signal: AbortSignal.timeout(350)
		});
		return res.ok;
	} catch {
		return false;
	}
}

export async function ensureGoBackend(): Promise<string> {
	const { hostPort, baseUrl } = resolveGoAddr();
	if (await isHealthy(baseUrl)) {
		return baseUrl;
	}

	if (bootPromise) {
		return bootPromise;
	}

	bootPromise = (async () => {
		if (await isHealthy(baseUrl)) {
			return baseUrl;
		}

		const binPath = resolve(process.cwd(), 'bin', 'promsysd');
		const backendDir = resolve(process.cwd(), 'backend');

		if (!goChild || goChild.killed || goChild.exitCode !== null) {
			const env = {
				...process.env,
				PROMSYS_GO_ADDR: hostPort
			};

			if (existsSync(binPath)) {
				goChild = spawn(binPath, [], {
					cwd: process.cwd(),
					env,
					stdio: 'ignore'
				});
			} else if (existsSync(backendDir)) {
				goChild = spawn('go', ['run', './cmd/promsysd'], {
					cwd: backendDir,
					env,
					stdio: 'ignore'
				});
			}

			if (goChild) {
				goChild.unref();
				const cleanup = () => {
					if (goChild && !goChild.killed) {
						try {
							goChild.kill('SIGTERM');
						} catch {
							// ignore cleanup errors
						}
					}
				};
				process.once('exit', cleanup);
				process.once('SIGTERM', cleanup);
				process.once('SIGINT', cleanup);
			}
		}

		for (let i = 0; i < 40; i++) {
			if (await isHealthy(baseUrl)) {
				return baseUrl;
			}
			await new Promise((r) => setTimeout(r, 75));
		}

		return baseUrl;
	})().finally(() => {
		bootPromise = null;
	});

	return bootPromise;
}
