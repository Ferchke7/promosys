package domain

// MachineStatus represents ISA-95 equipment state.
type MachineStatus string

const (
	StatusRunning     MachineStatus = "RUNNING"
	StatusSetup       MachineStatus = "SETUP"
	StatusIdle        MachineStatus = "IDLE"
	StatusFault       MachineStatus = "FAULT"
	StatusMaintenance MachineStatus = "MAINTENANCE"
)

// TelemetryPoint is a single historical sample for live SCADA oscilloscope charts.
type TelemetryPoint struct {
	Timestamp  string  `json:"ts"`
	SpindleRPM float64 `json:"rpm"`
	LoadPct    float64 `json:"loadPct"`
	CurrentA   float64 `json:"currentA"`
	Vibration  float64 `json:"vibration"`
	TempC      float64 `json:"tempC"`
	PowerKW    float64 `json:"powerKw"`
}

// Machine represents a physical CNC center, industrial robot, press, CMM, or AS/RS crane.
type Machine struct {
	ID              string           `json:"id"`
	Code            string           `json:"code"`
	Name            string           `json:"name"`
	Brand           string           `json:"brand"`
	Department      string           `json:"department"`
	WorkCenterGroup string           `json:"workCenterGroup"`
	Protocol        string           `json:"protocol"`
	IPAddress       string           `json:"ipAddress"`
	Zone3D          string           `json:"zone3d"`
	Position3D      [3]float64       `json:"position3d"`
	Status          MachineStatus    `json:"status"`
	FaultReason     string           `json:"faultReason,omitempty"`
	CurrentOrderID  string           `json:"currentOrderId"`
	CurrentOpCode   string           `json:"currentOpCode"`
	CurrentProduct  string           `json:"currentProduct"`
	OperatorName    string           `json:"operatorName"`
	SpindleRPM      float64          `json:"spindleRpm"`
	TargetRPM       float64          `json:"targetRpm"`
	FeedRateMmMin   float64          `json:"feedRateMmMin"`
	SpindleLoadPct  float64          `json:"spindleLoadPct"`
	MotorCurrentA   float64          `json:"motorCurrentA"`
	VibrationMmS    float64          `json:"vibrationMmS"`
	TemperatureC    float64          `json:"temperatureC"`
	CoolantBar      float64          `json:"coolantBar"`
	PowerKW         float64          `json:"powerKw"`
	EnergyKWhShift  float64          `json:"energyKwhShift"`
	ToolWearPct     float64          `json:"toolWearPct"`
	CycleTimeSec    float64          `json:"cycleTimeSec"`
	PartsShift      int              `json:"partsShift"`
	ScrapShift      int              `json:"scrapShift"`
	Availability    float64          `json:"availability"`
	Performance     float64          `json:"performance"`
	Quality         float64          `json:"quality"`
	OEE             float64          `json:"oee"`
	MTBFHours       float64          `json:"mtbfHours"`
	MTTRMin         float64          `json:"mttrMin"`
	RULHours        float64          `json:"rulHours"`
	HealthScore     float64          `json:"healthScore"`
	History         []TelemetryPoint `json:"history"`
}

// RoutingStep is one technological operation in a Product BOM routing sheet.
type RoutingStep struct {
	OpCode          string  `json:"opCode"`
	Title           string  `json:"title"`
	WorkCenterGroup string  `json:"workCenterGroup"`
	SetupFamily     string  `json:"setupFamily"`
	BaseCycleSec    float64 `json:"baseCycleSec"`
	NominalDimMm    float64 `json:"nominalDimMm"`
	ToleranceMm     float64 `json:"toleranceMm"`
}

// ProductBOM defines an industrial product, its raw material requirement, and routing.
type ProductBOM struct {
	ID              string        `json:"id"`
	DrawingNumber   string        `json:"drawingNumber"`
	Name            string        `json:"name"`
	MaterialSpec    string        `json:"materialSpec"`
	RawMaterialSKU  string        `json:"rawMaterialSku"`
	RawQtyPerUnit   float64       `json:"rawQtyPerUnit"`
	RawUnit         string        `json:"rawUnit"`
	UnitWeightKg    float64       `json:"unitWeightKg"`
	MaterialCostUsd float64       `json:"materialCostUsd"`
	TargetPriceUsd  float64       `json:"targetPriceUsd"`
	Operations      []RoutingStep `json:"operations"`
}

