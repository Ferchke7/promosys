package engine

import "github.com/Ferchke7/promosys/backend/internal/domain"

func seedProducts() []domain.ProductBOM {
	return []domain.ProductBOM{
		{
			ID:              "PRD-101",
			DrawingNumber:   "УЗТМ-402.11.01",
			Name:            "Вал-шестерня главного редуктора",
			MaterialSpec:    "Сталь легированная 40ХН2МА (ГОСТ 4543)",
			RawMaterialSKU:  "MAT-STEEL-40XH",
			RawQtyPerUnit:   6.4,
			RawUnit:         "кг",
			UnitWeightKg:    4.85,
			MaterialCostUsd: 24.50,
			TargetPriceUsd:  78.00,
			Operations: []domain.RoutingStep{
				{OpCode: "010", Title: "Токарная ЧПУ обработка профиля", WorkCenterGroup: "CNC_TURN", SetupFamily: "FAM-SHAFT-STEEL", BaseCycleSec: 22, NominalDimMm: 84.000, ToleranceMm: 0.015},
				{OpCode: "020", Title: "5-осевое зубофрезерование", WorkCenterGroup: "CNC_5AX", SetupFamily: "FAM-GEAR-5AX", BaseCycleSec: 28, NominalDimMm: 126.500, ToleranceMm: 0.012},
				{OpCode: "030", Title: "Контроль геометрии зубьев КИМ", WorkCenterGroup: "QMS_CMM", SetupFamily: "FAM-CMM-ROT", BaseCycleSec: 12, NominalDimMm: 84.000, ToleranceMm: 0.010},
			},
		},
		{
			ID:              "PRD-102",
			DrawingNumber:   "ЭЛП-810.04.00",
			Name:            "Корпус силового инвертора 650В",
			MaterialSpec:    "Алюминиевый сплав АК9ч / AlSi10Mg",
			RawMaterialSKU:  "MAT-ALU-AK9",
			RawQtyPerUnit:   5.2,
			RawUnit:         "кг",
			UnitWeightKg:    3.90,
			MaterialCostUsd: 29.00,
			TargetPriceUsd:  94.00,
			Operations: []domain.RoutingStep{
				{OpCode: "010", Title: "Лазерный раскрой и формовка", WorkCenterGroup: "LASER_STAMP", SetupFamily: "FAM-SHEET-ALU", BaseCycleSec: 15, NominalDimMm: 420.000, ToleranceMm: 0.050},
				{OpCode: "020", Title: "5-осевая фрезеровка каналов охлаждения", WorkCenterGroup: "CNC_5AX", SetupFamily: "FAM-HOUSING-5AX", BaseCycleSec: 26, NominalDimMm: 18.500, ToleranceMm: 0.015},
				{OpCode: "030", Title: "Роботизированная лазерная герметизация", WorkCenterGroup: "ROBOT_WELD", SetupFamily: "FAM-WELD-ALU", BaseCycleSec: 16, NominalDimMm: 2.400, ToleranceMm: 0.080},
				{OpCode: "040", Title: "Финальный контроль ОТК / КИМ", WorkCenterGroup: "QMS_CMM", SetupFamily: "FAM-CMM-BOX", BaseCycleSec: 10, NominalDimMm: 420.000, ToleranceMm: 0.025},
			},
		},
		{
			ID:              "PRD-103",
			DrawingNumber:   "ЭЩ-220.09.14",
			Name:            "Комплект медных токоведущих шин КРУ",
			MaterialSpec:    "Медь электротехническая М1Т 10×100",
			RawMaterialSKU:  "MAT-COPPER-M1",
			RawQtyPerUnit:   3.8,
			RawUnit:         "кг",
			UnitWeightKg:    3.55,
			MaterialCostUsd: 38.20,
			TargetPriceUsd:  86.00,
			Operations: []domain.RoutingStep{
				{OpCode: "010", Title: "Высокоскоростная вырубка и гибка", WorkCenterGroup: "LASER_STAMP", SetupFamily: "FAM-BUSBAR-CU", BaseCycleSec: 11, NominalDimMm: 100.000, ToleranceMm: 0.040},
				{OpCode: "020", Title: "Фрезеровка контактных площадок ЧПУ", WorkCenterGroup: "CNC_5AX", SetupFamily: "FAM-HOUSING-5AX", BaseCycleSec: 14, NominalDimMm: 10.000, ToleranceMm: 0.015},
				{OpCode: "030", Title: "Приварка клеммных терминалов KUKA", WorkCenterGroup: "ROBOT_WELD", SetupFamily: "FAM-WELD-CU", BaseCycleSec: 12, NominalDimMm: 4.000, ToleranceMm: 0.050},
			},
		},
		{
			ID:              "PRD-104",
			DrawingNumber:   "ТКМ-905.01.02",
			Name:            "Крыльчатка промышленного компрессора",
			MaterialSpec:    "Титановый сплав ВТ6 (Ti-6Al-4V)",
			RawMaterialSKU:  "MAT-TI-VT6",
			RawQtyPerUnit:   4.1,
			RawUnit:         "кг",
			UnitWeightKg:    2.60,
			MaterialCostUsd: 68.00,
			TargetPriceUsd:  185.00,
			Operations: []domain.RoutingStep{
				{OpCode: "010", Title: "Токарная обработка ступицы", WorkCenterGroup: "CNC_TURN", SetupFamily: "FAM-SHAFT-STEEL", BaseCycleSec: 24, NominalDimMm: 62.000, ToleranceMm: 0.010},
				{OpCode: "020", Title: "Синхронная 5-осевая обработка лопаток", WorkCenterGroup: "CNC_5AX", SetupFamily: "FAM-GEAR-5AX", BaseCycleSec: 34, NominalDimMm: 210.000, ToleranceMm: 0.008},
				{OpCode: "030", Title: "3D-сканирование профиля на КИМ ZEISS", WorkCenterGroup: "QMS_CMM", SetupFamily: "FAM-CMM-ROT", BaseCycleSec: 15, NominalDimMm: 210.000, ToleranceMm: 0.008},
			},
		},
		{
			ID:              "PRD-105",
			DrawingNumber:   "РМП-310.00.00",
			Name:            "Силовая рама привода конвейера",
			MaterialSpec:    "Сталь конструкционная 09Г2С",
			RawMaterialSKU:  "MAT-STEEL-09G2S",
			RawQtyPerUnit:   14.5,
			RawUnit:         "кг",
			UnitWeightKg:    13.20,
			MaterialCostUsd: 21.80,
			TargetPriceUsd:  69.00,
			Operations: []domain.RoutingStep{
				{OpCode: "010", Title: "Лазерный раскрой лонжеронов TRUMPF", WorkCenterGroup: "LASER_STAMP", SetupFamily: "FAM-SHEET-ALU", BaseCycleSec: 18, NominalDimMm: 860.000, ToleranceMm: 0.100},
				{OpCode: "020", Title: "Роботизированная дуговая сварка KUKA", WorkCenterGroup: "ROBOT_WELD", SetupFamily: "FAM-WELD-ALU", BaseCycleSec: 22, NominalDimMm: 6.000, ToleranceMm: 0.120},
				{OpCode: "030", Title: "Чистовая расточка посадочных баз", WorkCenterGroup: "CNC_TURN", SetupFamily: "FAM-SHAFT-STEEL", BaseCycleSec: 19, NominalDimMm: 110.000, ToleranceMm: 0.020},
			},
		},
	}
}

