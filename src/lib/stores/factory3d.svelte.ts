import type { FactorySceneManager } from '#lib/three/factoryScene.ts';
import type {
	CameraPreset,
	SceneTelemetry,
	ViewShaderMode
} from '#lib/three/factoryPresets.ts';
import { CAMERA_PRESETS } from '#lib/three/factoryPresets.ts';

class Factory3DStore {
	manager: FactorySceneManager | null = $state(null);
	telemetry: SceneTelemetry = $state({
		camAzimuth: 42,
		camElev: 14.6,
		fps: 60,
		loadedGlbs: 4,
		mode: 'pbr'
	});
	pins: Record<string, { x: number; y: number; visible: boolean }> = $state({});
	activePresetId: string = $state('overview');
	shaderMode: ViewShaderMode = $state('pbr');
	isKinematics: boolean = $state(true);
	isRoofCutaway: boolean = $state(true);
	isAutoRotate: boolean = $state(false);
	showPins: boolean = $state(true);

	setManager(mgr: FactorySceneManager | null): void {
		this.manager = mgr;
		if (!mgr) return;
		mgr.onTelemetryUpdate = (t) => {
			this.telemetry = t;
		};
		mgr.onMachinePinsUpdate = (list) => {
			const next: Record<string, { x: number; y: number; visible: boolean }> = {};
			for (const p of list) {
				next[p.id] = { x: p.x, y: p.y, visible: p.visible };
			}
			this.pins = next;
		};
	}

	selectPreset(preset: CameraPreset): void {
		this.activePresetId = preset.id;
		this.manager?.flyToPreset(preset);
	}

	focusMachine(machineId: string): void {
		this.activePresetId = '';
		this.manager?.focusMachine(machineId);
	}

	setShaderMode(mode: ViewShaderMode): void {
		this.shaderMode = mode;
		this.manager?.applyShaderMode(mode);
	}

	toggleKinematics(): void {
		this.isKinematics = !this.isKinematics;
		if (this.manager) {
			this.manager.isKinematicsActive = this.isKinematics;
		}
	}

	toggleRoof(): void {
		this.isRoofCutaway = !this.isRoofCutaway;
		this.manager?.setRoofCutaway(this.isRoofCutaway);
	}

	toggleAutoRotate(): void {
		this.isAutoRotate = !this.isAutoRotate;
		if (this.manager) {
			this.manager.isAutoRotate = this.isAutoRotate;
		}
	}

	resetView(): void {
		const overview = CAMERA_PRESETS[0];
		this.selectPreset(overview);
	}

	zoom(delta: number): void {
		this.manager?.zoomStep(delta);
	}
}

export const factory3d = new Factory3DStore();