// WorkOrder represents a customer / ERP manufacturing order with live unit costing.
type WorkOrder struct {
	ID                 string  `json:"id"`
	ERPRef             string  `json:"erpRef"`
	Customer           string  `json:"customer"`
	ProductID          string  `json:"productId"`
	ProductName        string  `json:"productName"`
	LotNumber          string  `json:"lotNumber"`
	HeatCert           string  `json:"heatCert"`
	Priority           string  `json:"priority"` // P0, P1, P2, P3
	QtyPlanned         int     `json:"qtyPlanned"`
	QtyCompleted       int     `json:"qtyCompleted"`
	QtyScrap           int     `json:"qtyScrap"`
	Status             string  `json:"status"` // QUEUED, SCHEDULED, IN_PROGRESS, COMPLETED, HOLD
	CurrentOpCode      string  `json:"currentOpCode"`
	CreatedAt          string  `json:"createdAt"`
	DueOffsetMin       int     `json:"dueOffsetMin"`
	EstimatedFinishMin int     `json:"estimatedFinishMin"`
	OnTime             bool    `json:"onTime"`
	PlannedCostUsd     float64 `json:"plannedCostUsd"`
	ActualCostUsd      float64 `json:"actualCostUsd"`
	MarginPct          float64 `json:"marginPct"`
}

// GanttTask is a scheduled finite-capacity operation block on a specific machine.
type GanttTask struct {
	TaskID           string `json:"taskId"`
	OrderID          string `json:"orderId"`
	Customer         string `json:"customer"`
	ProductID        string `json:"productId"`
	ProductName      string `json:"productName"`
	Priority         string `json:"priority"`
	OpCode           string `json:"opCode"`
	OpTitle          string `json:"opTitle"`
	MachineID        string `json:"machineId"`
	MachineName      string `json:"machineName"`
	SetupFamily      string `json:"setupFamily"`
	SetupStartMin    int    `json:"setupStartMin"`
	RunStartMin      int    `json:"runStartMin"`
	EndMin           int    `json:"endMin"`
	SetupDurationMin int    `json:"setupDurationMin"`
	RunDurationMin   int    `json:"runDurationMin"`
	Qty              int    `json:"qty"`
	ProgressPct      int    `json:"progressPct"`
	Status           string `json:"status"`
	DueOffsetMin     int    `json:"dueOffsetMin"`
	IsLate           bool   `json:"isLate"`
	SetupSaved       bool   `json:"setupSaved"`
}

// ScheduleResult holds the output of the Go APS Finite-Capacity Solver + FIFO comparison.
type ScheduleResult struct {
	Algorithm           string      `json:"algorithm"`
	LastSolvedAt        string      `json:"lastSolvedAt"`
	SolveTimeUs         int64       `json:"solveTimeUs"`
	TotalTasks          int         `json:"totalTasks"`
	MakespanMin         int         `json:"makespanMin"`
	TotalSetupMin       int         `json:"totalSetupMin"`
	SetupSavedMin       int         `json:"setupSavedMin"`
	SetupReductionPct   float64     `json:"setupReductionPct"`
	OnTimeOrdersPct     float64     `json:"onTimeOrdersPct"`
	LateOrdersCount     int         `json:"lateOrdersCount"`
	AvgUtilizationPct   float64     `json:"avgUtilizationPct"`
	FifoMakespanMin     int         `json:"fifoMakespanMin"`
	FifoSetupMin        int         `json:"fifoSetupMin"`
	FifoLateOrdersCount int         `json:"fifoLateOrdersCount"`
	Tasks               []GanttTask `json:"tasks"`
	FifoTasks           []GanttTask `json:"fifoTasks"`
}

// WarehouseCell represents an address-storage bin in WMS.
type WarehouseCell struct {
	CellID       string  `json:"cellId"`
	Zone         string  `json:"zone"` // RAW, WIP, FG
	ZoneLabel    string  `json:"zoneLabel"`
	SKU          string  `json:"sku"`
	MaterialName string  `json:"materialName"`
	Unit         string  `json:"unit"`
	LotNumber    string  `json:"lotNumber"`
	HeatCert     string  `json:"heatCert"`
	Qty          float64 `json:"qty"`
	ReservedQty  float64 `json:"reservedQty"`
	Capacity     float64 `json:"capacity"`
	MinThreshold float64 `json:"minThreshold"`
	UpdatedAt    string  `json:"updatedAt"`
}

// AGVUnit represents an autonomous mobile robot / forklift in the plant.
type AGVUnit struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Status      string  `json:"status"` // MOVING, LOADING, IDLE, CHARGING
	BatteryPct  float64 `json:"batteryPct"`
	FromNode    string  `json:"fromNode"`
	ToNode      string  `json:"toNode"`
	CargoLabel  string  `json:"cargoLabel"`
	ProgressPct float64 `json:"progressPct"`
}