func seedMachines() []domain.Machine {
	return []domain.Machine{
		{
			ID: "CNC-01", Code: "DMG-50-01", Name: "DMG MORI DMU 50 (5-Axis)", Brand: "Siemens Sinumerik ONE",
			Department: "Участок 5-осевых ЧПУ", WorkCenterGroup: "CNC_5AX", Protocol: "OPC-UA Binary", IPAddress: "10.24.10.11",
			Zone3D: "cnc-bay", Position3D: [3]float64{-6.8, 0.0, -3.2}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2401", CurrentOpCode: "020", CurrentProduct: "Вал-шестерня главного редуктора", OperatorName: "Рустамов А.Ш.",
			SpindleRPM: 14200, TargetRPM: 14200, FeedRateMmMin: 2850, SpindleLoadPct: 74.2, MotorCurrentA: 38.4,
			VibrationMmS: 1.18, TemperatureC: 44.6, CoolantBar: 8.2, PowerKW: 24.8, EnergyKWhShift: 138.4, ToolWearPct: 31.0, CycleTimeSec: 28.0,
			PartsShift: 184, ScrapShift: 1, Availability: 98.2, Performance: 97.4, Quality: 99.5, OEE: 95.2,
			MTBFHours: 412, MTTRMin: 24, RULHours: 168, HealthScore: 94.5,
		},
		{
			ID: "CNC-02", Code: "MZK-200-02", Name: "MAZAK VariAxis i-600", Brand: "Mazatrol SmoothAi",
			Department: "Участок 5-осевых ЧПУ", WorkCenterGroup: "CNC_5AX", Protocol: "OPC-UA / MTConnect", IPAddress: "10.24.10.12",
			Zone3D: "cnc-bay", Position3D: [3]float64{-2.6, 0.0, -3.2}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2402", CurrentOpCode: "020", CurrentProduct: "Корпус силового инвертора 650В", OperatorName: "Каримов Т.Б.",
			SpindleRPM: 16800, TargetRPM: 16800, FeedRateMmMin: 3400, SpindleLoadPct: 68.5, MotorCurrentA: 34.1,
			VibrationMmS: 1.04, TemperatureC: 42.1, CoolantBar: 8.5, PowerKW: 22.4, EnergyKWhShift: 124.2, ToolWearPct: 24.5, CycleTimeSec: 26.0,
			PartsShift: 212, ScrapShift: 0, Availability: 98.8, Performance: 98.1, Quality: 100.0, OEE: 96.9,
			MTBFHours: 460, MTTRMin: 19, RULHours: 215, HealthScore: 97.1,
		},
		{
			ID: "CNC-03", Code: "FNC-D21-03", Name: "FANUC Robodrill α-D21MiB5", Brand: "FANUC Series 31i-B5",
			Department: "Участок 5-осевых ЧПУ", WorkCenterGroup: "CNC_5AX", Protocol: "FANUC FOCAS 2", IPAddress: "10.24.10.13",
			Zone3D: "cnc-bay", Position3D: [3]float64{1.6, 0.0, -3.2}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2404", CurrentOpCode: "020", CurrentProduct: "Крыльчатка промышленного компрессора", OperatorName: "Алимов Д.М.",
			SpindleRPM: 18500, TargetRPM: 18500, FeedRateMmMin: 2600, SpindleLoadPct: 81.0, MotorCurrentA: 41.2,
			VibrationMmS: 1.42, TemperatureC: 47.3, CoolantBar: 9.0, PowerKW: 27.1, EnergyKWhShift: 151.0, ToolWearPct: 58.0, CycleTimeSec: 34.0,
			PartsShift: 146, ScrapShift: 1, Availability: 96.9, Performance: 96.5, Quality: 99.3, OEE: 92.9,
			MTBFHours: 380, MTTRMin: 28, RULHours: 94, HealthScore: 86.4,
		},
		{
			ID: "TURN-01", Code: "OKM-3000-01", Name: "OKUMA LB3000 EX II", Brand: "OSP-P300LA",
			Department: "Токарно-фрезерный участок", WorkCenterGroup: "CNC_TURN", Protocol: "OPC-UA Binary", IPAddress: "10.24.10.21",
			Zone3D: "cnc-bay", Position3D: [3]float64{-6.8, 0.0, 3.6}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2401", CurrentOpCode: "010", CurrentProduct: "Вал-шестерня главного редуктора", OperatorName: "Юсупов С.К.",
			SpindleRPM: 4200, TargetRPM: 4200, FeedRateMmMin: 820, SpindleLoadPct: 77.4, MotorCurrentA: 46.0,
			VibrationMmS: 1.29, TemperatureC: 45.8, CoolantBar: 7.6, PowerKW: 29.5, EnergyKWhShift: 164.5, ToolWearPct: 42.0, CycleTimeSec: 22.0,
			PartsShift: 238, ScrapShift: 1, Availability: 97.6, Performance: 98.0, Quality: 99.6, OEE: 95.3,
			MTBFHours: 430, MTTRMin: 22, RULHours: 142, HealthScore: 92.0,
		},
		{
			ID: "TURN-02", Code: "DSN-2600-02", Name: "DN Solutions Puma 2600SY", Brand: "FANUC i-Series",
			Department: "Токарно-фрезерный участок", WorkCenterGroup: "CNC_TURN", Protocol: "FANUC FOCAS 2", IPAddress: "10.24.10.22",
			Zone3D: "cnc-bay", Position3D: [3]float64{-2.6, 0.0, 3.6}, Status: domain.StatusSetup,
			CurrentOrderID: "ORD-2405", CurrentOpCode: "030", CurrentProduct: "Силовая рама привода конвейера", OperatorName: "Назаров Ш.Р.",
			SpindleRPM: 650, TargetRPM: 3800, FeedRateMmMin: 150, SpindleLoadPct: 18.0, MotorCurrentA: 11.4,
			VibrationMmS: 0.45, TemperatureC: 34.2, CoolantBar: 4.0, PowerKW: 6.2, EnergyKWhShift: 92.8, ToolWearPct: 12.0, CycleTimeSec: 19.0,
			PartsShift: 165, ScrapShift: 0, Availability: 94.1, Performance: 96.2, Quality: 100.0, OEE: 90.5,
			MTBFHours: 395, MTTRMin: 25, RULHours: 240, HealthScore: 96.2,
		},
		{
			ID: "LASER-01", Code: "TRM-5030-01", Name: "TRUMPF TruLaser 5030 Fiber", Brand: "Siemens Sinumerik 840D",
			Department: "Заготовительно-штамповочный", WorkCenterGroup: "LASER_STAMP", Protocol: "PROFINET / OPC-UA", IPAddress: "10.24.10.31",
			Zone3D: "stamping-line", Position3D: [3]float64{-9.6, 0.0, 0.2}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2403", CurrentOpCode: "010", CurrentProduct: "Комплект медных токоведущих шин КРУ", OperatorName: "Мирзаев И.А.",
			SpindleRPM: 0, TargetRPM: 0, FeedRateMmMin: 18500, SpindleLoadPct: 84.0, MotorCurrentA: 64.5,
			VibrationMmS: 0.72, TemperatureC: 39.4, CoolantBar: 6.4, PowerKW: 42.0, EnergyKWhShift: 228.0, ToolWearPct: 19.0, CycleTimeSec: 11.0,
			PartsShift: 410, ScrapShift: 1, Availability: 98.5, Performance: 99.0, Quality: 99.8, OEE: 97.3,
			MTBFHours: 510, MTTRMin: 18, RULHours: 280, HealthScore: 98.0,
		},
		{
			ID: "PRESS-01", Code: "SCH-SRV-02", Name: "SCHULER ServoDirect 400T", Brand: "Beckhoff TwinCAT 3",
			Department: "Заготовительно-штамповочный", WorkCenterGroup: "LASER_STAMP", Protocol: "EtherCAT / ADS", IPAddress: "10.24.10.32",
			Zone3D: "stamping-line", Position3D: [3]float64{5.4, 0.0, 3.6}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2402", CurrentOpCode: "010", CurrentProduct: "Корпус силового инвертора 650В", OperatorName: "Холматов О.Н.",
			SpindleRPM: 90, TargetRPM: 90, FeedRateMmMin: 4200, SpindleLoadPct: 72.0, MotorCurrentA: 58.2,
			VibrationMmS: 1.95, TemperatureC: 46.0, CoolantBar: 5.8, PowerKW: 36.4, EnergyKWhShift: 196.4, ToolWearPct: 37.0, CycleTimeSec: 15.0,
			PartsShift: 325, ScrapShift: 2, Availability: 96.8, Performance: 97.5, Quality: 99.4, OEE: 93.8,
			MTBFHours: 360, MTTRMin: 32, RULHours: 130, HealthScore: 90.4,
		},
		{
			ID: "WELD-01", Code: "KUKA-210-01", Name: "KUKA KR-210 R2700 LaserWeld", Brand: "KUKA KR C5",
			Department: "Роботизированная сварка", WorkCenterGroup: "ROBOT_WELD", Protocol: "OPC-UA / Profinet", IPAddress: "10.24.10.41",
			Zone3D: "robot-cell", Position3D: [3]float64{4.2, 0.0, -0.4}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2402", CurrentOpCode: "030", CurrentProduct: "Корпус силового инвертора 650В", OperatorName: "Абдуллаев Б.Ф.",
			SpindleRPM: 0, TargetRPM: 0, FeedRateMmMin: 1950, SpindleLoadPct: 69.0, MotorCurrentA: 52.8,
			VibrationMmS: 0.88, TemperatureC: 48.2, CoolantBar: 6.2, PowerKW: 31.0, EnergyKWhShift: 168.0, ToolWearPct: 28.0, CycleTimeSec: 16.0,
			PartsShift: 268, ScrapShift: 0, Availability: 99.1, Performance: 98.4, Quality: 100.0, OEE: 97.5,
			MTBFHours: 540, MTTRMin: 16, RULHours: 310, HealthScore: 97.8,
		},
		{
			ID: "WELD-02", Code: "KUKA-16-02", Name: "KUKA KR-16 Arc HW", Brand: "KUKA KR C5",
			Department: "Роботизированная сварка", WorkCenterGroup: "ROBOT_WELD", Protocol: "OPC-UA / Profinet", IPAddress: "10.24.10.42",
			Zone3D: "robot-cell", Position3D: [3]float64{7.2, 0.0, -0.4}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2405", CurrentOpCode: "020", CurrentProduct: "Силовая рама привода конвейера", OperatorName: "Абдуллаев Б.Ф.",
			SpindleRPM: 0, TargetRPM: 0, FeedRateMmMin: 1450, SpindleLoadPct: 65.4, MotorCurrentA: 49.0,
			VibrationMmS: 0.94, TemperatureC: 46.7, CoolantBar: 6.0, PowerKW: 28.6, EnergyKWhShift: 152.3, ToolWearPct: 33.5, CycleTimeSec: 22.0,
			PartsShift: 192, ScrapShift: 1, Availability: 97.8, Performance: 97.2, Quality: 99.5, OEE: 94.6,
			MTBFHours: 490, MTTRMin: 20, RULHours: 255, HealthScore: 95.6,
		},
		{
			ID: "CMM-01", Code: "ZSS-CNT-01", Name: "ZEISS Contura G2 КИМ 3D", Brand: "ZEISS CALYPSO",
			Department: "Лаборатория ОТК / КИМ", WorkCenterGroup: "QMS_CMM", Protocol: "OPC-UA / Q-DAS", IPAddress: "10.24.10.51",
			Zone3D: "qms-lab", Position3D: [3]float64{1.8, 0.0, 3.6}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2401", CurrentOpCode: "030", CurrentProduct: "Вал-шестерня главного редуктора", OperatorName: "Исмаилова Н.В.",
			SpindleRPM: 0, TargetRPM: 0, FeedRateMmMin: 600, SpindleLoadPct: 48.0, MotorCurrentA: 8.6,
			VibrationMmS: 0.12, TemperatureC: 20.4, CoolantBar: 6.0, PowerKW: 4.2, EnergyKWhShift: 24.6, ToolWearPct: 8.0, CycleTimeSec: 12.0,
			PartsShift: 310, ScrapShift: 0, Availability: 99.4, Performance: 97.8, Quality: 100.0, OEE: 97.2,
			MTBFHours: 720, MTTRMin: 15, RULHours: 420, HealthScore: 99.2,
		},
		{
			ID: "ASRS-01", Code: "KDX-ASRS-01", Name: "KARDEX Автосклад Высотный Кран", Brand: "Siemens S7-1500",
			Department: "Автоматизированный склад WMS", WorkCenterGroup: "WMS_ASRS", Protocol: "PROFINET S7", IPAddress: "10.24.10.61",
			Zone3D: "wms-rack", Position3D: [3]float64{10.6, 0.0, -2.0}, Status: domain.StatusRunning,
			CurrentOrderID: "ORD-2403", CurrentOpCode: "WMS", CurrentProduct: "Паллетная подача проката и тары", OperatorName: "Автоматика WMS",
			SpindleRPM: 0, TargetRPM: 0, FeedRateMmMin: 3200, SpindleLoadPct: 62.0, MotorCurrentA: 24.5,
			VibrationMmS: 0.56, TemperatureC: 26.8, CoolantBar: 0.0, PowerKW: 14.5, EnergyKWhShift: 78.5, ToolWearPct: 9.0, CycleTimeSec: 38.0,
			PartsShift: 428, ScrapShift: 0, Availability: 99.6, Performance: 98.5, Quality: 100.0, OEE: 98.1,
			MTBFHours: 680, MTTRMin: 18, RULHours: 390, HealthScore: 98.7,
		},
	}
}

