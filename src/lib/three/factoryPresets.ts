export type ViewShaderMode = 'pbr' | 'heatmap' | 'wireframe';

export interface CameraPreset {
	id: string;
	num: string;
	title: string;
	subtitle: string;
	camPos: [number, number, number];
	target: [number, number, number];
	machineId?: string;
}

export const CAMERA_PRESETS: CameraPreset[] = [
	{
		id: 'overview',
		num: '00',
		title: 'Общий вид цеха',
		subtitle: 'Панорама пролётов А–В, мостового крана, склада и доков',
		camPos: [22.5, 14.6, 20.5],
		target: [1.0, 1.4, 0.2]
	},
	{
		id: 'cnc-5ax',
		num: '01',
		title: 'Линия ЧПУ 5-Axis',
		subtitle: 'DMG MORI, MAZAK и FANUC в единой шине OPC-UA',
		camPos: [-3.5, 5.2, 6.2],
		target: [-2.6, 1.3, -3.2],
		machineId: 'CNC-01'
	},
	{
		id: 'robot-weld',
		num: '02',
		title: 'Роботизированная сварка KUKA',
		subtitle: 'Ячейка автоматической сварки и сборки с защитным контуром',
		camPos: [11.8, 5.6, 6.6],
		target: [5.4, 1.5, -0.4],
		machineId: 'WELD-01'
	},
	{
		id: 'stamping',
		num: '03',
		title: 'Лазер TRUMPF и прессы 400T',
		subtitle: 'Оптоволоконный раскрой и штамповочная линия SCHULER',
		camPos: [-14.5, 5.8, 7.8],
		target: [-9.6, 1.3, 0.2],
		machineId: 'LASER-01'
	},
	{
		id: 'qms-cmm',
		num: '04',
		title: 'Лаборатория ОТК ZEISS',
		subtitle: 'Термоконстантный бокс 3D-контроля геометрии деталей',
		camPos: [6.8, 4.6, 10.2],
		target: [1.8, 1.2, 3.6],
		machineId: 'CMM-01'
	},
	{
		id: 'wms-asrs',
		num: '05',
		title: 'Склад AS/RS и Док отгрузки',
		subtitle: 'Высотный автосклад KARDEX и терминал погрузки еврофур',
		camPos: [21.0, 7.6, 12.2],
		target: [11.8, 2.2, 1.6],
		machineId: 'ASRS-01'
	}
];

export interface SceneTelemetry {
	camAzimuth: number;
	camElev: number;
	fps: number;
	loadedGlbs: number;
	mode: ViewShaderMode;
}
