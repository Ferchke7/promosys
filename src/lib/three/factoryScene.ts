import * as THREE from 'three';
import { OrbitControls } from 'three/examples/jsm/controls/OrbitControls.js';
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js';
import type { AGVUnit, Machine } from '#lib/stores/plant.svelte.ts';
import type { CameraPreset, SceneTelemetry, ViewShaderMode } from './factoryPresets.ts';

interface MachineRig {
	id: string;
	position: THREE.Vector3;
	root: THREE.Group;
	hitBox: THREE.Mesh;
	redLamp: THREE.MeshStandardMaterial;
	amberLamp: THREE.MeshStandardMaterial;
	greenLamp: THREE.MeshStandardMaterial;
	floorRingMat: THREE.MeshBasicMaterial;
	movingPart?: THREE.Object3D;
	weldLight?: THREE.PointLight;
	status: string;
	loadPct: number;
	tempC: number;
}

interface AGVRig {
	group: THREE.Group;
	curve: THREE.CatmullRomCurve3;
	progress: number;
	beaconMat: THREE.MeshStandardMaterial;
}

export class FactorySceneManager {
	private container: HTMLElement;
	private canvas: HTMLCanvasElement;
	private scene!: THREE.Scene;
	private camera!: THREE.PerspectiveCamera;
	private renderer!: THREE.WebGLRenderer;
	private controls!: OrbitControls;

	private rootGroup = new THREE.Group();
	private roofGroup = new THREE.Group();
	private craneBridge = new THREE.Group();
	private craneTrolley = new THREE.Group();
	private craneLoadPendulum = new THREE.Group();
	private stackerCarriage = new THREE.Group();
	private cmmBridge = new THREE.Group();
	private laserNozzle = new THREE.Group();
	private laserPointLight?: THREE.PointLight;
	private dockTruck = new THREE.Group();
	private conveyorWorkpieces: { mesh: THREE.Mesh; offset: number }[] = [];
	private sparkSystem?: THREE.Points;
	private sparkVelocities: Float32Array = new Float32Array(0);

	private machineRigs = new Map<string, MachineRig>();
	private agvRigs: AGVRig[] = [];
	private mixers: THREE.AnimationMixer[] = [];
	private defaultMaterials = new Map<THREE.Mesh, THREE.Material | THREE.Material[]>();
	private wireframeMat!: THREE.MeshBasicMaterial;

	private raycaster = new THREE.Raycaster();
	private pointerDownPos = { x: 0, y: 0 };
	private hoveredMachineId: string | null = null;

	private camAnim = {
		active: false,
		fromPos: new THREE.Vector3(),
		toPos: new THREE.Vector3(),
		fromTarget: new THREE.Vector3(),
		toTarget: new THREE.Vector3(),
		t: 0
	};

	public isKinematicsActive = true;
	public isRoofCutaway = true;
	public isAutoRotate = false;
	public shaderMode: ViewShaderMode = 'pbr';
	public loadedGlbCount = 0;

	private roofTargetY = 5.5;
	private frameCount = 0;
	private lastFpsTime = 0;
	private currentFps = 60;
	private clock = new THREE.Clock();
	private reqId: number | null = null;
	private isDisposed = false;

	public onTelemetryUpdate?: (t: SceneTelemetry) => void;
	public onMachinePinsUpdate?: (
		pins: { id: string; x: number; y: number; visible: boolean }[]
	) => void;
	public onMachineSelect?: (machineId: string) => void;

	constructor(container: HTMLElement, canvas: HTMLCanvasElement) {
		this.container = container;
		this.canvas = canvas;
		this.init();
	}

	private init(): void {
		const width = Math.max(320, this.container.clientWidth);
		const height = Math.max(320, this.container.clientHeight);

		this.scene = new THREE.Scene();
		this.scene.background = new THREE.Color(0x090c10);
		this.scene.fog = new THREE.FogExp2(0x090c10, 0.014);

		this.camera = new THREE.PerspectiveCamera(35, width / height, 0.2, 150);
		this.camera.position.set(22.5, 14.6, 20.5);

		this.renderer = new THREE.WebGLRenderer({
			canvas: this.canvas,
			antialias: true,
			powerPreference: 'high-performance'
		});
		this.renderer.setSize(width, height);
		this.renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
		this.renderer.toneMapping = THREE.ACESFilmicToneMapping;
		this.renderer.toneMappingExposure = 1.18;
		this.renderer.shadowMap.enabled = true;
		this.renderer.shadowMap.type = THREE.PCFSoftShadowMap;

		this.wireframeMat = new THREE.MeshBasicMaterial({
			color: 0x38bdf8,
			wireframe: true,
			transparent: true,
			opacity: 0.55
		});

		this.controls = new OrbitControls(this.camera, this.canvas);
		this.controls.enableDamping = true;
		this.controls.dampingFactor = 0.065;
		this.controls.minDistance = 5.5;
		this.controls.maxDistance = 44.0;
		this.controls.maxPolarAngle = Math.PI / 2 - 0.04;
		this.controls.target.set(1.0, 1.4, 0.2);
		this.controls.update();

		this.buildEnvironmentReflections();
		this.setupIndustrialLighting();

		this.scene.add(this.rootGroup);
		this.buildEpoxyFactoryFloor();
		this.buildSteelHallStructure();
		this.buildOverheadBridgeCrane();
		this.buildMezzanineControlRoom();
		this.buildMachineWorkcells();
		this.buildHighBayASRS();
		this.buildLogisticsDockAndSemiTruck();
		this.buildCleanroomCMM();
		this.buildOverheadZoneSigns();
		this.buildAGVFleet();
		this.buildWeldingSparkSystem();
		void this.loadRealGLBModels();

		this.roofGroup.position.y = this.roofTargetY;

		this.canvas.addEventListener('pointerdown', this.handlePointerDown);
		this.canvas.addEventListener('pointermove', this.handlePointerMove);
		this.canvas.addEventListener('pointerup', this.handlePointerUp);
		window.addEventListener('resize', this.onResize);

		this.animate();
	}

	private buildEnvironmentReflections(): void {
		const pmrem = new THREE.PMREMGenerator(this.renderer);
		const envScene = new THREE.Scene();
		envScene.background = new THREE.Color(0x0f141c);

		const stripGeo = new THREE.PlaneGeometry(14, 1.4);
		const stripCool = new THREE.MeshBasicMaterial({ color: 0xdbeafe, side: THREE.DoubleSide });
		const stripWarm = new THREE.MeshBasicMaterial({ color: 0xfed7aa, side: THREE.DoubleSide });

		for (let i = -2; i <= 2; i++) {
			const strip = new THREE.Mesh(stripGeo, i % 2 === 0 ? stripCool : stripWarm);
			strip.position.set(0, 12, i * 4.5);
			strip.rotation.x = Math.PI / 2;
			envScene.add(strip);
		}

		const sideGlow = new THREE.Mesh(
			new THREE.PlaneGeometry(24, 6),
			new THREE.MeshBasicMaterial({ color: 0x38bdf8, side: THREE.DoubleSide })
		);
		sideGlow.position.set(-16, 5, 0);
		sideGlow.rotation.y = Math.PI / 2;
		envScene.add(sideGlow);

		const envRT = pmrem.fromScene(envScene, 0.04);
		this.scene.environment = envRT.texture;
		pmrem.dispose();
	}

	private setupIndustrialLighting(): void {
		const hemi = new THREE.HemisphereLight(0xdbeafe, 0x111827, 0.88);
		this.scene.add(hemi);

		const keyLight = new THREE.DirectionalLight(0xf8fafc, 2.15);
		keyLight.position.set(18, 28, 16);
		keyLight.castShadow = true;
		keyLight.shadow.mapSize.set(2048, 2048);
		keyLight.shadow.camera.near = 4;
		keyLight.shadow.camera.far = 72;
		keyLight.shadow.camera.left = -21;
		keyLight.shadow.camera.right = 23;
		keyLight.shadow.camera.top = 16;
		keyLight.shadow.camera.bottom = -16;
		keyLight.shadow.bias = -0.0004;
		this.scene.add(keyLight);

		const rimLight = new THREE.DirectionalLight(0x38bdf8, 0.72);
		rimLight.position.set(-20, 14, -14);
		this.scene.add(rimLight);

		const warmAccent = new THREE.DirectionalLight(0xf97316, 0.44);
		warmAccent.position.set(14, 9, -12);
		this.scene.add(warmAccent);
	}