func seedOrders() []domain.WorkOrder {
	return []domain.WorkOrder{
		{
			ID: "ORD-2401", ERPRef: "1C-ЗНП-00841", Customer: "АО «Ташкентский Электромеханический Завод»",
			ProductID: "PRD-101", ProductName: "Вал-шестерня главного редуктора",
			LotNumber: "LOT-UZ-260841", HeatCert: "Плавка №УЗМЕТ-8841 (40ХН2МА)",
			Priority: "P0", QtyPlanned: 120, QtyCompleted: 54, QtyScrap: 1,
			Status: "IN_PROGRESS", CurrentOpCode: "020", CreatedAt: "08:05:12", DueOffsetMin: 180, OnTime: true,
			PlannedCostUsd: 46.20, ActualCostUsd: 44.85, MarginPct: 42.5,
		},
		{
			ID: "ORD-2402", ERPRef: "1C-ЗНП-00842", Customer: "ООО «Texnopark Energy Systems»",
			ProductID: "PRD-102", ProductName: "Корпус силового инвертора 650В",
			LotNumber: "LOT-UZ-260842", HeatCert: "Плавка №АЛМ-4410 (АК9ч)",
			Priority: "P0", QtyPlanned: 90, QtyCompleted: 36, QtyScrap: 0,
			Status: "IN_PROGRESS", CurrentOpCode: "020", CreatedAt: "08:18:40", DueOffsetMin: 210, OnTime: true,
			PlannedCostUsd: 54.80, ActualCostUsd: 53.10, MarginPct: 43.5,
		},
		{
			ID: "ORD-2403", ERPRef: "1C-ЗНП-00845", Customer: "АО «Региональные Электрические Сети»",
			ProductID: "PRD-103", ProductName: "Комплект медных токоведущих шин КРУ",
			LotNumber: "LOT-UZ-260845", HeatCert: "Партия АГМК №М1-9920",
			Priority: "P1", QtyPlanned: 160, QtyCompleted: 48, QtyScrap: 1,
			Status: "IN_PROGRESS", CurrentOpCode: "010", CreatedAt: "09:02:15", DueOffsetMin: 240, OnTime: true,
			PlannedCostUsd: 51.40, ActualCostUsd: 50.90, MarginPct: 40.8,
		},
		{
			ID: "ORD-2404", ERPRef: "1C-ЗНП-00849", Customer: "АО «Навоийский ГМК — Механоремонт»",
			ProductID: "PRD-104", ProductName: "Крыльчатка промышленного компрессора",
			LotNumber: "LOT-UZ-260849", HeatCert: "Серт. ВТ6-2026-312",
			Priority: "P1", QtyPlanned: 65, QtyCompleted: 18, QtyScrap: 0,
			Status: "IN_PROGRESS", CurrentOpCode: "020", CreatedAt: "09:44:00", DueOffsetMin: 280, OnTime: true,
			PlannedCostUsd: 108.50, ActualCostUsd: 106.20, MarginPct: 42.6,
		},
		{
			ID: "ORD-2405", ERPRef: "1C-ЗНП-00852", Customer: "СП ООО «UzAuto Components»",
			ProductID: "PRD-105", ProductName: "Силовая рама привода конвейера",
			LotNumber: "LOT-UZ-260852", HeatCert: "Плавка №ММК-09Г2С-771",
			Priority: "P2", QtyPlanned: 80, QtyCompleted: 12, QtyScrap: 0,
			Status: "SCHEDULED", CurrentOpCode: "010", CreatedAt: "10:15:30", DueOffsetMin: 320, OnTime: true,
			PlannedCostUsd: 41.00, ActualCostUsd: 40.40, MarginPct: 41.4,
		},
		{
			ID: "ORD-2406", ERPRef: "1C-ЗНП-00856", Customer: "АО «Узбекгидроэнерго»",
			ProductID: "PRD-101", ProductName: "Вал-шестерня главного редуктора",
			LotNumber: "LOT-UZ-260856", HeatCert: "Плавка №УЗМЕТ-8849 (40ХН2МА)",
			Priority: "P2", QtyPlanned: 95, QtyCompleted: 0, QtyScrap: 0,
			Status: "SCHEDULED", CurrentOpCode: "010", CreatedAt: "11:05:00", DueOffsetMin: 350, OnTime: true,
			PlannedCostUsd: 46.20, ActualCostUsd: 45.90, MarginPct: 41.2,
		},
	}
}