// ShipmentManifest represents an outbound logistics truck dispatch in WMS/TMS.
type ShipmentManifest struct {
	ID           string `json:"id"`
	TruckPlate   string `json:"truckPlate"`
	Carrier      string `json:"carrier"`
	Customer     string `json:"customer"`
	OrderID      string `json:"orderId"`
	LotNumber    string `json:"lotNumber"`
	Pallets      int    `json:"pallets"`
	WeightKg     int    `json:"weightKg"`
	Dock         string `json:"dock"`
	Status       string `json:"status"` // LOADING, SEALED_EN_ROUTE, DELIVERED
	DispatchedAt string `json:"dispatchedAt"`
}

// MaintenanceTicket represents a CMMS / ТОиР preventive or corrective maintenance work order.
type MaintenanceTicket struct {
	ID          string `json:"id"`
	MachineID   string `json:"machineId"`
	MachineName string `json:"machineName"`
	Type        string `json:"type"`     // PREVENTIVE, PREDICTIVE, EMERGENCY
	Priority    string `json:"priority"` // P0, P1, P2
	Title       string `json:"title"`
	SparePart   string `json:"sparePart"`
	Technician  string `json:"technician"`
	EstMin      int    `json:"estMin"`
	Status      string `json:"status"` // OPEN, IN_PROGRESS, COMPLETED
	CreatedAt   string `json:"createdAt"`
	CompletedAt string `json:"completedAt,omitempty"`
}

// EnergySummary aggregates plant EMS energy consumption & live shift economics.
type EnergySummary struct {
	TotalEnergyKWhShift float64 `json:"totalEnergyKwhShift"`
	CurrentLoadKW       float64 `json:"currentLoadKw"`
	PeakLimitKW         float64 `json:"peakLimitKw"`
	SpecificKWhPerPart  float64 `json:"specificKwhPerPart"`
	TariffUzsPerKWh     int     `json:"tariffUzsPerKwh"`
	ShiftEnergyCostUzs  int64   `json:"shiftEnergyCostUzs"`
	ShiftRevenueUsd     float64 `json:"shiftRevenueUsd"`
	ShiftMarginPct      float64 `json:"shiftMarginPct"`
}

// AndonAlert represents a shopfloor incident or operator call.
type AndonAlert struct {
	ID          string `json:"id"`
	MachineID   string `json:"machineId"`
	MachineName string `json:"machineName"`
	Severity    string `json:"severity"` // CRITICAL, WARNING, INFO
	Category    string `json:"category"`
	Message     string `json:"message"`
	CreatedAt   string `json:"createdAt"`
	Resolved    bool   `json:"resolved"`
	ResolvedBy  string `json:"resolvedBy,omitempty"`
}

// QualityCheck represents an ОТК / CMM dimensional or SPC inspection record.
type QualityCheck struct {
	ID          string  `json:"id"`
	Timestamp   string  `json:"timestamp"`
	OrderID     string  `json:"orderId"`
	LotNumber   string  `json:"lotNumber"`
	ProductName string  `json:"productName"`
	OpCode      string  `json:"opCode"`
	MachineID   string  `json:"machineId"`
	Inspector   string  `json:"inspector"`
	Parameter   string  `json:"parameter"`
	NominalMm   float64 `json:"nominalMm"`
	ToleranceMm float64 `json:"toleranceMm"`
	MeasuredMm  float64 `json:"measuredMm"`
	DeviationMm float64 `json:"deviationMm"`
	Cpk         float64 `json:"cpk"`
	Passed      bool    `json:"passed"`
}

// ERPSyncRecord represents an integration packet exchanged with 1C:ERP or SAP.
type ERPSyncRecord struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Direction string `json:"direction"`
	System    string `json:"system"`
	DocType   string `json:"docType"`
	DocNumber string `json:"docNumber"`
	Summary   string `json:"summary"`
	LatencyMs int    `json:"latencyMs"`
	Status    string `json:"status"`
}

// EventLog is an immutable plant-wide ISA-95 event stream entry.
type EventLog struct {
	ID        int64  `json:"id"`
	Timestamp string `json:"timestamp"`
	Subsystem string `json:"subsystem"` // APS, MES, WMS, SCADA, QMS, CMMS, ERP
	Severity  string `json:"severity"`  // info, success, warning, critical
	Actor     string `json:"actor"`
	Message   string `json:"message"`
}