	private createFloorTexture(): THREE.CanvasTexture {
		const c = document.createElement('canvas');
		c.width = 1024;
		c.height = 1024;
		const ctx = c.getContext('2d')!;

		ctx.fillStyle = '#161b22';
		ctx.fillRect(0, 0, 1024, 1024);

		for (let i = 0; i < 3600; i++) {
			const x = (i * 73) % 1024;
			const y = (i * 137) % 1024;
			ctx.fillStyle = i % 2 === 0 ? 'rgba(255,255,255,0.024)' : 'rgba(0,0,0,0.08)';
			ctx.fillRect(x, y, 2, 2);
		}

		ctx.strokeStyle = 'rgba(255, 255, 255, 0.055)';
		ctx.lineWidth = 2;
		for (let g = 0; g <= 1024; g += 64) {
			ctx.beginPath();
			ctx.moveTo(g, 0);
			ctx.lineTo(g, 1024);
			ctx.stroke();
			ctx.beginPath();
			ctx.moveTo(0, g);
			ctx.lineTo(1024, g);
			ctx.stroke();
		}

		// Central AGV corridor
		ctx.strokeStyle = '#eab308';
		ctx.lineWidth = 4;
		ctx.strokeRect(80, 442, 864, 140);

		ctx.setLineDash([18, 14]);
		ctx.strokeStyle = 'rgba(56, 189, 248, 0.6)';
		ctx.lineWidth = 3;
		ctx.beginPath();
		ctx.moveTo(96, 512);
		ctx.lineTo(930, 512);
		ctx.stroke();
		ctx.setLineDash([]);

		ctx.strokeStyle = 'rgba(245, 158, 11, 0.5)';
		ctx.lineWidth = 3;
		for (const [bx, by, bw, bh] of [
			[136, 180, 560, 210],
			[136, 634, 560, 210],
			[726, 200, 210, 600]
		]) {
			ctx.strokeRect(bx, by, bw, bh);
		}

		const tex = new THREE.CanvasTexture(c);
		tex.colorSpace = THREE.SRGBColorSpace;
		tex.anisotropy = 8;
		return tex;
	}

	private buildEpoxyFactoryFloor(): void {
		const floorTex = this.createFloorTexture();
		const floorMat = new THREE.MeshStandardMaterial({
			map: floorTex,
			roughness: 0.35,
			metalness: 0.16
		});

		const slab = new THREE.Mesh(new THREE.BoxGeometry(31, 0.35, 20.5), floorMat);
		slab.position.set(1.0, -0.175, 0);
		slab.receiveShadow = true;
		this.rootGroup.add(slab);
		this.trackMesh(slab);

		// Exterior logistics asphalt lane on East side for Euro semi-truck
		const roadMat = new THREE.MeshStandardMaterial({
			color: 0x12161d,
			roughness: 0.72,
			metalness: 0.08
		});
		const dockApron = new THREE.Mesh(new THREE.BoxGeometry(9.5, 0.32, 20.5), roadMat);
		dockApron.position.set(21.2, -0.18, 0);
		dockApron.receiveShadow = true;
		this.rootGroup.add(dockApron);

		const apronMat = new THREE.MeshStandardMaterial({
			color: 0x090c10,
			roughness: 0.88,
			metalness: 0.04
		});
		const apron = new THREE.Mesh(new THREE.PlaneGeometry(120, 120), apronMat);
		apron.rotation.x = -Math.PI / 2;
		apron.position.y = -0.36;
		this.rootGroup.add(apron);
	}

	private buildSteelHallStructure(): void {
		const steelDark = new THREE.MeshStandardMaterial({
			color: 0x262f3b,
			roughness: 0.42,
			metalness: 0.82
		});
		const hazardYellow = new THREE.MeshStandardMaterial({
			color: 0xeab308,
			roughness: 0.45,
			metalness: 0.25
		});
		const pipeBlue = new THREE.MeshStandardMaterial({
			color: 0x0284c7,
			roughness: 0.32,
			metalness: 0.55
		});
		const busbarCopper = new THREE.MeshStandardMaterial({
			color: 0xd97706,
			roughness: 0.28,
			metalness: 0.88
		});

		const xColumns = [-13.2, -7.8, -2.4, 3.0, 8.4, 14.2];
		for (const x of xColumns) {
			for (const z of [-9.4, 9.4]) {
				const colGroup = new THREE.Group();
				colGroup.position.set(x, 0, z);

				const web = new THREE.Mesh(new THREE.BoxGeometry(0.28, 7.6, 0.36), steelDark);
				web.position.y = 3.8;
				web.castShadow = true;
				colGroup.add(web);
				this.trackMesh(web);

				const guard = new THREE.Mesh(new THREE.BoxGeometry(0.44, 0.9, 0.5), hazardYellow);
				guard.position.y = 0.45;
				colGroup.add(guard);
				this.trackMesh(guard);

				this.rootGroup.add(colGroup);
			}
		}

		for (const z of [-9.1, 9.1]) {
			const girder = new THREE.Mesh(new THREE.BoxGeometry(28.2, 0.42, 0.32), steelDark);
			girder.position.set(0.6, 6.2, z);
			girder.castShadow = true;
			this.rootGroup.add(girder);
			this.trackMesh(girder);
		}

		const airPipe = new THREE.Mesh(new THREE.CylinderGeometry(0.09, 0.09, 27.4, 12), pipeBlue);
		airPipe.rotation.z = Math.PI / 2;
		airPipe.position.set(0.6, 5.1, -9.15);
		this.rootGroup.add(airPipe);
		this.trackMesh(airPipe);

		const powerBus = new THREE.Mesh(new THREE.BoxGeometry(27.4, 0.16, 0.22), busbarCopper);
		powerBus.position.set(0.6, 4.75, -9.15);
		this.rootGroup.add(powerBus);
		this.trackMesh(powerBus);

		const wallMat = new THREE.MeshStandardMaterial({
			color: 0x151b24,
			roughness: 0.62,
			metalness: 0.45
		});
		const northWall = new THREE.Mesh(new THREE.BoxGeometry(28.4, 7.4, 0.18), wallMat);
		northWall.position.set(0.6, 3.7, -9.55);
		northWall.receiveShadow = true;
		this.rootGroup.add(northWall);
		this.trackMesh(northWall);

		const lampEmissive = new THREE.MeshBasicMaterial({ color: 0xe0f2fe });
		for (const x of xColumns) {
			const trussChord = new THREE.Mesh(new THREE.BoxGeometry(0.22, 0.38, 19.0), steelDark);
			trussChord.position.set(x, 7.6, 0);
			this.roofGroup.add(trussChord);
			this.trackMesh(trussChord);

			for (const zLamp of [-5.2, 0, 5.2]) {
				const fixture = new THREE.Mesh(new THREE.BoxGeometry(0.9, 0.08, 0.34), lampEmissive);
				fixture.position.set(x, 7.36, zLamp);
				this.roofGroup.add(fixture);
			}
		}
		this.rootGroup.add(this.roofGroup);
	}