func seedMaintenance() []domain.MaintenanceTicket {
	return []domain.MaintenanceTicket{
		{
			ID: "CMMS-301", MachineID: "CNC-03", MachineName: "FANUC Robodrill α-D21MiB5",
			Type: "PREDICTIVE", Priority: "P1", Title: "Предиктивная замена оправки HSK-A63 и проверка биения шпинделя (износ 58%)",
			SparePart: "Оправка Sandvik Coromant + фильтр СОЖ", Technician: "Салимов Р.Т. (Служба ТОиР)",
			EstMin: 25, Status: "OPEN", CreatedAt: "11:40:00",
		},
		{
			ID: "CMMS-302", MachineID: "PRESS-01", MachineName: "SCHULER ServoDirect 400T",
			Type: "PREVENTIVE", Priority: "P2", Title: "Регламент ТО-500ч: контроль давления гидроподушки и смазка направляющих",
			SparePart: "Комплект уплотнений Bosch Rexroth", Technician: "Турсунов К.А. (Гидравлика)",
			EstMin: 35, Status: "OPEN", CreatedAt: "10:20:00",
		},
		{
			ID: "CMMS-300", MachineID: "CNC-02", MachineName: "MAZAK VariAxis i-600",
			Type: "PREVENTIVE", Priority: "P2", Title: "Лазерная калибровка 5-осевого поворотного стола Renishaw",
			SparePart: "Эталонная сфера Renishaw QC20", Technician: "Салимов Р.Т. (Служба ТОиР)",
			EstMin: 30, Status: "COMPLETED", CreatedAt: "07:30:00", CompletedAt: "08:02:00",
		},
	}
}