// PilotLead captures a real audit/pilot request submitted from the landing or demo.
type PilotLead struct {
	TicketID   string `json:"ticketId"`
	CreatedAt  string `json:"createdAt"`
	PlantName  string `json:"plantName"`
	PlantScale string `json:"plantScale"`
	ERPStack   string `json:"erpStack"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Notes      string `json:"notes,omitempty"`
}

// PlantKPIs aggregates top-level executive metrics computed from real machine/order/WMS state.
type PlantKPIs struct {
	PlantOEE           float64 `json:"plantOee"`
	Availability       float64 `json:"availability"`
	Performance        float64 `json:"performance"`
	Quality            float64 `json:"quality"`
	MachinesRunning    int     `json:"machinesRunning"`
	MachinesSetup      int     `json:"machinesSetup"`
	MachinesFault      int     `json:"machinesFault"`
	MachinesTotal      int     `json:"machinesTotal"`
	ActiveOrders       int     `json:"activeOrders"`
	CompletedOrders    int     `json:"completedOrders"`
	PartsProducedShift int     `json:"partsProducedShift"`
	ScrapPartsShift    int     `json:"scrapPartsShift"`
	TotalPowerKW       float64 `json:"totalPowerKw"`
	WMSUtilizationPct  float64 `json:"wmsUtilizationPct"`
	OpenAndonAlerts    int     `json:"openAndonAlerts"`
	OpenCMMSTickets    int     `json:"openCmmsTickets"`
	OnTimeDeliveryPct  float64 `json:"onTimeDeliveryPct"`
}

// EngineRuntimeStats exposes real Go runtime telemetry to prove native compiled execution.
type EngineRuntimeStats struct {
	EngineName       string  `json:"engineName"`
	GoVersion        string  `json:"goVersion"`
	Arch             string  `json:"arch"`
	Goroutines       int     `json:"goroutines"`
	HeapAllocMB      float64 `json:"heapAllocMb"`
	UptimeSec        int64   `json:"uptimeSec"`
	SimulationTicks  int64   `json:"simulationTicks"`
	ActiveSSEClients int     `json:"activeSseClients"`
	TotalAPICalls    int64   `json:"totalApiCalls"`
	LastSolveTimeUs  int64   `json:"lastSolveTimeUs"`
	PersistedOnDisk  bool    `json:"persistedOnDisk"`
}

// TraceNode is a step in a batch's As-Built Digital Genealogy Passport.
type TraceNode struct {
	Step      string            `json:"step"`
	Stage     string            `json:"stage"`
	Title     string            `json:"title"`
	Timestamp string            `json:"timestamp"`
	Status    string            `json:"status"`
	Details   map[string]string `json:"details"`
}

// TraceabilityPassport provides complete genealogy from steel melt cert to customer shipment.
type TraceabilityPassport struct {
	PassportID    string            `json:"passportId"`
	GeneratedAt   string            `json:"generatedAt"`
	Order         WorkOrder         `json:"order"`
	Product       ProductBOM        `json:"product"`
	RawCell       *WarehouseCell    `json:"rawCell,omitempty"`
	ScheduledOps  []GanttTask       `json:"scheduledOps"`
	QualityChecks []QualityCheck    `json:"qualityChecks"`
	Shipment      *ShipmentManifest `json:"shipment,omitempty"`
	Chain         []TraceNode       `json:"chain"`
}

// PlantSnapshot is the complete state payload returned by GET /api/v1/state and streamed over SSE.
type PlantSnapshot struct {
	ServerTime    string              `json:"serverTime"`
	KPIs          PlantKPIs           `json:"kpis"`
	Energy        EnergySummary       `json:"energy"`
	Runtime       EngineRuntimeStats  `json:"runtime"`
	Products      []ProductBOM        `json:"products"`
	Machines      []Machine           `json:"machines"`
	Orders        []WorkOrder         `json:"orders"`
	Schedule      ScheduleResult      `json:"schedule"`
	Warehouse     []WarehouseCell     `json:"warehouse"`
	AGVs          []AGVUnit           `json:"agvs"`
	Shipments     []ShipmentManifest  `json:"shipments"`
	Maintenance   []MaintenanceTicket `json:"maintenance"`
	AndonAlerts   []AndonAlert        `json:"andonAlerts"`
	QualityChecks []QualityCheck      `json:"qualityChecks"`
	ERPSyncLog    []ERPSyncRecord     `json:"erpSyncLog"`
	EventLogs     []EventLog          `json:"eventLogs"`
}