	private buildOverheadBridgeCrane(): void {
		const craneYellow = new THREE.MeshStandardMaterial({
			color: 0xd97706,
			roughness: 0.36,
			metalness: 0.58
		});
		const darkMetal = new THREE.MeshStandardMaterial({
			color: 0x1f2937,
			roughness: 0.4,
			metalness: 0.85
		});
		const machinedSteel = new THREE.MeshStandardMaterial({
			color: 0xcbd5e1,
			roughness: 0.22,
			metalness: 0.92
		});

		this.craneBridge.position.set(-1.5, 6.55, 0);

		for (const zOff of [-0.42, 0.42]) {
			const beam = new THREE.Mesh(new THREE.BoxGeometry(0.32, 0.45, 18.2), craneYellow);
			beam.position.z = zOff;
			beam.castShadow = true;
			this.craneBridge.add(beam);
			this.trackMesh(beam);
		}

		for (const zEnd of [-9.1, 9.1]) {
			const truck = new THREE.Mesh(new THREE.BoxGeometry(1.5, 0.32, 0.5), darkMetal);
			truck.position.set(0, -0.15, zEnd);
			this.craneBridge.add(truck);
			this.trackMesh(truck);
		}

		const trolleyBody = new THREE.Mesh(new THREE.BoxGeometry(1.05, 0.34, 1.15), darkMetal);
		trolleyBody.position.y = 0.25;
		this.craneTrolley.add(trolleyBody);
		this.trackMesh(trolleyBody);

		// Suspended Load Pendulum (Hoist slings + machined turbine shaft billet)
		const cable = new THREE.Mesh(new THREE.CylinderGeometry(0.025, 0.025, 2.2, 8), darkMetal);
		cable.position.y = -1.1;
		this.craneLoadPendulum.add(cable);

		const hookBlock = new THREE.Mesh(new THREE.BoxGeometry(0.42, 0.32, 0.32), craneYellow);
		hookBlock.position.y = -2.25;
		this.craneLoadPendulum.add(hookBlock);

		const billet = new THREE.Mesh(
			new THREE.CylinderGeometry(0.24, 0.24, 1.45, 20),
			machinedSteel
		);
		billet.rotation.z = Math.PI / 2;
		billet.position.y = -2.65;
		billet.castShadow = true;
		this.craneLoadPendulum.add(billet);

		this.craneTrolley.add(this.craneLoadPendulum);
		this.craneBridge.add(this.craneTrolley);
		this.rootGroup.add(this.craneBridge);
	}

	private buildOverheadZoneSigns(): void {
		const makeSign = (label: string, sub: string, pos: [number, number, number]) => {
			const c = document.createElement('canvas');
			c.width = 512;
			c.height = 112;
			const ctx = c.getContext('2d')!;

			ctx.fillStyle = '#0b0f17';
			ctx.fillRect(0, 0, 512, 112);
			ctx.strokeStyle = '#ff3b00';
			ctx.lineWidth = 6;
			ctx.strokeRect(3, 3, 506, 106);

			ctx.fillStyle = '#ff3b00';
			ctx.fillRect(0, 0, 14, 112);

			ctx.fillStyle = '#f8fafc';
			ctx.font = 'bold 28px Inter, sans-serif';
			ctx.fillText(label, 30, 50);

			ctx.fillStyle = '#38bdf8';
			ctx.font = '600 19px monospace';
			ctx.fillText(sub, 30, 84);

			const tex = new THREE.CanvasTexture(c);
			tex.colorSpace = THREE.SRGBColorSpace;
			const mat = new THREE.MeshBasicMaterial({ map: tex, side: THREE.DoubleSide });
			const mesh = new THREE.Mesh(new THREE.PlaneGeometry(3.1, 0.68), mat);
			mesh.position.set(pos[0], pos[1], pos[2]);
			this.rootGroup.add(mesh);
		};

		makeSign('ПРОЛЁТ А · ЧПУ 5-AXIS', 'SIEMENS / MAZAK / FANUC · OPC-UA', [-2.6, 3.85, -3.4]);
		makeSign('ПРОЛЁТ Б · СВАРКА KUKA', 'LASER & ARC ROBOTIC CELLS', [5.8, 3.85, -2.4]);
		makeSign('ЛАБОРАТОРИЯ ОТК ZEISS', '3D КИМ · КОНТРОЛЬ Cpk >= 1.67', [1.8, 3.65, 3.8]);
		makeSign('ВЫСОТНЫЙ СКЛАД WMS', 'AS/RS KARDEX · ДОК ОТГРУЗКИ №1', [11.2, 5.55, -1.2]);
	}