func seedWarehouse() []domain.WarehouseCell {
	return []domain.WarehouseCell{
		{CellID: "RAW-A01", Zone: "RAW", ZoneLabel: "Сырьё и металлопрокат", SKU: "MAT-STEEL-40XH", MaterialName: "Круг стальной 40ХН2МА Ø95", Unit: "кг", LotNumber: "MELT-8841", HeatCert: "УЗМЕТ #8841", Qty: 3420, ReservedQty: 1180, Capacity: 4500, MinThreshold: 800, UpdatedAt: "12:10:00"},
		{CellID: "RAW-A02", Zone: "RAW", ZoneLabel: "Сырьё и металлопрокат", SKU: "MAT-ALU-AK9", MaterialName: "Плита алюминиевая АК9ч 45мм", Unit: "кг", LotNumber: "MELT-4410", HeatCert: "АЛМ #4410", Qty: 2180, ReservedQty: 620, Capacity: 3000, MinThreshold: 500, UpdatedAt: "12:14:00"},
		{CellID: "RAW-A03", Zone: "RAW", ZoneLabel: "Сырьё и металлопрокат", SKU: "MAT-COPPER-M1", MaterialName: "Шина медная М1Т 10×100мм", Unit: "кг", LotNumber: "AGMK-9920", HeatCert: "АГМК #9920", Qty: 1890, ReservedQty: 540, Capacity: 2500, MinThreshold: 400, UpdatedAt: "12:18:00"},
		{CellID: "RAW-A04", Zone: "RAW", ZoneLabel: "Сырьё и металлопрокат", SKU: "MAT-TI-VT6", MaterialName: "Поковка титановая ВТ6 Ø220", Unit: "кг", LotNumber: "TI-26-312", HeatCert: "ВСМПО #312", Qty: 760, ReservedQty: 266, Capacity: 1200, MinThreshold: 200, UpdatedAt: "11:45:00"},
		{CellID: "RAW-A05", Zone: "RAW", ZoneLabel: "Сырьё и металлопрокат", SKU: "MAT-STEEL-09G2S", MaterialName: "Лист стальной 09Г2С 8мм", Unit: "кг", LotNumber: "MMK-771", HeatCert: "ММК #771", Qty: 4150, ReservedQty: 1160, Capacity: 5000, MinThreshold: 1000, UpdatedAt: "12:05:00"},
		{CellID: "WIP-B01", Zone: "WIP", ZoneLabel: "Межоперационный буфер", SKU: "WIP-PRD-101", MaterialName: "Заготовки вал-шестерни (после Оп.010)", Unit: "шт", LotNumber: "LOT-UZ-260841", HeatCert: "УЗМЕТ #8841", Qty: 64, ReservedQty: 64, Capacity: 150, MinThreshold: 20, UpdatedAt: "12:32:00"},
		{CellID: "WIP-B02", Zone: "WIP", ZoneLabel: "Межоперационный буфер", SKU: "WIP-PRD-102", MaterialName: "Корпуса инвертора (под сварку KUKA)", Unit: "шт", LotNumber: "LOT-UZ-260842", HeatCert: "АЛМ #4410", Qty: 42, ReservedQty: 42, Capacity: 120, MinThreshold: 15, UpdatedAt: "12:34:00"},
		{CellID: "WIP-B03", Zone: "WIP", ZoneLabel: "Инструментальный магазин", SKU: "TOOL-SANDVIK-CNMG", MaterialName: "Пластины твердосплавные Sandvik Coromant", Unit: "компл", LotNumber: "TL-2026-09", HeatCert: "ISO-9001", Qty: 94, ReservedQty: 18, Capacity: 120, MinThreshold: 25, UpdatedAt: "11:50:00"},
		{CellID: "FG-C01", Zone: "FG", ZoneLabel: "Склад готовой продукции", SKU: "PRD-101", MaterialName: "Вал-шестерня главного редуктора (Готово)", Unit: "шт", LotNumber: "LOT-UZ-260830", HeatCert: "Паспорт ОТК #830", Qty: 140, ReservedQty: 80, Capacity: 200, MinThreshold: 30, UpdatedAt: "12:20:00"},
		{CellID: "FG-C02", Zone: "FG", ZoneLabel: "Склад готовой продукции", SKU: "PRD-102", MaterialName: "Корпус силового инвертора 650В (Готово)", Unit: "шт", LotNumber: "LOT-UZ-260834", HeatCert: "Паспорт ОТК #834", Qty: 96, ReservedQty: 48, Capacity: 160, MinThreshold: 20, UpdatedAt: "12:25:00"},
		{CellID: "FG-C03", Zone: "FG", ZoneLabel: "Склад готовой продукции", SKU: "PRD-103", MaterialName: "Комплект медных шин КРУ (Готово)", Unit: "компл", LotNumber: "LOT-UZ-260838", HeatCert: "Паспорт ОТК #838", Qty: 185, ReservedQty: 100, Capacity: 240, MinThreshold: 40, UpdatedAt: "12:28:00"},
	}
}

func seedAGVs() []domain.AGVUnit {
	return []domain.AGVUnit{
		{ID: "AGV-01", Name: "AGV KUKA KMP-1500 #1", Status: "MOVING", BatteryPct: 88.4, FromNode: "RAW-A01", ToNode: "CNC-01", CargoLabel: "Тара 40ХН2МА · 320 кг", ProgressPct: 64},
		{ID: "AGV-02", Name: "AGV KUKA KMP-1500 #2", Status: "MOVING", BatteryPct: 76.2, FromNode: "CNC-02", ToNode: "WELD-01", CargoLabel: "Корпуса инвертора · 24 шт", ProgressPct: 38},
		{ID: "AGV-03", Name: "AGV Jungheinrich EKS #3", Status: "LOADING", BatteryPct: 91.0, FromNode: "WELD-01", ToNode: "FG-C02", CargoLabel: "Готовая партия #2402", ProgressPct: 15},
		{ID: "AGV-04", Name: "AGV Jungheinrich EKS #4", Status: "MOVING", BatteryPct: 82.5, FromNode: "FG-C01", ToNode: "ДОК №2", CargoLabel: "Паллеты на отгрузку · 4 ед.", ProgressPct: 79},
	}
}

func seedShipments() []domain.ShipmentManifest {
	return []domain.ShipmentManifest{
		{
			ID: "SHP-9041", TruckPlate: "01 774 AAB (UZ)", Carrier: "Uzbekistan Industrial Logistics",
			Customer: "АО «Ташкентский Электромеханический Завод»", OrderID: "ORD-2401", LotNumber: "LOT-UZ-260830",
			Pallets: 6, WeightKg: 4120, Dock: "ДОК №1", Status: "SEALED_EN_ROUTE", DispatchedAt: "11:42:18",
		},
		{
			ID: "SHP-9042", TruckPlate: "01 319 BKA (UZ)", Carrier: "SilkRoad Heavy Cargo",
			Customer: "АО «Региональные Электрические Сети»", OrderID: "ORD-2403", LotNumber: "LOT-UZ-260838",
			Pallets: 8, WeightKg: 5480, Dock: "ДОК №2", Status: "LOADING", DispatchedAt: "12:15:04",
		},
	}
}