	private buildLogisticsDockAndSemiTruck(): void {
		const dockGroup = new THREE.Group();
		dockGroup.position.set(14.5, 0, 5.2);

		const portalMat = new THREE.MeshStandardMaterial({
			color: 0x1e2530,
			roughness: 0.45,
			metalness: 0.75
		});
		const bumperYellow = new THREE.MeshStandardMaterial({
			color: 0xeab308,
			roughness: 0.5
		});

		// Sectional dock shelter frame
		const archTop = new THREE.Mesh(new THREE.BoxGeometry(0.9, 0.6, 3.4), portalMat);
		archTop.position.set(0, 3.5, 0);
		const archL = new THREE.Mesh(new THREE.BoxGeometry(0.9, 3.5, 0.35), portalMat);
		archL.position.set(0, 1.75, -1.55);
		const archR = new THREE.Mesh(new THREE.BoxGeometry(0.9, 3.5, 0.35), portalMat);
		archR.position.set(0, 1.75, 1.55);
		dockGroup.add(archTop, archL, archR);
		this.trackMesh(archTop);

		// Wheel guide rails on tarmac
		for (const gz of [-1.35, 1.35]) {
			const guide = new THREE.Mesh(new THREE.BoxGeometry(3.8, 0.14, 0.12), bumperYellow);
			guide.position.set(2.4, 0.08, gz);
			dockGroup.add(guide);
		}
		this.rootGroup.add(dockGroup);

		// Industrial Metallic Euro Semi-Truck (Graphite Cab + Brushed Steel Trailer)
		const cabGraphite = new THREE.MeshStandardMaterial({
			color: 0x27303f,
			roughness: 0.28,
			metalness: 0.78
		});
		const trailerAlum = new THREE.MeshStandardMaterial({
			color: 0xdbe2ea,
			roughness: 0.32,
			metalness: 0.68
		});
		const tireRubber = new THREE.MeshStandardMaterial({
			color: 0x111317,
			roughness: 0.85
		});
		const brandStripe = new THREE.MeshStandardMaterial({
			color: 0xff3b00,
			roughness: 0.35
		});
		const headlightMat = new THREE.MeshBasicMaterial({ color: 0xfef08a });

		// Trailer cargo box (backed toward dock at -X)
		const trailer = new THREE.Mesh(new THREE.BoxGeometry(5.6, 2.35, 2.15), trailerAlum);
		trailer.position.set(0, 1.65, 0);
		trailer.castShadow = true;
		this.dockTruck.add(trailer);
		this.trackMesh(trailer);

		const stripe = new THREE.Mesh(new THREE.BoxGeometry(5.64, 0.18, 2.18), brandStripe);
		stripe.position.set(0, 1.85, 0);
		this.dockTruck.add(stripe);

		// Tractor Cab (+X facing outward)
		const cab = new THREE.Mesh(new THREE.BoxGeometry(1.85, 2.15, 2.08), cabGraphite);
		cab.position.set(3.95, 1.48, 0);
		cab.castShadow = true;
		this.dockTruck.add(cab);
		this.trackMesh(cab);

		const windshield = new THREE.Mesh(
			new THREE.BoxGeometry(0.08, 0.72, 1.85),
			new THREE.MeshStandardMaterial({ color: 0x38bdf8, roughness: 0.1, metalness: 0.85 })
		);
		windshield.position.set(4.88, 1.92, 0);
		this.dockTruck.add(windshield);

		for (const hz of [-0.72, 0.72]) {
			const lamp = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.16, 0.28), headlightMat);
			lamp.position.set(4.89, 0.82, hz);
			this.dockTruck.add(lamp);
		}

		const wheelGeo = new THREE.CylinderGeometry(0.42, 0.42, 0.28, 18);
		for (const wx of [-1.9, -0.9, 2.5, 4.1]) {
			for (const wz of [-1.02, 1.02]) {
				const wheel = new THREE.Mesh(wheelGeo, tireRubber);
				wheel.rotation.x = Math.PI / 2;
				wheel.position.set(wx, 0.42, wz);
				wheel.castShadow = true;
				this.dockTruck.add(wheel);
			}
		}

		this.dockTruck.position.set(18.2, 0, 5.2);
		this.rootGroup.add(this.dockTruck);
	}

	private buildMezzanineControlRoom(): void {
		const group = new THREE.Group();
		group.position.set(-11.8, 0, -6.6);

		const steel = new THREE.MeshStandardMaterial({
			color: 0x1e2530,
			roughness: 0.42,
			metalness: 0.82
		});
		const glass = new THREE.MeshStandardMaterial({
			color: 0x38bdf8,
			roughness: 0.12,
			metalness: 0.65,
			transparent: true,
			opacity: 0.34
		});
		const screenGlow = new THREE.MeshBasicMaterial({ color: 0x0ea5e9 });

		for (const [px, pz] of [
			[-1.6, -1.5],
			[1.6, -1.5],
			[-1.6, 1.5],
			[1.6, 1.5]
		]) {
			const p = new THREE.Mesh(new THREE.BoxGeometry(0.22, 3.2, 0.22), steel);
			p.position.set(px, 1.6, pz);
			group.add(p);
			this.trackMesh(p);
		}

		const deck = new THREE.Mesh(new THREE.BoxGeometry(3.8, 0.24, 3.6), steel);
		deck.position.y = 3.2;
		group.add(deck);
		this.trackMesh(deck);

		const cabinRoof = new THREE.Mesh(new THREE.BoxGeometry(3.8, 0.18, 3.6), steel);
		cabinRoof.position.y = 5.3;
		group.add(cabinRoof);
		this.trackMesh(cabinRoof);

		const frontWindow = new THREE.Mesh(new THREE.BoxGeometry(3.5, 1.85, 0.06), glass);
		frontWindow.position.set(0, 4.25, 1.75);
		group.add(frontWindow);

		const sideWindow = new THREE.Mesh(new THREE.BoxGeometry(0.06, 1.85, 3.4), glass);
		sideWindow.position.set(1.85, 4.25, 0);
		group.add(sideWindow);

		for (let s = -1; s <= 1; s++) {
			const mon = new THREE.Mesh(new THREE.BoxGeometry(0.85, 0.52, 0.05), screenGlow);
			mon.position.set(s * 0.96, 4.35, -1.55);
			group.add(mon);
		}

		this.rootGroup.add(group);
	}

	private createMachineRigShell(
		id: string,
		pos: [number, number, number],
		hitSize: [number, number, number],
		withWeldLight = false
	): MachineRig {
		const root = new THREE.Group();
		root.position.set(pos[0], pos[1], pos[2]);

		const padMat = new THREE.MeshStandardMaterial({
			color: 0x1e242d,
			roughness: 0.55,
			metalness: 0.35
		});
		const pad = new THREE.Mesh(new THREE.BoxGeometry(hitSize[0], 0.08, hitSize[2]), padMat);
		pad.position.y = 0.04;
		pad.receiveShadow = true;
		root.add(pad);
		this.trackMesh(pad);

		const floorRingMat = new THREE.MeshBasicMaterial({
			color: 0x10b981,
			transparent: true,
			opacity: 0.42,
			side: THREE.DoubleSide
		});
		const ring = new THREE.Mesh(
			new THREE.RingGeometry(
				Math.max(hitSize[0], hitSize[2]) * 0.48,
				Math.max(hitSize[0], hitSize[2]) * 0.53,
				4
			),
			floorRingMat
		);
		ring.rotation.x = -Math.PI / 2;
		ring.rotation.z = Math.PI / 4;
		ring.position.y = 0.02;
		root.add(ring);

		const mastGroup = new THREE.Group();
		mastGroup.position.set(hitSize[0] * 0.42, hitSize[1] - 0.1, hitSize[2] * 0.42);

		const pole = new THREE.Mesh(
			new THREE.CylinderGeometry(0.025, 0.025, 0.75, 8),
			new THREE.MeshStandardMaterial({ color: 0x64748b, metalness: 0.85, roughness: 0.3 })
		);
		pole.position.y = 0.35;
		mastGroup.add(pole);

		const redLamp = new THREE.MeshStandardMaterial({
			color: 0x450a0a,
			emissive: 0xef4444,
			emissiveIntensity: 0.05,
			roughness: 0.2
		});
		const amberLamp = new THREE.MeshStandardMaterial({
			color: 0x451a03,
			emissive: 0xf59e0b,
			emissiveIntensity: 0.05,
			roughness: 0.2
		});
		const greenLamp = new THREE.MeshStandardMaterial({
			color: 0x064e3b,
			emissive: 0x10b981,
			emissiveIntensity: 1.8,
			roughness: 0.2
		});

		const lampGeo = new THREE.CylinderGeometry(0.065, 0.065, 0.13, 14);
		const mRed = new THREE.Mesh(lampGeo, redLamp);
		mRed.position.y = 0.92;
		const mAmb = new THREE.Mesh(lampGeo, amberLamp);
		mAmb.position.y = 0.78;
		const mGrn = new THREE.Mesh(lampGeo, greenLamp);
		mGrn.position.y = 0.64;
		mastGroup.add(mRed, mAmb, mGrn);
		root.add(mastGroup);

		const hmiPedestal = new THREE.Mesh(
			new THREE.CylinderGeometry(0.04, 0.05, 1.25, 10),
			new THREE.MeshStandardMaterial({ color: 0x334155, metalness: 0.8, roughness: 0.35 })
		);
		hmiPedestal.position.set(hitSize[0] * 0.48, 0.62, hitSize[2] * 0.52);
		root.add(hmiPedestal);

		const hmiScreen = new THREE.Mesh(
			new THREE.BoxGeometry(0.42, 0.3, 0.04),
			new THREE.MeshStandardMaterial({
				color: 0x0f172a,
				emissive: 0x0284c7,
				emissiveIntensity: 0.9,
				roughness: 0.2
			})
		);
		hmiScreen.position.set(hitSize[0] * 0.48, 1.28, hitSize[2] * 0.52);
		hmiScreen.rotation.x = -0.25;
		root.add(hmiScreen);

		const hitBox = new THREE.Mesh(
			new THREE.BoxGeometry(hitSize[0] * 1.08, hitSize[1] * 1.18, hitSize[2] * 1.08),
			new THREE.MeshBasicMaterial({ visible: false })
		);
		hitBox.position.y = hitSize[1] * 0.55;
		hitBox.userData = { machineId: id };
		root.add(hitBox);

		let weldLight: THREE.PointLight | undefined;
		if (withWeldLight) {
			weldLight = new THREE.PointLight(0x38bdf8, 0, 5.5, 2.0);
			weldLight.position.set(0, 1.35, 0);
			root.add(weldLight);
		}

		this.rootGroup.add(root);

		const rig: MachineRig = {
			id,
			position: new THREE.Vector3(pos[0], hitSize[1] + 0.65, pos[2]),
			root,
			hitBox,
			redLamp,
			amberLamp,
			greenLamp,
			floorRingMat,
			weldLight,
			status: 'RUNNING',
			loadPct: 72,
			tempC: 44
		};
		this.machineRigs.set(id, rig);
		return rig;
	}

	private buildMachineWorkcells(): void {
		const enclosureDark = new THREE.MeshStandardMaterial({
			color: 0x1f2630,
			roughness: 0.34,
			metalness: 0.75
		});
		const brushedAlum = new THREE.MeshStandardMaterial({
			color: 0x94a3b8,
			roughness: 0.28,
			metalness: 0.85
		});
		const safetyAccent = new THREE.MeshStandardMaterial({
			color: 0xff3b00,
			roughness: 0.35,
			metalness: 0.35
		});
		const workWindow = new THREE.MeshStandardMaterial({
			color: 0xbae6fd,
			emissive: 0x0ea5e9,
			emissiveIntensity: 0.35,
			roughness: 0.1,
			metalness: 0.5,
			transparent: true,
			opacity: 0.65
		});

		const cncSpecs: { id: string; pos: [number, number, number] }[] = [
			{ id: 'CNC-01', pos: [-6.8, 0, -3.4] },
			{ id: 'CNC-02', pos: [-2.6, 0, -3.4] },
			{ id: 'CNC-03', pos: [1.6, 0, -3.4] },
			{ id: 'TURN-01', pos: [-6.8, 0, 3.8] },
			{ id: 'TURN-02', pos: [-2.6, 0, 3.8] }
		];

		for (const spec of cncSpecs) {
			const rig = this.createMachineRigShell(spec.id, spec.pos, [2.7, 2.3, 2.3]);

			const cabinet = new THREE.Mesh(new THREE.BoxGeometry(2.35, 2.05, 1.85), enclosureDark);
			cabinet.position.y = 1.08;
			cabinet.castShadow = true;
			cabinet.receiveShadow = true;
			rig.root.add(cabinet);
			this.trackMesh(cabinet);

			const doorPanel = new THREE.Mesh(new THREE.BoxGeometry(1.15, 1.65, 0.08), brushedAlum);
			doorPanel.position.set(-0.25, 1.12, 0.94);
			rig.root.add(doorPanel);
			this.trackMesh(doorPanel);

			const visor = new THREE.Mesh(new THREE.BoxGeometry(0.88, 0.82, 0.05), workWindow);
			visor.position.set(-0.25, 1.32, 0.99);
			rig.root.add(visor);

			const stripe = new THREE.Mesh(new THREE.BoxGeometry(2.38, 0.08, 1.88), safetyAccent);
			stripe.position.y = 2.08;
			rig.root.add(stripe);
		}

		// Laser & Stamping Bays (LASER-01 with live Fiber-Laser cutting table & plasma glow!)
		const laserRig = this.createMachineRigShell('LASER-01', [-9.8, 0, 0.2], [3.1, 2.3, 4.4]);
		const laserBody = new THREE.Mesh(new THREE.BoxGeometry(2.6, 1.15, 3.8), enclosureDark);
		laserBody.position.y = 0.62;
		laserBody.castShadow = true;
		laserRig.root.add(laserBody);
		this.trackMesh(laserBody);

		const sheetMetal = new THREE.Mesh(new THREE.BoxGeometry(1.9, 0.04, 3.1), brushedAlum);
		sheetMetal.position.y = 1.22;
		laserRig.root.add(sheetMetal);

		const laserGantry = new THREE.Mesh(new THREE.BoxGeometry(2.7, 0.22, 0.32), safetyAccent);
		laserGantry.position.set(0, 1.68, 0);

		const laserBeam = new THREE.Mesh(
			new THREE.CylinderGeometry(0.02, 0.04, 0.45, 8),
			new THREE.MeshBasicMaterial({ color: 0xffedd5 })
		);
		laserBeam.position.y = 1.44;
		this.laserNozzle.add(laserBeam);
		this.laserPointLight = new THREE.PointLight(0xff5500, 3.2, 4.0);
		this.laserPointLight.position.set(0, 1.3, 0);
		this.laserNozzle.add(this.laserPointLight);

		laserRig.root.add(laserGantry, this.laserNozzle);
		laserRig.movingPart = laserGantry;

		const pressRig = this.createMachineRigShell('PRESS-01', [5.6, 0, 3.8], [2.9, 2.8, 2.4]);
		const pressFrame = new THREE.Mesh(new THREE.BoxGeometry(2.3, 2.65, 1.9), enclosureDark);
		pressFrame.position.y = 1.36;
		pressFrame.castShadow = true;
		pressRig.root.add(pressFrame);
		this.trackMesh(pressFrame);

		const pressRam = new THREE.Mesh(new THREE.BoxGeometry(1.4, 0.45, 1.3), safetyAccent);
		pressRam.position.set(0, 1.65, 0.15);
		pressRig.root.add(pressRam);
		pressRig.movingPart = pressRam;

		for (const [wId, wx] of [
			['WELD-01', 4.6],
			['WELD-02', 7.4]
		] as const) {
			const wRig = this.createMachineRigShell(wId, [wx, 0, -2.4], [2.5, 2.4, 2.5], true);
			const pedestal = new THREE.Mesh(
				new THREE.CylinderGeometry(0.38, 0.46, 0.55, 16),
				enclosureDark
			);
			pedestal.position.y = 0.3;
			wRig.root.add(pedestal);
			this.trackMesh(pedestal);

			const jig = new THREE.Mesh(new THREE.BoxGeometry(0.95, 0.72, 0.75), brushedAlum);
			jig.position.set(0, 0.4, 0.72);
			wRig.root.add(jig);
			this.trackMesh(jig);
		}

		// Roller Conveyor
		const convGroup = new THREE.Group();
		convGroup.position.set(-0.8, 0, 0.15);
		const railMat = new THREE.MeshStandardMaterial({
			color: 0x334155,
			metalness: 0.85,
			roughness: 0.32
		});
		for (const rz of [-0.32, 0.32]) {
			const rail = new THREE.Mesh(new THREE.BoxGeometry(9.6, 0.12, 0.08), railMat);
			rail.position.set(0, 0.68, rz);
			convGroup.add(rail);
			this.trackMesh(rail);
		}
		for (let rx = -4.6; rx <= 4.6; rx += 0.4) {
			const roller = new THREE.Mesh(
				new THREE.CylinderGeometry(0.045, 0.045, 0.58, 10),
				brushedAlum
			);
			roller.rotation.x = Math.PI / 2;
			roller.position.set(rx, 0.68, 0);
			convGroup.add(roller);
		}
		for (let lx = -4.4; lx <= 4.4; lx += 2.2) {
			const leg = new THREE.Mesh(new THREE.BoxGeometry(0.1, 0.68, 0.64), enclosureDark);
			leg.position.set(lx, 0.34, 0);
			convGroup.add(leg);
		}

		const palletMat = new THREE.MeshStandardMaterial({
			color: 0xe2e8f0,
			metalness: 0.9,
			roughness: 0.22
		});
		for (let p = 0; p < 5; p++) {
			const part = new THREE.Mesh(new THREE.CylinderGeometry(0.18, 0.22, 0.26, 16), palletMat);
			part.position.set(-4.5 + p * 2.1, 0.86, 0);
			part.castShadow = true;
			convGroup.add(part);
			this.conveyorWorkpieces.push({ mesh: part, offset: p / 5 });
		}
		this.rootGroup.add(convGroup);
	}

	private buildHighBayASRS(): void {
		const rig = this.createMachineRigShell('ASRS-01', [11.2, 0, -1.2], [3.6, 5.2, 9.6]);

		const uprightMat = new THREE.MeshStandardMaterial({
			color: 0x1d4ed8,
			roughness: 0.4,
			metalness: 0.72
		});
		const beamOrange = new THREE.MeshStandardMaterial({
			color: 0xea580c,
			roughness: 0.38,
			metalness: 0.5
		});
		const crateMat = new THREE.MeshStandardMaterial({
			color: 0x475569,
			roughness: 0.48,
			metalness: 0.62
		});

		for (const rx of [-1.25, 1.25]) {
			for (let z = -4.2; z <= 4.2; z += 1.4) {
				const postF = new THREE.Mesh(new THREE.BoxGeometry(0.09, 4.8, 0.09), uprightMat);
				postF.position.set(rx - 0.38, 2.4, z);
				const postB = new THREE.Mesh(new THREE.BoxGeometry(0.09, 4.8, 0.09), uprightMat);
				postB.position.set(rx + 0.38, 2.4, z);
				rig.root.add(postF, postB);
				this.trackMesh(postF);
				this.trackMesh(postB);
			}

			for (let lvl = 1; lvl <= 4; lvl++) {
				const y = lvl * 1.1;
				const shelf = new THREE.Mesh(new THREE.BoxGeometry(0.82, 0.08, 8.5), beamOrange);
				shelf.position.set(rx, y, 0);
				rig.root.add(shelf);
				this.trackMesh(shelf);

				for (let b = -3.5; b <= 3.5; b += 1.4) {
					if ((lvl + Math.abs(Math.round(b))) % 4 === 0) continue;
					const tote = new THREE.Mesh(new THREE.BoxGeometry(0.66, 0.56, 0.88), crateMat);
					tote.position.set(rx, y + 0.32, b);
					tote.castShadow = true;
					rig.root.add(tote);
					this.trackMesh(tote);
				}
			}
		}

		const mast = new THREE.Mesh(
			new THREE.BoxGeometry(0.22, 4.9, 0.28),
			new THREE.MeshStandardMaterial({ color: 0xf59e0b, metalness: 0.7, roughness: 0.3 })
		);
		mast.position.y = 2.45;
		this.stackerCarriage.add(mast);
		this.trackMesh(mast);
		rig.root.add(this.stackerCarriage);
	}

	private buildCleanroomCMM(): void {
		const rig = this.createMachineRigShell('CMM-01', [1.8, 0, 3.8], [2.9, 2.5, 2.5]);

		const frameMat = new THREE.MeshStandardMaterial({
			color: 0xe2e8f0,
			roughness: 0.28,
			metalness: 0.55
		});
		const graniteMat = new THREE.MeshStandardMaterial({
			color: 0x111827,
			roughness: 0.15,
			metalness: 0.4
		});
		const glassMat = new THREE.MeshStandardMaterial({
			color: 0x38bdf8,
			roughness: 0.1,
			metalness: 0.4,
			transparent: true,
			opacity: 0.24
		});

		const boothWalls = new THREE.Mesh(new THREE.BoxGeometry(2.5, 2.25, 2.1), glassMat);
		boothWalls.position.y = 1.15;
		rig.root.add(boothWalls);

		const roofCap = new THREE.Mesh(new THREE.BoxGeometry(2.58, 0.12, 2.18), frameMat);
		roofCap.position.y = 2.3;
		rig.root.add(roofCap);
		this.trackMesh(roofCap);

		const table = new THREE.Mesh(new THREE.BoxGeometry(1.5, 0.85, 1.3), graniteMat);
		table.position.y = 0.46;
		table.castShadow = true;
		rig.root.add(table);
		this.trackMesh(table);

		const legL = new THREE.Mesh(new THREE.BoxGeometry(0.09, 0.85, 0.12), frameMat);
		legL.position.set(-0.62, 1.3, 0);
		const legR = new THREE.Mesh(new THREE.BoxGeometry(0.09, 0.85, 0.12), frameMat);
		legR.position.set(0.62, 1.3, 0);
		const cross = new THREE.Mesh(new THREE.BoxGeometry(1.34, 0.12, 0.14), frameMat);
		cross.position.set(0, 1.68, 0);
		const quill = new THREE.Mesh(new THREE.CylinderGeometry(0.03, 0.02, 0.58, 12), graniteMat);
		quill.position.set(0, 1.42, 0);
		this.cmmBridge.add(legL, legR, cross, quill);
		rig.root.add(this.cmmBridge);
	}

	private buildAGVFleet(): void {
		const chassisMat = new THREE.MeshStandardMaterial({
			color: 0xf97316,
			roughness: 0.32,
			metalness: 0.45
		});
		const deckMat = new THREE.MeshStandardMaterial({
			color: 0x1e293b,
			roughness: 0.5,
			metalness: 0.75
		});
		const lidarGlow = new THREE.MeshBasicMaterial({
			color: 0x38bdf8,
			transparent: true,
			opacity: 0.25,
			side: THREE.DoubleSide
		});

		const loopA = new THREE.CatmullRomCurve3(
			[
				new THREE.Vector3(-10.5, 0.06, -1.3),
				new THREE.Vector3(-2.0, 0.06, -1.3),
				new THREE.Vector3(8.5, 0.06, -1.3),
				new THREE.Vector3(8.5, 0.06, 1.6),
				new THREE.Vector3(-2.0, 0.06, 1.6),
				new THREE.Vector3(-10.5, 0.06, 1.6)
			],
			true
		);

		const loopB = new THREE.CatmullRomCurve3(
			[
				new THREE.Vector3(-8.5, 0.06, 6.2),
				new THREE.Vector3(3.5, 0.06, 6.2),
				new THREE.Vector3(12.2, 0.06, 5.4),
				new THREE.Vector3(9.0, 0.06, 1.8),
				new THREE.Vector3(-8.5, 0.06, 1.8)
			],
			true
		);

		for (const cfg of [
			{ curve: loopA, start: 0.08 },
			{ curve: loopA, start: 0.56 },
			{ curve: loopB, start: 0.25 },
			{ curve: loopB, start: 0.75 }
		]) {
			const g = new THREE.Group();
			const body = new THREE.Mesh(new THREE.BoxGeometry(1.15, 0.26, 0.76), chassisMat);
			body.position.y = 0.16;
			body.castShadow = true;
			g.add(body);
			this.trackMesh(body);

			const topDeck = new THREE.Mesh(new THREE.BoxGeometry(0.95, 0.08, 0.68), deckMat);
			topDeck.position.y = 0.32;
			g.add(topDeck);

			const cargo = new THREE.Mesh(
				new THREE.BoxGeometry(0.68, 0.38, 0.54),
				new THREE.MeshStandardMaterial({ color: 0x94a3b8, metalness: 0.7, roughness: 0.35 })
			);
			cargo.position.y = 0.55;
			cargo.castShadow = true;
			g.add(cargo);

			const fan = new THREE.Mesh(
				new THREE.RingGeometry(0.15, 0.85, 16, 1, -Math.PI / 3, (Math.PI * 2) / 3),
				lidarGlow
			);
			fan.rotation.x = -Math.PI / 2;
			fan.position.set(0.55, 0.02, 0);
			g.add(fan);

			const beaconMat = new THREE.MeshStandardMaterial({
				color: 0xf59e0b,
				emissive: 0xf59e0b,
				emissiveIntensity: 1.5
			});
			const beacon = new THREE.Mesh(new THREE.CylinderGeometry(0.04, 0.04, 0.1, 8), beaconMat);
			beacon.position.set(-0.42, 0.38, 0);
			g.add(beacon);

			this.rootGroup.add(g);
			this.agvRigs.push({ group: g, curve: cfg.curve, progress: cfg.start, beaconMat });
		}
	}

	private buildWeldingSparkSystem(): void {
		const count = 64;
		const positions = new Float32Array(count * 3);
		this.sparkVelocities = new Float32Array(count * 3);

		for (let i = 0; i < count; i++) {
			this.resetSpark(positions, i);
		}

		const geo = new THREE.BufferGeometry();
		geo.setAttribute('position', new THREE.BufferAttribute(positions, 3));

		const mat = new THREE.PointsMaterial({
			color: 0xfbbf24,
			size: 0.11,
			transparent: true,
			opacity: 0.92,
			blending: THREE.AdditiveBlending
		});

		this.sparkSystem = new THREE.Points(geo, mat);
		this.rootGroup.add(this.sparkSystem);
	}

	private resetSpark(arr: Float32Array, idx: number): void {
		const cellX = idx % 2 === 0 ? 4.6 : 7.4;
		arr[idx * 3] = cellX + (Math.random() - 0.5) * 0.15;
		arr[idx * 3 + 1] = 1.05 + Math.random() * 0.2;
		arr[idx * 3 + 2] = -1.75 + (Math.random() - 0.5) * 0.15;

		this.sparkVelocities[idx * 3] = (Math.random() - 0.5) * 2.4;
		this.sparkVelocities[idx * 3 + 1] = 1.2 + Math.random() * 2.2;
		this.sparkVelocities[idx * 3 + 2] = (Math.random() - 0.5) * 2.4;
	}

	private async loadRealGLBModels(): Promise<void> {
		const loader = new GLTFLoader();
		const loadModel = (url: string) =>
			new Promise<{ scene: THREE.Group; animations: THREE.AnimationClip[] } | null>((resolve) => {
				loader.load(
					url,
					(gltf) => resolve({ scene: gltf.scene, animations: gltf.animations ?? [] }),
					undefined,
					() => resolve(null)
				);
			});

		const normalizeToHeight = (obj: THREE.Object3D, targetHeight: number): THREE.Group => {
			const wrapper = new THREE.Group();
			obj.updateMatrixWorld(true);
			const box = new THREE.Box3().setFromObject(obj);
			const size = new THREE.Vector3();
			box.getSize(size);

			const maxDim = Math.max(size.y, 0.001);
			obj.scale.multiplyScalar(targetHeight / maxDim);

			obj.updateMatrixWorld(true);
			const boxAfter = new THREE.Box3().setFromObject(obj);
			const centerAfter = new THREE.Vector3();
			boxAfter.getCenter(centerAfter);

			obj.position.x -= centerAfter.x;
			obj.position.z -= centerAfter.z;
			obj.position.y -= boxAfter.min.y;

			obj.traverse((ch) => {
				if (ch instanceof THREE.Mesh) {
					ch.castShadow = true;
					ch.receiveShadow = true;
					this.trackMesh(ch);
				}
			});

			wrapper.add(obj);
			return wrapper;
		};

		const cncGltf = await loadModel('/models/cnc.glb');
		if (cncGltf && !this.isDisposed) {
			this.loadedGlbCount++;
			for (const id of ['CNC-01', 'CNC-02', 'CNC-03', 'TURN-01', 'TURN-02']) {
				const rig = this.machineRigs.get(id);
				if (!rig) continue;
				const fitted = normalizeToHeight(cncGltf.scene.clone(true), 2.15);
				fitted.position.set(0, 0.08, 0);
				if (id.startsWith('TURN')) fitted.rotation.y = Math.PI;
				rig.root.add(fitted);
			}
		}

		const kukaGltf = await loadModel('/models/kuka.glb');
		if (kukaGltf && !this.isDisposed) {
			this.loadedGlbCount++;
			for (const id of ['WELD-01', 'WELD-02']) {
				const rig = this.machineRigs.get(id);
				if (!rig) continue;
				const fitted = normalizeToHeight(kukaGltf.scene.clone(true), 1.95);
				fitted.position.set(0, 0.55, -0.15);
				rig.root.add(fitted);
				rig.movingPart = fitted;
			}
		}

		const convGltf = await loadModel('/models/conveyer.glb');
		if (convGltf && !this.isDisposed) {
			this.loadedGlbCount++;
			const pressRig = this.machineRigs.get('PRESS-01');
			if (pressRig) {
				const fitted = normalizeToHeight(convGltf.scene, 2.25);
				fitted.position.set(-2.3, 0.08, -0.2);
				pressRig.root.add(fitted);
				if (convGltf.animations.length > 0) {
					const mixer = new THREE.AnimationMixer(convGltf.scene);
					for (const clip of convGltf.animations) mixer.clipAction(clip).play();
					this.mixers.push(mixer);
				}
			}
		}

		const cellGltf = await loadModel('/models/factory_cell.glb');
		if (cellGltf && !this.isDisposed) {
			this.loadedGlbCount++;
			const fitted = normalizeToHeight(cellGltf.scene, 2.65);
			fitted.position.set(6.0, 0.06, -5.8);
			this.rootGroup.add(fitted);
			if (cellGltf.animations.length > 0) {
				const mixer = new THREE.AnimationMixer(cellGltf.scene);
				for (const clip of cellGltf.animations) mixer.clipAction(clip).play();
				this.mixers.push(mixer);
			}
		}

		this.emitTelemetry();
	}

	private trackMesh(mesh: THREE.Mesh): void {
		if (!this.defaultMaterials.has(mesh)) {
			this.defaultMaterials.set(mesh, mesh.material);
		}
	}

	public syncFromPlant(machines: Machine[], _agvs: AGVUnit[]): void {
		for (const m of machines) {
			const rig = this.machineRigs.get(m.id);
			if (!rig) continue;

			rig.status = m.status;
			rig.loadPct = m.spindleLoadPct;
			rig.tempC = m.temperatureC;

			const isHovered = this.hoveredMachineId === m.id;
			if (m.status === 'FAULT') {
				rig.redLamp.emissiveIntensity = 3.2;
				rig.amberLamp.emissiveIntensity = 0.05;
				rig.greenLamp.emissiveIntensity = 0.05;
				rig.floorRingMat.color.setHex(0xef4444);
				rig.floorRingMat.opacity = 0.9;
			} else if (m.status === 'SETUP' || m.status === 'MAINTENANCE') {
				rig.redLamp.emissiveIntensity = 0.05;
				rig.amberLamp.emissiveIntensity = 2.4;
				rig.greenLamp.emissiveIntensity = 0.05;
				rig.floorRingMat.color.setHex(isHovered ? 0x38bdf8 : 0xf59e0b);
				rig.floorRingMat.opacity = isHovered ? 0.9 : 0.65;
			} else {
				rig.redLamp.emissiveIntensity = 0.05;
				rig.amberLamp.emissiveIntensity = 0.05;
				rig.greenLamp.emissiveIntensity = 2.1;
				rig.floorRingMat.color.setHex(isHovered ? 0x38bdf8 : 0x10b981);
				rig.floorRingMat.opacity = isHovered ? 0.9 : 0.42;
			}
		}

		if (this.shaderMode === 'heatmap') {
			this.applyShaderMode('heatmap');
		}
	}

	public applyShaderMode(mode: ViewShaderMode): void {
		this.shaderMode = mode;
		if (mode === 'wireframe') {
			for (const [mesh] of this.defaultMaterials) {
				mesh.material = this.wireframeMat;
			}
		} else if (mode === 'pbr') {
			for (const [mesh, orig] of this.defaultMaterials) {
				mesh.material = orig;
			}
		} else if (mode === 'heatmap') {
			for (const [mesh, orig] of this.defaultMaterials) {
				mesh.material = orig;
			}
			for (const [, rig] of this.machineRigs) {
				const norm = Math.min(1, Math.max(0, rig.loadPct / 100));
				const col = new THREE.Color();
				if (rig.status === 'FAULT') {
					col.setHex(0xef4444);
				} else {
					col.setHSL((1 - norm) * 0.36, 0.92, 0.48);
				}
				const heatMat = new THREE.MeshStandardMaterial({
					color: col,
					emissive: col,
					emissiveIntensity: 0.45,
					roughness: 0.35,
					metalness: 0.4
				});
				rig.root.traverse((ch) => {
					if (ch instanceof THREE.Mesh && this.defaultMaterials.has(ch)) {
						ch.material = heatMat;
					}
				});
			}
		}
		this.emitTelemetry();
	}

	public setRoofCutaway(cutaway: boolean): void {
		this.isRoofCutaway = cutaway;
		this.roofTargetY = cutaway ? 5.5 : 0.0;
	}

	public flyToPreset(preset: CameraPreset): void {
		this.camAnim = {
			active: true,
			fromPos: this.camera.position.clone(),
			toPos: new THREE.Vector3(...preset.camPos),
			fromTarget: this.controls.target.clone(),
			toTarget: new THREE.Vector3(...preset.target),
			t: 0
		};
		if (preset.machineId && this.onMachineSelect) {
			this.onMachineSelect(preset.machineId);
		}
	}

	public focusMachine(machineId: string): void {
		const rig = this.machineRigs.get(machineId);
		if (!rig) return;
		const worldPos = rig.root.position.clone();
		this.camAnim = {
			active: true,
			fromPos: this.camera.position.clone(),
			toPos: new THREE.Vector3(worldPos.x + 5.8, 4.8, worldPos.z + 6.4),
			fromTarget: this.controls.target.clone(),
			toTarget: new THREE.Vector3(worldPos.x, 1.3, worldPos.z),
			t: 0
		};
	}

	public zoomStep(delta: number): void {
		const dir = new THREE.Vector3()
			.subVectors(this.camera.position, this.controls.target)
			.normalize();
		const dist = Math.max(
			6.0,
			Math.min(42.0, this.camera.position.distanceTo(this.controls.target) + delta)
		);
		this.camera.position.copy(this.controls.target).addScaledVector(dir, dist);
		this.controls.update();
	}

	private handlePointerDown = (ev: PointerEvent): void => {
		this.pointerDownPos = { x: ev.clientX, y: ev.clientY };
		this.camAnim.active = false;
	};

	private handlePointerMove = (ev: PointerEvent): void => {
		const rect = this.canvas.getBoundingClientRect();
		if (!rect.width || !rect.height) return;
		const ndc = new THREE.Vector2(
			((ev.clientX - rect.left) / rect.width) * 2 - 1,
			-((ev.clientY - rect.top) / rect.height) * 2 + 1
		);
		this.raycaster.setFromCamera(ndc, this.camera);
		const hitBoxes: THREE.Object3D[] = [];
		for (const [, rig] of this.machineRigs) hitBoxes.push(rig.hitBox);

		const hits = this.raycaster.intersectObjects(hitBoxes, false);
		const nextHover = hits.length > 0 ? (hits[0].object.userData?.machineId as string) : null;
		if (nextHover !== this.hoveredMachineId) {
			this.hoveredMachineId = nextHover;
			this.canvas.style.cursor = nextHover ? 'pointer' : 'grab';
		}
	};

	private handlePointerUp = (ev: PointerEvent): void => {
		const moved = Math.hypot(
			ev.clientX - this.pointerDownPos.x,
			ev.clientY - this.pointerDownPos.y
		);
		if (moved > 6) return;

		if (this.hoveredMachineId) {
			this.focusMachine(this.hoveredMachineId);
			this.onMachineSelect?.(this.hoveredMachineId);
		}
	};

	private animate = (): void => {
		if (this.isDisposed) return;
		this.reqId = requestAnimationFrame(this.animate);

		const delta = Math.min(this.clock.getDelta(), 0.08);
		const elapsed = this.clock.elapsedTime;

		if (this.isKinematicsActive) {
			for (const mixer of this.mixers) mixer.update(delta);

			// Bridge crane + load sway
			this.craneBridge.position.x = Math.sin(elapsed * 0.22) * 8.5;
			this.craneTrolley.position.z = Math.cos(elapsed * 0.36) * 5.6;
			this.craneLoadPendulum.rotation.z = Math.cos(elapsed * 0.22) * 0.05;
			this.craneLoadPendulum.rotation.x = Math.sin(elapsed * 0.36) * 0.04;

			// AS/RS stacker crane
			this.stackerCarriage.position.z = Math.sin(elapsed * 0.55) * 3.6;

			// ZEISS CMM scanning
			this.cmmBridge.position.z = Math.sin(elapsed * 1.4) * 0.42;

			// Logistics Euro semi-truck smooth docking & departure cycle
			const dockWave = Math.max(0, Math.sin(elapsed * 0.28 - 0.6));
			this.dockTruck.position.x = 18.0 + Math.pow(dockWave, 2.2) * 5.4;

			// Fiber laser head tracing contour
			const laserActive = this.machineRigs.get('LASER-01')?.status === 'RUNNING';
			this.laserNozzle.visible = laserActive;
			if (laserActive) {
				const lz = Math.sin(elapsed * 1.9) * 1.25;
				const lx = Math.cos(elapsed * 3.1) * 0.65;
				this.laserNozzle.position.set(lx, 0, lz);
				if (this.laserPointLight) {
					this.laserPointLight.intensity = 2.6 + Math.sin(elapsed * 28) * 1.1;
				}
			}

			for (const wp of this.conveyorWorkpieces) {
				wp.offset = (wp.offset + delta * 0.075) % 1;
				wp.mesh.position.x = -4.6 + wp.offset * 9.2;
			}

			for (const [id, rig] of this.machineRigs) {
				if (rig.status === 'FAULT') {
					rig.redLamp.emissiveIntensity = Math.sin(elapsed * 10) > 0 ? 3.8 : 0.4;
					if (rig.weldLight) rig.weldLight.intensity = 0;
					continue;
				}
				if (rig.movingPart && rig.status === 'RUNNING') {
					if (id.startsWith('WELD')) {
						rig.movingPart.rotation.y =
							Math.sin(elapsed * 1.8 + (id === 'WELD-02' ? 1.5 : 0)) * 0.45;
					} else if (id === 'LASER-01') {
						rig.movingPart.position.z = Math.sin(elapsed * 1.9) * 1.25;
					} else if (id === 'PRESS-01') {
						rig.movingPart.position.y = 1.45 + Math.abs(Math.sin(elapsed * 2.4)) * 0.45;
					}
				}
				if (rig.weldLight && rig.status === 'RUNNING') {
					const arc = Math.sin(elapsed * 23) * Math.cos(elapsed * 13);
					rig.weldLight.intensity = arc > 0.15 ? 4.5 : 0.2;
				}
			}

			for (const agv of this.agvRigs) {
				agv.progress = (agv.progress + delta * 0.045) % 1;
				const pt = agv.curve.getPointAt(agv.progress);
				const tan = agv.curve.getTangentAt(agv.progress);
				agv.group.position.copy(pt);
				agv.group.quaternion.setFromUnitVectors(new THREE.Vector3(1, 0, 0), tan);
			}

			if (this.sparkSystem) {
				const attr = this.sparkSystem.geometry.getAttribute('position') as THREE.BufferAttribute;
				const arr = attr.array as Float32Array;
				const weldActive =
					this.machineRigs.get('WELD-01')?.status === 'RUNNING' ||
					this.machineRigs.get('WELD-02')?.status === 'RUNNING';
				this.sparkSystem.visible = weldActive;
				if (weldActive) {
					for (let i = 0; i < arr.length / 3; i++) {
						arr[i * 3] += this.sparkVelocities[i * 3] * delta;
						arr[i * 3 + 1] += this.sparkVelocities[i * 3 + 1] * delta;
						arr[i * 3 + 2] += this.sparkVelocities[i * 3 + 2] * delta;
						this.sparkVelocities[i * 3 + 1] -= 6.5 * delta;
						if (arr[i * 3 + 1] <= 0.08) this.resetSpark(arr, i);
					}
					attr.needsUpdate = true;
				}
			}
		}

		this.roofGroup.position.y += (this.roofTargetY - this.roofGroup.position.y) * 0.1;
		this.roofGroup.visible = this.roofGroup.position.y < 4.9;

		if (this.camAnim.active) {
			this.camAnim.t = Math.min(1, this.camAnim.t + delta * 1.9);
			const ease = 1 - Math.pow(1 - this.camAnim.t, 3);
			this.camera.position.lerpVectors(this.camAnim.fromPos, this.camAnim.toPos, ease);
			this.controls.target.lerpVectors(this.camAnim.fromTarget, this.camAnim.toTarget, ease);
			this.controls.update();
			if (this.camAnim.t >= 1) this.camAnim.active = false;
		} else {
			this.controls.autoRotate = this.isAutoRotate;
			this.controls.autoRotateSpeed = 1.1;
			this.controls.update();
		}

		this.emitMachinePins();

		this.frameCount++;
		const now = performance.now();
		if (now - this.lastFpsTime >= 600) {
			this.currentFps = Math.round((this.frameCount * 1000) / (now - this.lastFpsTime));
			this.frameCount = 0;
			this.lastFpsTime = now;
			this.emitTelemetry();
		}

		this.renderer.render(this.scene, this.camera);
	};

	private emitMachinePins(): void {
		if (!this.onMachinePinsUpdate) return;
		const w = this.container.clientWidth;
		const h = this.container.clientHeight;
		if (!w || !h) return;

		const pins: { id: string; x: number; y: number; visible: boolean }[] = [];
		for (const [id, rig] of this.machineRigs) {
			const proj = rig.position.clone().project(this.camera);
			const behind = proj.z > 1;
			const x = (proj.x * 0.5 + 0.5) * w;
			const y = (-proj.y * 0.5 + 0.5) * h;
			const visible = !behind && x > 24 && x < w - 24 && y > 40 && y < h - 40;
			pins.push({ id, x, y, visible });
		}
		this.onMachinePinsUpdate(pins);
	}

	private emitTelemetry(): void {
		if (!this.onTelemetryUpdate) return;
		const az = Math.round(
			((Math.atan2(this.camera.position.z, this.camera.position.x) * 180) / Math.PI + 360) % 360
		);
		this.onTelemetryUpdate({
			camAzimuth: az,
			camElev: Number(this.camera.position.y.toFixed(1)),
			fps: this.currentFps,
			loadedGlbs: this.loadedGlbCount,
			mode: this.shaderMode
		});
	}

	private onResize = (): void => {
		const w = this.container.clientWidth;
		const h = this.container.clientHeight;
		if (!w || !h) return;
		this.camera.aspect = w / h;
		this.camera.updateProjectionMatrix();
		this.renderer.setSize(w, h);
	};

	public dispose(): void {
		this.isDisposed = true;
		if (this.reqId) cancelAnimationFrame(this.reqId);
		this.canvas.removeEventListener('pointerdown', this.handlePointerDown);
		this.canvas.removeEventListener('pointermove', this.handlePointerMove);
		this.canvas.removeEventListener('pointerup', this.handlePointerUp);
		window.removeEventListener('resize', this.onResize);
		this.controls.dispose();
		this.renderer.dispose();
	}
}