func seedQualityChecks() []domain.QualityCheck {
	return []domain.QualityCheck{
		{
			ID: "QMS-701", Timestamp: "12:24:11", OrderID: "ORD-2401", LotNumber: "LOT-UZ-260841",
			ProductName: "Вал-шестерня главного редуктора", OpCode: "030", MachineID: "CMM-01", Inspector: "Исмаилова Н.В. (ZEISS Auto)",
			Parameter: "Посадочный диаметр шестерни", NominalMm: 84.000, ToleranceMm: 0.015, MeasuredMm: 84.003, DeviationMm: 0.003, Cpk: 1.74, Passed: true,
		},
		{
			ID: "QMS-702", Timestamp: "12:28:45", OrderID: "ORD-2402", LotNumber: "LOT-UZ-260842",
			ProductName: "Корпус силового инвертора 650В", OpCode: "040", MachineID: "CMM-01", Inspector: "Исмаилова Н.В. (ZEISS Auto)",
			Parameter: "Плоскостность контура охлаждения", NominalMm: 18.500, ToleranceMm: 0.015, MeasuredMm: 18.496, DeviationMm: -0.004, Cpk: 1.68, Passed: true,
		},
		{
			ID: "QMS-703", Timestamp: "12:31:09", OrderID: "ORD-2404", LotNumber: "LOT-UZ-260849",
			ProductName: "Крыльчатка промышленного компрессора", OpCode: "030", MachineID: "CMM-01", Inspector: "ZEISS Лазерный сканер",
			Parameter: "Профиль лопатки аэродинамический", NominalMm: 210.000, ToleranceMm: 0.008, MeasuredMm: 210.002, DeviationMm: 0.002, Cpk: 1.89, Passed: true,
		},
	}
}

func seedERPLog() []domain.ERPSyncRecord {
	return []domain.ERPSyncRecord{
		{ID: "ERP-501", Timestamp: "12:15:02", Direction: "1C:ERP → PROMSYS", System: "1C:ERP УП 2.5", DocType: "ЗаказНаПроизводство", DocNumber: "1C-ЗНП-00856", Summary: "Принят заказ на 95 шт Вал-шестерня + спецификация BOM", LatencyMs: 38, Status: "SYNCED"},
		{ID: "ERP-502", Timestamp: "12:22:19", Direction: "PROMSYS → 1C:ERP", System: "1C:ERP УП 2.5", DocType: "ЭтапПроизводства", DocNumber: "MES-АКТ-4412", Summary: "Выпуск 36 шт Корпус инвертора + списание 187.2 кг АК9ч", LatencyMs: 29, Status: "SYNCED"},
		{ID: "ERP-503", Timestamp: "12:30:44", Direction: "PROMSYS → 1C:ERP", System: "1C:ERP УП 2.5", DocType: "РеализацияТоваровТТН", DocNumber: "ТТН-UZ-9041", Summary: "Отгрузка 6 паллет (4 120 кг) через Док №1, ЭДО подписан", LatencyMs: 41, Status: "SYNCED"},
	}
}
