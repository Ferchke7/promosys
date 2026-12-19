package engine

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Ferchke7/promosys/backend/internal/aps"
	"github.com/Ferchke7/promosys/backend/internal/domain"
	"github.com/Ferchke7/promosys/backend/internal/storage"
)

const stateSnapshotFile = "plant_state_v2.json"

type persistedState struct {
	Version       int                        `json:"version"`
	NextOrderSq   int                        `json:"nextOrderSq"`
	NextEventID   int64                      `json:"nextEventId"`
	Products      []domain.ProductBOM        `json:"products"`
	Machines      []domain.Machine           `json:"machines"`
	Orders        []domain.WorkOrder         `json:"orders"`
	Warehouse     []domain.WarehouseCell     `json:"warehouse"`
	Shipments     []domain.ShipmentManifest  `json:"shipments"`
	Maintenance   []domain.MaintenanceTicket `json:"maintenance"`
	AndonAlerts   []domain.AndonAlert        `json:"andonAlerts"`
	QualityChecks []domain.QualityCheck      `json:"qualityChecks"`
	ERPSyncLog    []domain.ERPSyncRecord     `json:"erpSyncLog"`
	EventLogs     []domain.EventLog          `json:"eventLogs"`
}

// CreateOrderInput is the payload for POST /api/v1/orders.
type CreateOrderInput struct {
	Customer     string `json:"customer"`
	ProductID    string `json:"productId"`
	Priority     string `json:"priority"`
	QtyPlanned   int    `json:"qtyPlanned"`
	DueOffsetMin int    `json:"dueOffsetMin"`
}

// CreateBOMInput is the payload for POST /api/v1/bom.
type CreateBOMInput struct {
	DrawingNumber   string               `json:"drawingNumber"`
	Name            string               `json:"name"`
	MaterialSpec    string               `json:"materialSpec"`
	RawMaterialSKU  string               `json:"rawMaterialSku"`
	RawQtyPerUnit   float64              `json:"rawQtyPerUnit"`
	MaterialCostUsd float64              `json:"materialCostUsd"`
	TargetPriceUsd  float64              `json:"targetPriceUsd"`
	Operations      []domain.RoutingStep `json:"operations"`
}

// MachineFaultInput is the payload for POST /api/v1/machines/fault.
type MachineFaultInput struct {
	MachineID string `json:"machineId"`
	Fault     *bool  `json:"fault,omitempty"`
	Reason    string `json:"reason"`
}

// MESActionInput is the payload for POST /api/v1/mes/action.
type MESActionInput struct {
	MachineID string  `json:"machineId"`
	Action    string  `json:"action"`
	Qty       int     `json:"qty"`
	Reason    string  `json:"reason"`
	AndonID   string  `json:"andonId"`
	Override  float64 `json:"override"`
}

// WMSActionInput is the payload for POST /api/v1/wms/action.
type WMSActionInput struct {
	Action        string  `json:"action"`
	CellID        string  `json:"cellId"`
	Qty           float64 `json:"qty"`
	TargetMachine string  `json:"targetMachine"`
	Customer      string  `json:"customer"`
	TruckPlate    string  `json:"truckPlate"`
}

// CMMSActionInput is the payload for POST /api/v1/cmms/action.
type CMMSActionInput struct {
	Action    string `json:"action"` // CREATE_TICKET, START_REPAIR, COMPLETE_REPAIR
	TicketID  string `json:"ticketId"`
	MachineID string `json:"machineId"`
	Type      string `json:"type"`
	Priority  string `json:"priority"`
	Title     string `json:"title"`
	SparePart string `json:"sparePart"`
}

// InspectInput is the payload for POST /api/v1/qms/inspect.
type InspectInput struct {
	OrderID   string `json:"orderId"`
	ForceFail bool   `json:"forceFail"`
}

// SolveInput is the payload for POST /api/v1/aps/solve.
type SolveInput struct {
	Algorithm string `json:"algorithm"`
}

// PlantEngine manages the complete real-time state of the PROMSYS factory.
type PlantEngine struct {
	mu          sync.RWMutex
	startedAt   time.Time
	ticks       atomic.Int64
	apiCalls    atomic.Int64
	nextEventID int64
	nextOrderSq int
	rng         *rand.Rand

	products      []domain.ProductBOM
	productByID   map[string]domain.ProductBOM
	machines      []domain.Machine
	orders        []domain.WorkOrder
	schedule      domain.ScheduleResult
	warehouse     []domain.WarehouseCell
	agvs          []domain.AGVUnit
	shipments     []domain.ShipmentManifest
	maintenance   []domain.MaintenanceTicket
	andonAlerts   []domain.AndonAlert
	qualityChecks []domain.QualityCheck
	erpSyncLog    []domain.ERPSyncRecord
	eventLogs     []domain.EventLog
	pilotLeads    []domain.PilotLead

	subMu       sync.Mutex
	subscribers map[chan []byte]struct{}

	store  *storage.DiskStore
	stopCh chan struct{}
}

func NewPlantEngine(dataDir string) *PlantEngine {
	e := &PlantEngine{
		startedAt:   time.Now(),
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		subscribers: make(map[chan []byte]struct{}),
		store:       storage.NewDiskStore(dataDir),
		stopCh:      make(chan struct{}),
	}
	if !e.restoreState() {
		e.initSeedState()
		e.persistStateLocked()
	}
	_, _ = e.store.LoadJSON("pilot_leads.json", &e.pilotLeads)
	return e
}

func (e *PlantEngine) restoreState() bool {
	var ps persistedState
	ok, err := e.store.LoadJSON(stateSnapshotFile, &ps)
	if err != nil || !ok || ps.Version != 2 || len(ps.Machines) == 0 || len(ps.Products) == 0 {
		return false
	}
	e.nextOrderSq = ps.NextOrderSq
	e.nextEventID = ps.NextEventID
	e.products = ps.Products
	e.productByID = make(map[string]domain.ProductBOM, len(e.products))
	for _, p := range e.products {
		e.productByID[p.ID] = p
	}
	e.machines = ps.Machines
	e.orders = ps.Orders
	e.warehouse = ps.Warehouse
	e.agvs = seedAGVs()
	e.shipments = ps.Shipments
	e.maintenance = ps.Maintenance
	e.andonAlerts = ps.AndonAlerts
	e.qualityChecks = ps.QualityChecks
	e.erpSyncLog = ps.ERPSyncLog
	e.eventLogs = ps.EventLogs
	e.recomputeScheduleLocked("PROMSYS_CP")
	return true
}

func (e *PlantEngine) persistStateLocked() {
	ps := persistedState{
		Version:       2,
		NextOrderSq:   e.nextOrderSq,
		NextEventID:   e.nextEventID,
		Products:      e.products,
		Machines:      e.machines,
		Orders:        e.orders,
		Warehouse:     e.warehouse,
		Shipments:     e.shipments,
		Maintenance:   e.maintenance,
		AndonAlerts:   e.andonAlerts,
		QualityChecks: e.qualityChecks,
		ERPSyncLog:    e.erpSyncLog,
		EventLogs:     e.eventLogs,
	}
	_ = e.store.SaveJSON(stateSnapshotFile, ps)
}

func (e *PlantEngine) initSeedState() {
	e.products = seedProducts()
	e.productByID = make(map[string]domain.ProductBOM, len(e.products))
	for _, p := range e.products {
		e.productByID[p.ID] = p
	}
	e.machines = seedMachines()
	e.orders = seedOrders()
	e.warehouse = seedWarehouse()
	e.agvs = seedAGVs()
	e.shipments = seedShipments()
	e.maintenance = seedMaintenance()
	e.qualityChecks = seedQualityChecks()
	e.erpSyncLog = seedERPLog()
	e.andonAlerts = []domain.AndonAlert{
		{
			ID:          "AND-101",
			MachineID:   "TURN-02",
			MachineName: "DN Solutions Puma 2600SY",
			Severity:    "INFO",
			Category:    "ПЕРЕНАЛАДКА ОСНАСТКИ",
			Message:     "Смена кулачков патрона под деталь РМП-310 (плановое окно 4 мин)",
			CreatedAt:   nowClock(),
			Resolved:    false,
		},
	}
	e.nextOrderSq = 2407
	e.nextEventID = 0
	e.eventLogs = nil

	base := time.Now().Add(-16 * time.Second)
	for i := range e.machines {
		m := &e.machines[i]
		m.History = make([]domain.TelemetryPoint, 0, 24)
		for s := 0; s < 16; s++ {
			ts := base.Add(time.Duration(s) * time.Second).Format("15:04:05")
			wave := math.Sin(float64(s+i) * 0.55)
			rpm := m.SpindleRPM
			if rpm > 0 {
				rpm = math.Max(0, rpm+wave*45)
			}
			m.History = append(m.History, domain.TelemetryPoint{
				Timestamp:  ts,
				SpindleRPM: round1(rpm),
				LoadPct:    round1(clamp(m.SpindleLoadPct+wave*2.4, 0, 100)),
				CurrentA:   round1(clamp(m.MotorCurrentA+wave*1.3, 0, 120)),
				Vibration:  round2(clamp(m.VibrationMmS+wave*0.07, 0.05, 12)),
				TempC:      round1(clamp(m.TemperatureC+wave*0.3, 20, 95)),
				PowerKW:    round1(clamp(m.PowerKW+wave*0.9, 0.5, 90)),
			})
		}
	}

	e.recomputeScheduleLocked("PROMSYS_CP")
	e.appendLogLocked("APS", "success", "Go CP-Solver", fmt.Sprintf("Ядро планирования запущено: %d операций распределено за %d мкс (экономия переналадок -%.1f%%)", e.schedule.TotalTasks, e.schedule.SolveTimeUs, e.schedule.SetupReductionPct))
	e.appendLogLocked("SCADA", "info", "OPC-UA Bridge", "Прямой опрос 11 промышленных контроллеров (Siemens, FANUC, KUKA, Beckhoff, ZEISS) активен · 0.00% потерь")
	e.appendLogLocked("CMMS", "info", "ТОиР Надёжность", "Мониторинг остаточного ресурса шпинделей (RUL) и графиков ППР активен")
	e.appendLogLocked("ERP", "success", "1C:ERP Connector", "Шина обмена с 1C:ERP УП 2.5 и калькуляция себестоимости партий онлайн")
}

func (e *PlantEngine) Start() {
	go func() {
		ticker := time.NewTicker(1200 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-e.stopCh:
				return
			case <-ticker.C:
				e.stepSimulation()
			}
		}
	}()
}

func (e *PlantEngine) Stop() {
	close(e.stopCh)
}

func (e *PlantEngine) RecordAPICall() {
	e.apiCalls.Add(1)
}

func (e *PlantEngine) SubscribeSSE() chan []byte {
	ch := make(chan []byte, 8)
	e.subMu.Lock()
	e.subscribers[ch] = struct{}{}
	e.subMu.Unlock()
	return ch
}

func (e *PlantEngine) UnsubscribeSSE(ch chan []byte) {
	e.subMu.Lock()
	delete(e.subscribers, ch)
	e.subMu.Unlock()
	close(ch)
}

func (e *PlantEngine) activeSSECount() int {
	e.subMu.Lock()
	defer e.subMu.Unlock()
	return len(e.subscribers)
}

func (e *PlantEngine) broadcastSnapshot() {
	if e.activeSSECount() == 0 {
		return
	}
	snap := e.Snapshot()
	payload, err := json.Marshal(snap)
	if err != nil {
		return
	}
	e.subMu.Lock()
	defer e.subMu.Unlock()
	for ch := range e.subscribers {
		select {
		case ch <- payload:
		default:
		}
	}
}

func (e *PlantEngine) stepSimulation() {
	tick := e.ticks.Add(1)

	e.mu.Lock()
	ts := nowClock()

	for i := range e.machines {
		m := &e.machines[i]
		phase := float64(tick)*0.45 + float64(i)*0.9

		switch m.Status {
		case domain.StatusRunning:
			if m.TargetRPM > 0 {
				jitter := math.Sin(phase) * (m.TargetRPM * 0.008)
				m.SpindleRPM = round1(math.Max(60, m.TargetRPM+jitter))
			}
			loadWave := math.Sin(phase*1.3)*3.2 + (e.rng.Float64()-0.5)*1.8
			m.SpindleLoadPct = round1(clamp(m.SpindleLoadPct*0.92+(72.0+loadWave)*0.08, 35, 96))
			m.MotorCurrentA = round1(clamp(m.SpindleLoadPct*0.58+math.Cos(phase)*1.4, 8, 85))
			m.ToolWearPct = round1(clamp(m.ToolWearPct+0.035, 0, 99))

			baseVib := 0.85 + (m.ToolWearPct/100.0)*1.35 + math.Abs(math.Sin(phase))*0.18
			if m.WorkCenterGroup == "QMS_CMM" {
				baseVib = 0.11 + math.Abs(math.Sin(phase))*0.03
			}
			m.VibrationMmS = round2(baseVib)

			if m.WorkCenterGroup != "QMS_CMM" {
				targetTemp := 38.0 + (m.SpindleLoadPct/100.0)*14.0 + (m.ToolWearPct/100.0)*4.5
				m.TemperatureC = round1(m.TemperatureC*0.88 + targetTemp*0.12)
			} else {
				m.TemperatureC = round1(20.4 + math.Sin(phase)*0.1)
			}
			m.PowerKW = round1(clamp(m.MotorCurrentA*0.62, 3.2, 65.0))
			m.EnergyKWhShift = round1(m.EnergyKWhShift + (m.PowerKW*1.2)/3600.0)

			// Update predictive health score & RUL
			wearPenalty := m.ToolWearPct * 0.22
			vibPenalty := math.Max(0, m.VibrationMmS-1.0) * 6.5
			m.HealthScore = round1(clamp(100.0-wearPenalty-vibPenalty, 32.0, 99.6))
			m.RULHours = round1(clamp((100.0-m.ToolWearPct)*3.2, 8.0, 450.0))

			if tick%6 == int64(i%6) {
				m.PartsShift++
				for oi := range e.orders {
					if e.orders[oi].ID == m.CurrentOrderID && e.orders[oi].Status != "COMPLETED" {
						if e.orders[oi].QtyCompleted < e.orders[oi].QtyPlanned {
							e.orders[oi].QtyCompleted++
							if e.orders[oi].Status == "SCHEDULED" || e.orders[oi].Status == "QUEUED" {
								e.orders[oi].Status = "IN_PROGRESS"
							}
							if e.orders[oi].QtyCompleted >= e.orders[oi].QtyPlanned {
								e.orders[oi].Status = "COMPLETED"
								e.orders[oi].CurrentOpCode = "DONE"
								e.depositFinishedGoodsLocked(e.orders[oi], 6)
								e.appendLogLocked("MES", "success", m.Code, fmt.Sprintf("Партия %s (%s, %d шт) полностью изготовлена и передана на склад ГП", e.orders[oi].ID, e.orders[oi].ProductName, e.orders[oi].QtyPlanned))
							}
						}
						break
					}
				}
			}

			if m.ToolWearPct >= 86.0 && !e.hasOpenAndonLocked(m.ID, "ИЗНОС ИНСТРУМЕНТА") {
				e.andonAlerts = append([]domain.AndonAlert{{
					ID:          fmt.Sprintf("AND-%d", 100+len(e.andonAlerts)+int(tick%900)),
					MachineID:   m.ID,
					MachineName: m.Name,
					Severity:    "WARNING",
					Category:    "ИЗНОС ИНСТРУМЕНТА",
					Message:     fmt.Sprintf("Предиктивная диагностика IIoT: износ инструмента %.1f%%, рост вибрации до %.2f мм/с", m.ToolWearPct, m.VibrationMmS),
					CreatedAt:   ts,
				}}, e.andonAlerts...)
			}

		case domain.StatusSetup, domain.StatusMaintenance:
			m.SpindleRPM = round1(math.Max(0, m.TargetRPM*0.08))
			m.SpindleLoadPct = round1(12.0 + math.Abs(math.Sin(phase))*4.0)
			m.MotorCurrentA = round1(8.5 + math.Abs(math.Sin(phase))*1.5)
			m.VibrationMmS = round2(0.32 + math.Abs(math.Sin(phase))*0.06)
			m.TemperatureC = round1(math.Max(26.0, m.TemperatureC*0.97))
			m.PowerKW = round1(4.8 + math.Abs(math.Sin(phase))*0.7)
			m.EnergyKWhShift = round1(m.EnergyKWhShift + (m.PowerKW*1.2)/3600.0)

		case domain.StatusFault:
			m.SpindleRPM = 0
			m.FeedRateMmMin = 0
			m.SpindleLoadPct = 0
			m.MotorCurrentA = 2.1
			m.PowerKW = 1.4
			m.HealthScore = 24.0
			m.TemperatureC = round1(math.Max(26.0, m.TemperatureC*0.985))
		}

		total := m.PartsShift + m.ScrapShift
		if total > 0 {
			m.Quality = round1((float64(m.PartsShift) / float64(total)) * 100.0)
		}
		if m.Status == domain.StatusFault {
			m.Availability = round1(math.Max(72.0, m.Availability-0.15))
		} else {
			m.Availability = round1(math.Min(99.4, m.Availability+0.02))
		}
		m.OEE = round1((m.Availability / 100.0) * (m.Performance / 100.0) * (m.Quality / 100.0) * 100.0)

		pt := domain.TelemetryPoint{
			Timestamp:  ts,
			SpindleRPM: m.SpindleRPM,
			LoadPct:    m.SpindleLoadPct,
			CurrentA:   m.MotorCurrentA,
			Vibration:  m.VibrationMmS,
			TempC:      m.TemperatureC,
			PowerKW:    m.PowerKW,
		}
		m.History = append(m.History, pt)
		if len(m.History) > 24 {
			m.History = m.History[len(m.History)-24:]
		}
	}

	for i := range e.agvs {
		agv := &e.agvs[i]
		agv.ProgressPct += 6.5 + float64(i)*1.2
		if agv.ProgressPct >= 100 {
			agv.ProgressPct = 0
			agv.FromNode, agv.ToNode = agv.ToNode, agv.FromNode
			agv.Status = "MOVING"
		} else if agv.ProgressPct < 15 {
			agv.Status = "LOADING"
		} else {
			agv.Status = "MOVING"
		}
		agv.BatteryPct = round1(clamp(agv.BatteryPct-0.02, 42.0, 99.0))
	}

	// Periodically persist every 25 ticks (~30s) in addition to immediate write-action persistence
	if tick%25 == 0 {
		e.persistStateLocked()
	}

	e.mu.Unlock()
	e.broadcastSnapshot()
}

func (e *PlantEngine) recomputeScheduleLocked(algo string) {
	if algo == "" {
		algo = e.schedule.Algorithm
		if algo == "" {
			algo = "PROMSYS_CP"
		}
	}
	e.schedule = aps.Solve(e.orders, e.productByID, e.machines, algo)

	finishByOrder := make(map[string]int)
	firstOpByOrder := make(map[string]string)
	for _, t := range e.schedule.Tasks {
		if t.EndMin > finishByOrder[t.OrderID] {
			finishByOrder[t.OrderID] = t.EndMin
		}
		if _, exists := firstOpByOrder[t.OrderID]; !exists {
			firstOpByOrder[t.OrderID] = t.OpCode
		}
	}
	for i := range e.orders {
		o := &e.orders[i]
		if prod, ok := e.productByID[o.ProductID]; ok && o.PlannedCostUsd == 0 {
			cycleSumSec := 0.0
			for _, op := range prod.Operations {
				cycleSumSec += op.BaseCycleSec
			}
			machCost := (cycleSumSec / 3600.0) * 44.0
			o.PlannedCostUsd = round2(prod.MaterialCostUsd + machCost + 3.20)
			o.ActualCostUsd = round2(o.PlannedCostUsd * 0.97)
			if prod.TargetPriceUsd > 0 {
				o.MarginPct = round1(((prod.TargetPriceUsd - o.ActualCostUsd) / prod.TargetPriceUsd) * 100.0)
			}
		}
		if o.Status == "COMPLETED" {
			o.OnTime = true
			continue
		}
		fin := finishByOrder[o.ID]
		o.EstimatedFinishMin = fin
		o.OnTime = fin <= o.DueOffsetMin
		if op, ok := firstOpByOrder[o.ID]; ok && o.CurrentOpCode == "" {
			o.CurrentOpCode = op
		}
	}
}

func (e *PlantEngine) Snapshot() domain.PlantSnapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	machinesCopy := make([]domain.Machine, len(e.machines))
	for i, m := range e.machines {
		mc := m
		mc.History = append([]domain.TelemetryPoint(nil), m.History...)
		machinesCopy[i] = mc
	}

	ordersCopy := append([]domain.WorkOrder(nil), e.orders...)
	whCopy := append([]domain.WarehouseCell(nil), e.warehouse...)
	agvCopy := append([]domain.AGVUnit(nil), e.agvs...)
	shipCopy := append([]domain.ShipmentManifest(nil), e.shipments...)
	maintCopy := append([]domain.MaintenanceTicket(nil), e.maintenance...)
	andonCopy := append([]domain.AndonAlert(nil), e.andonAlerts...)
	qmsCopy := append([]domain.QualityCheck(nil), e.qualityChecks...)
	erpCopy := append([]domain.ERPSyncRecord(nil), e.erpSyncLog...)
	logsCopy := append([]domain.EventLog(nil), e.eventLogs...)
	prodsCopy := append([]domain.ProductBOM(nil), e.products...)

	schedCopy := e.schedule
	schedCopy.Tasks = append([]domain.GanttTask(nil), e.schedule.Tasks...)
	schedCopy.FifoTasks = append([]domain.GanttTask(nil), e.schedule.FifoTasks...)

	kpis := computeKPIs(machinesCopy, ordersCopy, whCopy, andonCopy, maintCopy, schedCopy)
	energy := computeEnergyAndEconomics(machinesCopy, ordersCopy, e.productByID)

	rt := domain.EngineRuntimeStats{
		EngineName:       "PROMSYS Enterprise Core v2.4 (Go Native)",
		GoVersion:        runtime.Version(),
		Arch:             runtime.GOOS + "/" + runtime.GOARCH,
		Goroutines:       runtime.NumGoroutine(),
		HeapAllocMB:      round2(float64(mem.Alloc) / (1024.0 * 1024.0)),
		UptimeSec:        int64(time.Since(e.startedAt).Seconds()),
		SimulationTicks:  e.ticks.Load(),
		ActiveSSEClients: e.activeSSECount(),
		TotalAPICalls:    e.apiCalls.Load(),
		LastSolveTimeUs:  schedCopy.SolveTimeUs,
		PersistedOnDisk:  true,
	}

	return domain.PlantSnapshot{
		ServerTime:    nowClock(),
		KPIs:          kpis,
		Energy:        energy,
		Runtime:       rt,
		Products:      prodsCopy,
		Machines:      machinesCopy,
		Orders:        ordersCopy,
		Schedule:      schedCopy,
		Warehouse:     whCopy,
		AGVs:          agvCopy,
		Shipments:     shipCopy,
		Maintenance:   maintCopy,
		AndonAlerts:   andonCopy,
		QualityChecks: qmsCopy,
		ERPSyncLog:    erpCopy,
		EventLogs:     logsCopy,
	}
}

func computeKPIs(
	machines []domain.Machine,
	orders []domain.WorkOrder,
	wh []domain.WarehouseCell,
	andon []domain.AndonAlert,
	maint []domain.MaintenanceTicket,
	sched domain.ScheduleResult,
) domain.PlantKPIs {
	var sumA, sumP, sumQ, sumOEE, totalKW float64
	var running, setup, fault, parts, scrap int

	for _, m := range machines {
		sumA += m.Availability
		sumP += m.Performance
		sumQ += m.Quality
		sumOEE += m.OEE
		totalKW += m.PowerKW
		parts += m.PartsShift
		scrap += m.ScrapShift
		switch m.Status {
		case domain.StatusRunning:
			running++
		case domain.StatusSetup, domain.StatusMaintenance:
			setup++
		case domain.StatusFault:
			fault++
		}
	}

	n := float64(max(1, len(machines)))
	activeOrd, compOrd := 0, 0
	for _, o := range orders {
		if o.Status == "COMPLETED" {
			compOrd++
		} else {
			activeOrd++
		}
	}

	var whCap, whQty float64
	for _, c := range wh {
		whCap += c.Capacity
		whQty += c.Qty
	}
	whUtil := 0.0
	if whCap > 0 {
		whUtil = round1((whQty / whCap) * 100.0)
	}

	openAlerts := 0
	for _, a := range andon {
		if !a.Resolved {
			openAlerts++
		}
	}

	openMaint := 0
	for _, mt := range maint {
		if mt.Status != "COMPLETED" {
			openMaint++
		}
	}

	return domain.PlantKPIs{
		PlantOEE:           round1(sumOEE / n),
		Availability:       round1(sumA / n),
		Performance:        round1(sumP / n),
		Quality:            round1(sumQ / n),
		MachinesRunning:    running,
		MachinesSetup:      setup,
		MachinesFault:      fault,
		MachinesTotal:      len(machines),
		ActiveOrders:       activeOrd,
		CompletedOrders:    compOrd,
		PartsProducedShift: parts,
		ScrapPartsShift:    scrap,
		TotalPowerKW:       round1(totalKW),
		WMSUtilizationPct:  whUtil,
		OpenAndonAlerts:    openAlerts,
		OpenCMMSTickets:    openMaint,
		OnTimeDeliveryPct:  sched.OnTimeOrdersPct,
	}
}

func computeEnergyAndEconomics(
	machines []domain.Machine,
	orders []domain.WorkOrder,
	prods map[string]domain.ProductBOM,
) domain.EnergySummary {
	var totalKWh, currentKW float64
	var totalParts int
	for _, m := range machines {
		totalKWh += m.EnergyKWhShift
		currentKW += m.PowerKW
		totalParts += m.PartsShift
	}
	specKWh := 0.0
	if totalParts > 0 {
		specKWh = round2(totalKWh / float64(totalParts))
	}
	const tariffUzs = 900 // Industrial tariff UZS / kWh
	costUzs := int64(math.Round(totalKWh * float64(tariffUzs)))

	var revUsd, costUsd float64
	for _, o := range orders {
		p, ok := prods[o.ProductID]
		if !ok {
			continue
		}
		done := float64(max(1, o.QtyCompleted))
		revUsd += done * p.TargetPriceUsd
		costUsd += done * maxFloat(1, o.ActualCostUsd)
	}
	margin := 41.8
	if revUsd > 0 {
		margin = round1(((revUsd - costUsd) / revUsd) * 100.0)
	}

	return domain.EnergySummary{
		TotalEnergyKWhShift: round1(totalKWh),
		CurrentLoadKW:       round1(currentKW),
		PeakLimitKW:         420.0,
		SpecificKWhPerPart:  specKWh,
		TariffUzsPerKWh:     tariffUzs,
		ShiftEnergyCostUzs:  costUzs,
		ShiftRevenueUsd:     round1(revUsd),
		ShiftMarginPct:      margin,
	}
}

func (e *PlantEngine) CreateOrder(in CreateOrderInput) (domain.WorkOrder, error) {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	prod, ok := e.productByID[in.ProductID]
	if !ok {
		prod = e.products[0]
	}
	customer := strings.TrimSpace(in.Customer)
	if customer == "" {
		customer = "АО «Узметкомбинат — Спецзаказ»"
	}
	prio := strings.ToUpper(strings.TrimSpace(in.Priority))
	if prio != "P0" && prio != "P1" && prio != "P2" && prio != "P3" {
		prio = "P0"
	}
	qty := in.QtyPlanned
	if qty < 10 {
		qty = 50
	}
	if qty > 1000 {
		qty = 1000
	}
	due := in.DueOffsetMin
	if due < 90 {
		due = 220
	}

	seq := e.nextOrderSq
	e.nextOrderSq++

	orderID := fmt.Sprintf("ORD-%d", seq)
	lotNum := fmt.Sprintf("LOT-UZ-26%d", seq)
	erpRef := fmt.Sprintf("1C-ЗНП-00%d", seq-1545)
	heatCert := fmt.Sprintf("Плавка №УЗ-%d", 8850+(seq%140))

	neededRaw := round1(float64(qty) * prod.RawQtyPerUnit)
	for i := range e.warehouse {
		if e.warehouse[i].SKU == prod.RawMaterialSKU {
			e.warehouse[i].ReservedQty = round1(math.Min(e.warehouse[i].Qty, e.warehouse[i].ReservedQty+neededRaw))
			e.warehouse[i].UpdatedAt = nowClock()
			heatCert = e.warehouse[i].HeatCert
			break
		}
	}

	cycleSum := 0.0
	for _, op := range prod.Operations {
		cycleSum += op.BaseCycleSec
	}
	plannedCost := round2(prod.MaterialCostUsd + (cycleSum/3600.0)*44.0 + 3.20)
	actualCost := round2(plannedCost * 0.965)
	margin := 40.0
	if prod.TargetPriceUsd > 0 {
		margin = round1(((prod.TargetPriceUsd - actualCost) / prod.TargetPriceUsd) * 100.0)
	}

	wo := domain.WorkOrder{
		ID:             orderID,
		ERPRef:         erpRef,
		Customer:       customer,
		ProductID:      prod.ID,
		ProductName:    prod.Name,
		LotNumber:      lotNum,
		HeatCert:       heatCert,
		Priority:       prio,
		QtyPlanned:     qty,
		QtyCompleted:   0,
		QtyScrap:       0,
		Status:         "SCHEDULED",
		CurrentOpCode:  prod.Operations[0].OpCode,
		CreatedAt:      nowClock(),
		DueOffsetMin:   due,
		OnTime:         true,
		PlannedCostUsd: plannedCost,
		ActualCostUsd:  actualCost,
		MarginPct:      margin,
	}

	e.orders = append([]domain.WorkOrder{wo}, e.orders...)
	e.recomputeScheduleLocked("")
	wo.EstimatedFinishMin = e.orders[0].EstimatedFinishMin
	wo.OnTime = e.orders[0].OnTime

	e.erpSyncLog = append([]domain.ERPSyncRecord{{
		ID:        fmt.Sprintf("ERP-%d", 500+len(e.erpSyncLog)+1),
		Timestamp: nowClock(),
		Direction: "1C:ERP → PROMSYS",
		System:    "1C:ERP УП 2.5",
		DocType:   "ЗаказНаПроизводство",
		DocNumber: erpRef,
		Summary:   fmt.Sprintf("%s · %d шт (%s, приоритет %s)", prod.Name, qty, customer, prio),
		LatencyMs: 24 + (seq % 19),
		Status:    "SYNCED",
	}}, e.erpSyncLog...)
	if len(e.erpSyncLog) > 25 {
		e.erpSyncLog = e.erpSyncLog[:25]
	}

	e.appendLogLocked("WMS", "info", "WMS FIFO", fmt.Sprintf("Зарезервировано %.1f %s сырья (%s) под заказ %s", neededRaw, prod.RawUnit, prod.RawMaterialSKU, orderID))
	e.appendLogLocked("APS", "success", "Go CP-Solver", fmt.Sprintf("Заказ %s (%s, %d шт, %s) встроен в расписание за %d мкс", orderID, prod.Name, qty, prio, e.schedule.SolveTimeUs))

	return wo, nil
}

// CreateProductBOM adds a new engineered product & technological route into PLM/BOM catalog.
func (e *PlantEngine) CreateProductBOM(in CreateBOMInput) (domain.ProductBOM, error) {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return domain.ProductBOM{}, fmt.Errorf("product name required")
	}
	drawing := strings.TrimSpace(in.DrawingNumber)
	if drawing == "" {
		drawing = fmt.Sprintf("СПЕЦ-%d.00", 500+len(e.products))
	}
	matSpec := strings.TrimSpace(in.MaterialSpec)
	if matSpec == "" {
		matSpec = "Сталь 40ХН2МА (ГОСТ 4543)"
	}
	sku := strings.TrimSpace(in.RawMaterialSKU)
	if sku == "" {
		sku = "MAT-STEEL-40XH"
	}
	rawQty := in.RawQtyPerUnit
	if rawQty <= 0 {
		rawQty = 4.5
	}
	matCost := in.MaterialCostUsd
	if matCost <= 0 {
		matCost = 28.0
	}
	price := in.TargetPriceUsd
	if price <= matCost {
		price = matCost * 2.2
	}

	ops := in.Operations
	if len(ops) == 0 {
		ops = []domain.RoutingStep{
			{OpCode: "010", Title: "Токарная обработка базы ЧПУ", WorkCenterGroup: "CNC_TURN", SetupFamily: "FAM-SHAFT-STEEL", BaseCycleSec: 20, NominalDimMm: 75.0, ToleranceMm: 0.015},
			{OpCode: "020", Title: "5-осевая чистовая фрезеровка", WorkCenterGroup: "CNC_5AX", SetupFamily: "FAM-GEAR-5AX", BaseCycleSec: 25, NominalDimMm: 75.0, ToleranceMm: 0.010},
			{OpCode: "030", Title: "Контроль 3D-геометрии КИМ", WorkCenterGroup: "QMS_CMM", SetupFamily: "FAM-CMM-ROT", BaseCycleSec: 12, NominalDimMm: 75.0, ToleranceMm: 0.010},
		}
	}

	id := fmt.Sprintf("PRD-%d", 101+len(e.products))
	bom := domain.ProductBOM{
		ID:              id,
		DrawingNumber:   drawing,
		Name:            name,
		MaterialSpec:    matSpec,
		RawMaterialSKU:  sku,
		RawQtyPerUnit:   round1(rawQty),
		RawUnit:         "кг",
		UnitWeightKg:    round1(rawQty * 0.82),
		MaterialCostUsd: round2(matCost),
		TargetPriceUsd:  round2(price),
		Operations:      ops,
	}

	e.products = append(e.products, bom)
	e.productByID[bom.ID] = bom
	e.appendLogLocked("MES", "success", "PLM/BOM Технолог", fmt.Sprintf("Утверждена новая техкарта %s (%s, черт. %s, %d операций)", bom.ID, bom.Name, bom.DrawingNumber, len(bom.Operations)))
	return bom, nil
}

// ExecuteCMMSAction manages preventive & emergency maintenance work orders in ТОиР.
func (e *PlantEngine) ExecuteCMMSAction(in CMMSActionInput) error {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	switch in.Action {
	case "CREATE_TICKET":
		mID := in.MachineID
		if mID == "" {
			mID = "CNC-03"
		}
		mName := mID
		for _, m := range e.machines {
			if m.ID == mID {
				mName = m.Name
				break
			}
		}
		title := strings.TrimSpace(in.Title)
		if title == "" {
			title = "Внеплановая ревизия шпиндельного узла и замена подшипника"
		}
		spare := strings.TrimSpace(in.SparePart)
		if spare == "" {
			spare = "Подшипник шпинделя SKF 7014 ACD/P4A"
		}
		prio := defaultStr(strings.TrimSpace(in.Priority), "P1")
		tp := defaultStr(strings.TrimSpace(in.Type), "PREDICTIVE")

		tk := domain.MaintenanceTicket{
			ID:          fmt.Sprintf("CMMS-%d", 301+len(e.maintenance)),
			MachineID:   mID,
			MachineName: mName,
			Type:        tp,
			Priority:    prio,
			Title:       title,
			SparePart:   spare,
			Technician:  "Салимов Р.Т. (Служба главного механика)",
			EstMin:      30,
			Status:      "OPEN",
			CreatedAt:   nowClock(),
		}
		e.maintenance = append([]domain.MaintenanceTicket{tk}, e.maintenance...)
		e.appendLogLocked("CMMS", "info", tk.ID, fmt.Sprintf("Создан наряд ТОиР %s для станка %s: %s", tk.ID, mID, title))

	case "START_REPAIR":
		for i := range e.maintenance {
			if e.maintenance[i].ID == in.TicketID {
				e.maintenance[i].Status = "IN_PROGRESS"
				mID := e.maintenance[i].MachineID
				for mi := range e.machines {
					if e.machines[mi].ID == mID && e.machines[mi].Status != domain.StatusFault {
						e.machines[mi].Status = domain.StatusMaintenance
					}
				}
				e.recomputeScheduleLocked("")
				e.appendLogLocked("CMMS", "warning", e.maintenance[i].ID, fmt.Sprintf("Станок %s выведен в плановое окно ППР. APS перераспределил очередь", mID))
				break
			}
		}

	case "COMPLETE_REPAIR":
		for i := range e.maintenance {
			if e.maintenance[i].ID == in.TicketID {
				e.maintenance[i].Status = "COMPLETED"
				e.maintenance[i].CompletedAt = nowClock()
				mID := e.maintenance[i].MachineID
				for mi := range e.machines {
					if e.machines[mi].ID == mID {
						e.machines[mi].Status = domain.StatusRunning
						e.machines[mi].FaultReason = ""
						e.machines[mi].ToolWearPct = 4.0
						e.machines[mi].VibrationMmS = 0.92
						e.machines[mi].HealthScore = 98.5
						e.machines[mi].RULHours = 320.0
					}
				}
				for ai := range e.andonAlerts {
					if e.andonAlerts[ai].MachineID == mID && !e.andonAlerts[ai].Resolved {
						e.andonAlerts[ai].Resolved = true
						e.andonAlerts[ai].ResolvedBy = e.maintenance[i].Technician
					}
				}
				e.recomputeScheduleLocked("")
				e.appendLogLocked("CMMS", "success", e.maintenance[i].ID, fmt.Sprintf("Наряд ТОиР %s выполнен: ресурс %s восстановлен до 98.5%%, станок в работе", e.maintenance[i].ID, mID))
				break
			}
		}
	}

	return nil
}

func (e *PlantEngine) SolveSchedule(in SolveInput) domain.ScheduleResult {
	e.mu.Lock()
	algo := in.Algorithm
	if algo != "FIFO_MANUAL" {
		algo = "PROMSYS_CP"
	}
	e.recomputeScheduleLocked(algo)
	res := e.schedule
	label := "PROMSYS CP-Solver (минимизация переналадок)"
	if algo == "FIFO_MANUAL" {
		label = "FIFO / Ручное планирование (без группировки оснастки)"
	}
	e.appendLogLocked("APS", "success", "Go APS Engine", fmt.Sprintf("Пересчёт графика [%s]: %d операций за %d мкс · горизонт %d мин", label, res.TotalTasks, res.SolveTimeUs, res.MakespanMin))
	e.persistStateLocked()
	e.mu.Unlock()
	e.broadcastSnapshot()
	return res
}

func (e *PlantEngine) ToggleMachineFault(in MachineFaultInput) (*domain.Machine, error) {
	e.mu.Lock()
	idx := -1
	for i := range e.machines {
		if e.machines[i].ID == in.MachineID {
			idx = i
			break
		}
	}
	if idx == -1 {
		e.mu.Unlock()
		return nil, fmt.Errorf("machine %s not found", in.MachineID)
	}

	m := &e.machines[idx]
	targetFault := m.Status != domain.StatusFault
	if in.Fault != nil {
		targetFault = *in.Fault
	}

	if targetFault {
		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			reason = "Аварийный порог вибрации шпиндельного узла (> 6.8 мм/с) · срабатывание защиты ПЛК"
		}
		m.Status = domain.StatusFault
		m.FaultReason = reason
		m.SpindleRPM = 0
		m.FeedRateMmMin = 0
		m.SpindleLoadPct = 0
		m.VibrationMmS = 7.42
		m.HealthScore = 24.0
		m.TemperatureC = round1(math.Max(m.TemperatureC, 68.4))

		e.andonAlerts = append([]domain.AndonAlert{{
			ID:          fmt.Sprintf("AND-%d", time.Now().UnixMilli()%100000),
			MachineID:   m.ID,
			MachineName: m.Name,
			Severity:    "CRITICAL",
			Category:    "АВАРИЙНЫЙ ОСТАНОВ ПЛК",
			Message:     reason,
			CreatedAt:   nowClock(),
			Resolved:    false,
		}}, e.andonAlerts...)

		// Auto-open emergency CMMS repair ticket!
		e.maintenance = append([]domain.MaintenanceTicket{{
			ID:          fmt.Sprintf("CMMS-%d", 301+len(e.maintenance)),
			MachineID:   m.ID,
			MachineName: m.Name,
			Type:        "EMERGENCY",
			Priority:    "P0",
			Title:       "Аварийный вызов по сигналу ПЛК: " + reason,
			SparePart:   "Диагностический комплект привода ЧПУ",
			Technician:  "Дежурная бригада ТОиР",
			EstMin:      40,
			Status:      "OPEN",
			CreatedAt:   nowClock(),
		}}, e.maintenance...)

		e.recomputeScheduleLocked("")
		e.appendLogLocked("SCADA", "critical", m.Code, fmt.Sprintf("АВАРИЯ %s: %s", m.Name, reason))
		e.appendLogLocked("APS", "warning", "Go Auto-Reroute", fmt.Sprintf("Автообход аварии %s: операции мгновенно переброшены на резервные станки группы %s за %d мкс", m.ID, m.WorkCenterGroup, e.schedule.SolveTimeUs))
	} else {
		m.Status = domain.StatusRunning
		m.FaultReason = ""
		if m.TargetRPM > 0 {
			m.SpindleRPM = m.TargetRPM
		}
		m.FeedRateMmMin = 2400
		m.SpindleLoadPct = 71.0
		m.VibrationMmS = 1.12
		m.TemperatureC = 43.5
		m.HealthScore = 96.0
		m.ToolWearPct = math.Min(m.ToolWearPct, 25.0)

		for i := range e.andonAlerts {
			if e.andonAlerts[i].MachineID == m.ID && !e.andonAlerts[i].Resolved {
				e.andonAlerts[i].Resolved = true
				e.andonAlerts[i].ResolvedBy = "Служба главного механика"
			}
		}
		for i := range e.maintenance {
			if e.maintenance[i].MachineID == m.ID && e.maintenance[i].Type == "EMERGENCY" && e.maintenance[i].Status != "COMPLETED" {
				e.maintenance[i].Status = "COMPLETED"
				e.maintenance[i].CompletedAt = nowClock()
			}
		}

		e.recomputeScheduleLocked("")
		e.appendLogLocked("MES", "success", m.Code, fmt.Sprintf("Станок %s введён в строй после ТО. План цеха перебалансирован за %d мкс", m.Name, e.schedule.SolveTimeUs))
	}

	cp := *m
	e.persistStateLocked()
	e.mu.Unlock()
	e.broadcastSnapshot()
	return &cp, nil
}

func (e *PlantEngine) ExecuteMESAction(in MESActionInput) error {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	if in.Action == "RESOLVE_ANDON" && in.AndonID != "" {
		for i := range e.andonAlerts {
			if e.andonAlerts[i].ID == in.AndonID {
				e.andonAlerts[i].Resolved = true
				e.andonAlerts[i].ResolvedBy = "Мастер смены"
				e.appendLogLocked("MES", "success", e.andonAlerts[i].MachineID, fmt.Sprintf("Вызов e-Andon %s закрыт мастером смены", in.AndonID))
				return nil
			}
		}
	}

	mIdx := -1
	for i := range e.machines {
		if e.machines[i].ID == in.MachineID {
			mIdx = i
			break
		}
	}
	if mIdx == -1 {
		return fmt.Errorf("machine %s not found", in.MachineID)
	}
	m := &e.machines[mIdx]

	switch in.Action {
	case "START_OP":
		m.Status = domain.StatusRunning
		m.FaultReason = ""
		if m.TargetRPM > 0 {
			m.SpindleRPM = m.TargetRPM
		}
		m.SpindleLoadPct = 72.5
		e.recomputeScheduleLocked("")
		e.appendLogLocked("MES", "info", m.Code, fmt.Sprintf("Оператор %s запустил операцию %s по заказу %s", m.OperatorName, m.CurrentOpCode, m.CurrentOrderID))

	case "REPORT_GOOD":
		qty := in.Qty
		if qty <= 0 {
			qty = 10
		}
		m.PartsShift += qty
		for oi := range e.orders {
			if e.orders[oi].ID == m.CurrentOrderID {
				o := &e.orders[oi]
				o.QtyCompleted = min(o.QtyPlanned, o.QtyCompleted+qty)
				if o.Status == "SCHEDULED" || o.Status == "QUEUED" {
					o.Status = "IN_PROGRESS"
				}
				if prod, ok := e.productByID[o.ProductID]; ok {
					e.consumeRawLocked(prod.RawMaterialSKU, float64(qty)*prod.RawQtyPerUnit)
				}
				if o.QtyCompleted >= o.QtyPlanned {
					o.Status = "COMPLETED"
					o.CurrentOpCode = "DONE"
					e.depositFinishedGoodsLocked(*o, qty)
					e.recomputeScheduleLocked("")
					e.appendLogLocked("MES", "success", m.Code, fmt.Sprintf("Заказ %s полностью выполнен (%d/%d шт)! Партия передана на адресный склад ГП", o.ID, o.QtyCompleted, o.QtyPlanned))
				} else {
					e.appendLogLocked("MES", "success", m.Code, fmt.Sprintf("HMI терминал %s: принято +%d годных деталей по заказу %s (%d/%d шт)", m.ID, qty, o.ID, o.QtyCompleted, o.QtyPlanned))
				}
				break
			}
		}

	case "REPORT_SCRAP":
		qty := in.Qty
		if qty <= 0 {
			qty = 1
		}
		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			reason = "DEF-01 Отклонение допуска размера > 0.015 мм"
		}
		m.ScrapShift += qty
		for oi := range e.orders {
			if e.orders[oi].ID == m.CurrentOrderID {
				e.orders[oi].QtyScrap += qty
				e.orders[oi].ActualCostUsd = round2(e.orders[oi].ActualCostUsd + 0.65*float64(qty))
				e.qualityChecks = append([]domain.QualityCheck{{
					ID:          fmt.Sprintf("QMS-%d", 700+len(e.qualityChecks)+1),
					Timestamp:   nowClock(),
					OrderID:     e.orders[oi].ID,
					LotNumber:   e.orders[oi].LotNumber,
					ProductName: e.orders[oi].ProductName,
					OpCode:      m.CurrentOpCode,
					MachineID:   m.ID,
					Inspector:   m.OperatorName + " (HMI ОТК)",
					Parameter:   reason,
					NominalMm:   84.000,
					ToleranceMm: 0.015,
					MeasuredMm:  84.024,
					DeviationMm: 0.024,
					Cpk:         0.86,
					Passed:      false,
				}}, e.qualityChecks...)
				break
			}
		}
		e.appendLogLocked("QMS", "warning", m.Code, fmt.Sprintf("Зафиксирован изолятор брака (%d шт) на %s: %s. Себестоимость скорректирована", qty, m.ID, reason))

	case "REPLACE_TOOL":
		m.ToolWearPct = 2.0
		m.VibrationMmS = 0.88
		m.HealthScore = 98.0
		m.RULHours = 310.0
		for i := range e.warehouse {
			if e.warehouse[i].SKU == "TOOL-SANDVIK-CNMG" && e.warehouse[i].Qty > 1 {
				e.warehouse[i].Qty -= 1
				e.warehouse[i].UpdatedAt = nowClock()
				break
			}
		}
		for i := range e.andonAlerts {
			if e.andonAlerts[i].MachineID == m.ID && e.andonAlerts[i].Category == "ИЗНОС ИНСТРУМЕНТА" {
				e.andonAlerts[i].Resolved = true
				e.andonAlerts[i].ResolvedBy = m.OperatorName
			}
		}
		e.appendLogLocked("MES", "success", m.Code, fmt.Sprintf("Замена режущего инструмента Sandvik на %s завершена (износ 2.0%%, списан 1 компл. со склада WIP-B03)", m.Name))

	case "RAISE_ANDON":
		cat := strings.TrimSpace(in.Reason)
		if cat == "" {
			cat = "ВЫЗОВ НАЛАДЧИКА ЧПУ"
		}
		alert := domain.AndonAlert{
			ID:          fmt.Sprintf("AND-%d", time.Now().UnixMilli()%100000),
			MachineID:   m.ID,
			MachineName: m.Name,
			Severity:    "WARNING",
			Category:    cat,
			Message:     fmt.Sprintf("Сигнал с цехового терминала %s (%s): %s", m.ID, m.OperatorName, cat),
			CreatedAt:   nowClock(),
		}
		e.andonAlerts = append([]domain.AndonAlert{alert}, e.andonAlerts...)
		e.appendLogLocked("MES", "warning", m.Code, fmt.Sprintf("Активирован сигнал e-Andon [%s] на посту %s", cat, m.Name))

	case "SPINDLE_OVERRIDE":
		mult := clamp(in.Override, 0.70, 1.25)
		baseRPM := 14000.0
		if m.WorkCenterGroup == "CNC_TURN" {
			baseRPM = 4200.0
		} else if m.TargetRPM > 0 {
			baseRPM = m.TargetRPM
		}
		m.TargetRPM = round1(baseRPM * mult)
		if m.Status == domain.StatusRunning {
			m.SpindleRPM = m.TargetRPM
		}
		m.FeedRateMmMin = round1(clamp(m.FeedRateMmMin*mult, 300, 19500))
		e.appendLogLocked("SCADA", "info", m.Code, fmt.Sprintf("Коррекция подачи/оборотов ЧПУ %s установлена на %.0f%% (Target %.0f RPM)", m.ID, mult*100, m.TargetRPM))
	}

	return nil
}

func (e *PlantEngine) ExecuteWMSAction(in WMSActionInput) error {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	switch in.Action {
	case "RECEIVE_LOT":
		cellID := defaultStr(in.CellID, "RAW-A01")
		qty := in.Qty
		if qty <= 0 {
			qty = 650
		}
		for i := range e.warehouse {
			if e.warehouse[i].CellID == cellID {
				c := &e.warehouse[i]
				c.Qty = round1(math.Min(c.Capacity, c.Qty+qty))
				c.LotNumber = fmt.Sprintf("LOT-IN-%d", time.Now().Unix()%10000)
				c.UpdatedAt = nowClock()
				e.appendLogLocked("WMS", "success", c.CellID, fmt.Sprintf("Приёмка партии %s: +%.0f %s (%s) размещено в ячейку %s по штрихкоду DataMatrix", c.LotNumber, qty, c.Unit, c.MaterialName, c.CellID))
				return nil
			}
		}

	case "DISPATCH_AGV":
		fromCell := defaultStr(in.CellID, "RAW-A01")
		toMachine := defaultStr(in.TargetMachine, "CNC-01")
		agv := &e.agvs[0]
		agv.FromNode = fromCell
		agv.ToNode = toMachine
		agv.Status = "MOVING"
		agv.ProgressPct = 18
		agv.CargoLabel = fmt.Sprintf("Задание WMS: %s → %s", fromCell, toMachine)
		e.appendLogLocked("WMS", "info", agv.ID, fmt.Sprintf("Робот-тележка %s направлен по маршруту %s → %s с тарой заготовок", agv.Name, fromCell, toMachine))

	case "SHIP_TRUCK":
		plate := strings.TrimSpace(in.TruckPlate)
		if plate == "" {
			plate = fmt.Sprintf("01 %d UZB", 410+len(e.shipments)*17)
		}
		cust := defaultStr(strings.TrimSpace(in.Customer), "АО «Ташкентский Электромеханический Завод»")
		lot := "LOT-UZ-260841"
		ordID := "ORD-2401"
		if len(e.orders) > 0 {
			ordID = e.orders[0].ID
			lot = e.orders[0].LotNumber
		}
		for i := range e.warehouse {
			if e.warehouse[i].Zone == "FG" && e.warehouse[i].Qty >= 24 {
				e.warehouse[i].Qty -= 24
				e.warehouse[i].ReservedQty = math.Max(0, e.warehouse[i].ReservedQty-24)
				e.warehouse[i].UpdatedAt = nowClock()
				lot = e.warehouse[i].LotNumber
				break
			}
		}
		shp := domain.ShipmentManifest{
			ID:           fmt.Sprintf("SHP-%d", 9043+len(e.shipments)),
			TruckPlate:   plate,
			Carrier:      "Uzbekistan Industrial Logistics",
			Customer:     cust,
			OrderID:      ordID,
			LotNumber:    lot,
			Pallets:      6,
			WeightKg:     3840,
			Dock:         "ДОК №1",
			Status:       "SEALED_EN_ROUTE",
			DispatchedAt: nowClock(),
		}
		e.shipments = append([]domain.ShipmentManifest{shp}, e.shipments...)
		e.erpSyncLog = append([]domain.ERPSyncRecord{{
			ID:        fmt.Sprintf("ERP-%d", 500+len(e.erpSyncLog)+1),
			Timestamp: nowClock(),
			Direction: "PROMSYS → 1C:ERP",
			System:    "1C:ERP УП 2.5",
			DocType:   "РеализацияТоваровТТН",
			DocNumber: "ТТН-" + shp.ID,
			Summary:   fmt.Sprintf("Отгружена фура %s (%s, 6 паллет / 3 840 кг)", plate, cust),
			LatencyMs: 31,
			Status:    "SYNCED",
		}}, e.erpSyncLog...)
		e.appendLogLocked("WMS", "success", "Dock Gate #1", fmt.Sprintf("Фура %s опломбирована (партия %s, 6 паллет). Электронная ТТН выгружена в 1C:ERP", plate, lot))
	}

	return nil
}

func (e *PlantEngine) RunInspection(in InspectInput) domain.QualityCheck {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	ord := e.orders[0]
	for _, o := range e.orders {
		if o.ID == in.OrderID {
			ord = o
			break
		}
	}
	prod, ok := e.productByID[ord.ProductID]
	if !ok {
		prod = e.products[0]
	}
	step := prod.Operations[len(prod.Operations)-1]

	dev := (e.rng.Float64() - 0.48) * step.ToleranceMm * 0.72
	passed := true
	cpk := round2(1.58 + e.rng.Float64()*0.38)
	if in.ForceFail {
		dev = step.ToleranceMm * 1.45
		passed = false
		cpk = 0.81
	}

	meas := round3(step.NominalDimMm + dev)
	dev = round3(meas - step.NominalDimMm)

	qc := domain.QualityCheck{
		ID:          fmt.Sprintf("QMS-%d", 700+len(e.qualityChecks)+1),
		Timestamp:   nowClock(),
		OrderID:     ord.ID,
		LotNumber:   ord.LotNumber,
		ProductName: ord.ProductName,
		OpCode:      step.OpCode,
		MachineID:   "CMM-01",
		Inspector:   "ZEISS Contura G2 Auto-Probe",
		Parameter:   step.Title,
		NominalMm:   step.NominalDimMm,
		ToleranceMm: step.ToleranceMm,
		MeasuredMm:  meas,
		DeviationMm: dev,
		Cpk:         cpk,
		Passed:      passed,
	}

	e.qualityChecks = append([]domain.QualityCheck{qc}, e.qualityChecks...)
	if len(e.qualityChecks) > 30 {
		e.qualityChecks = e.qualityChecks[:30]
	}

	if passed {
		e.appendLogLocked("QMS", "success", "CMM-01", fmt.Sprintf("Протокол КИМ %s (%s): размер %.3f мм (допуск ±%.3f мм, Cpk %.2f) — ГОДЕН", qc.ID, ord.ID, meas, step.ToleranceMm, cpk))
	} else {
		e.appendLogLocked("QMS", "warning", "CMM-01", fmt.Sprintf("ОТКЛОНЕНИЕ КИМ %s (%s): размер %.3f мм вышел за допуск ±%.3f мм — партия на удержании", qc.ID, ord.ID, meas, step.ToleranceMm))
	}

	return qc
}

func (e *PlantEngine) SyncERP() domain.ERPSyncRecord {
	e.mu.Lock()
	defer func() {
		e.persistStateLocked()
		e.mu.Unlock()
		e.broadcastSnapshot()
	}()

	rec := domain.ERPSyncRecord{
		ID:        fmt.Sprintf("ERP-%d", 500+len(e.erpSyncLog)+1),
		Timestamp: nowClock(),
		Direction: "PROMSYS ↔ 1C:ERP",
		System:    "1C:ERP УП 2.5",
		DocType:   "СинхронизацияСмены",
		DocNumber: fmt.Sprintf("SYNC-%d", time.Now().Unix()%10000),
		Summary:   fmt.Sprintf("Выгружена выработка %d заказов, себестоимость партий, остатки 11 ячеек WMS и отчёт OEE", len(e.orders)),
		LatencyMs: 27 + e.rng.Intn(18),
		Status:    "SYNCED",
	}
	e.erpSyncLog = append([]domain.ERPSyncRecord{rec}, e.erpSyncLog...)
	e.appendLogLocked("ERP", "success", "1C REST Bridge", fmt.Sprintf("Двусторонняя сверка с 1C:ERP УП 2.5 завершена за %d мс (расхождений 0)", rec.LatencyMs))
	return rec
}

func (e *PlantEngine) GetTraceability(query string) domain.TraceabilityPassport {
	e.mu.RLock()
	defer e.mu.RUnlock()

	q := strings.TrimSpace(strings.ToUpper(query))
	ord := e.orders[0]
	for _, o := range e.orders {
		if strings.ToUpper(o.ID) == q || strings.ToUpper(o.LotNumber) == q || strings.ToUpper(o.ERPRef) == q {
			ord = o
			break
		}
	}

	prod, ok := e.productByID[ord.ProductID]
	if !ok {
		prod = e.products[0]
	}

	var rawCell *domain.WarehouseCell
	for i := range e.warehouse {
		if e.warehouse[i].SKU == prod.RawMaterialSKU {
			cp := e.warehouse[i]
			rawCell = &cp
			break
		}
	}

	var ops []domain.GanttTask
	for _, t := range e.schedule.Tasks {
		if t.OrderID == ord.ID {
			ops = append(ops, t)
		}
	}

	var qcs []domain.QualityCheck
	for _, c := range e.qualityChecks {
		if c.OrderID == ord.ID || c.LotNumber == ord.LotNumber {
			qcs = append(qcs, c)
		}
	}

	var shp *domain.ShipmentManifest
	for i := range e.shipments {
		if e.shipments[i].OrderID == ord.ID || e.shipments[i].LotNumber == ord.LotNumber {
			cp := e.shipments[i]
			shp = &cp
			break
		}
	}

	chain := []domain.TraceNode{
		{
			Step: "01", Stage: "1C:ERP ЗАКАЗ И ЭКОНОМИКА", Title: fmt.Sprintf("Заказ %s (%s)", ord.ID, ord.ERPRef),
			Timestamp: ord.CreatedAt, Status: "VERIFIED",
			Details: map[string]string{
				"Заказчик":        ord.Customer,
				"Объём / Чертёж": fmt.Sprintf("%d шт · %s", ord.QtyPlanned, prod.DrawingNumber),
				"Себестоимость":  fmt.Sprintf("$%.2f факт (план $%.2f · маржа %.1f%%)", ord.ActualCostUsd, ord.PlannedCostUsd, ord.MarginPct),
			},
		},
		{
			Step: "02", Stage: "WMS ПЛАВКА СЫРЬЯ", Title: fmt.Sprintf("%s · %s", prod.MaterialSpec, ord.HeatCert),
			Timestamp: ord.CreatedAt, Status: "VERIFIED",
			Details: map[string]string{
				"Код материала": prod.RawMaterialSKU,
				"Ячейка хранения": func() string {
					if rawCell != nil {
						return rawCell.CellID
					}
					return "RAW-A01"
				}(),
				"Норма расхода": fmt.Sprintf("%.1f %s/изд.", prod.RawQtyPerUnit, prod.RawUnit),
			},
		},
	}

	for idx, step := range prod.Operations {
		machLabel := step.WorkCenterGroup
		for _, t := range ops {
			if t.OpCode == step.OpCode {
				machLabel = fmt.Sprintf("%s (%s)", t.MachineName, t.MachineID)
				break
			}
		}
		chain = append(chain, domain.TraceNode{
			Step:      fmt.Sprintf("0%d", idx+3),
			Stage:     "MES ОПЕРАЦИЯ " + step.OpCode,
			Title:     step.Title,
			Timestamp: nowClock(),
			Status:    ord.Status,
			Details: map[string]string{
				"Рабочий центр":    machLabel,
				"Такт по норме":    fmt.Sprintf("%.0f сек", step.BaseCycleSec),
				"Номинал / Допуск": fmt.Sprintf("%.3f ± %.3f мм", step.NominalDimMm, step.ToleranceMm),
			},
		})
	}

	qcStatus := "PASSED"
	qcSummary := "3D КИМ ZEISS Contura · Cpk >= 1.67 · Годен"
	if len(qcs) > 0 {
		if !qcs[0].Passed {
			qcStatus = "HOLD"
		}
		qcSummary = fmt.Sprintf("Замер %.3f мм (откл. %+.3f мм, Cpk %.2f)", qcs[0].MeasuredMm, qcs[0].DeviationMm, qcs[0].Cpk)
	}
	chain = append(chain, domain.TraceNode{
		Step:      fmt.Sprintf("0%d", len(chain)+1),
		Stage:     "QMS ПАСПОРТ ОТК",
		Title:     "Выходной инструментальный контроль и электронная подпись ОТК",
		Timestamp: nowClock(),
		Status:    qcStatus,
		Details:   map[string]string{"Партия DataMatrix": ord.LotNumber, "Результат замера": qcSummary, "Выход годных": fmt.Sprintf("%d из %d шт", ord.QtyCompleted, ord.QtyPlanned)},
	})

	return domain.TraceabilityPassport{
		PassportID:    "PASS-" + ord.LotNumber,
		GeneratedAt:   nowClock(),
		Order:         ord,
		Product:       prod,
		RawCell:       rawCell,
		ScheduledOps:  ops,
		QualityChecks: qcs,
		Shipment:      shp,
		Chain:         chain,
	}
}

// ExportOrdersCSV generates an Excel-ready UTF-8 BOM CSV of all production orders & unit economics.
func (e *PlantEngine) ExportOrdersCSV() []byte {
	snap := e.Snapshot()
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM for Microsoft Excel Cyrillic compatibility

	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{
		"Код заказа", "Документ 1C:ERP", "Заказчик", "Код изделия", "Наименование",
		"Партия (Lot)", "Сертификат плавки", "Приоритет", "План (шт)", "Годных (шт)",
		"Брак (шт)", "Статус", "Себестоимость план ($)", "Себестоимость факт ($)", "Маржинальность (%)", "В срок",
	})

	for _, o := range snap.Orders {
		onTimeStr := "ДА"
		if !o.OnTime {
			onTimeStr = "РИСК"
		}
		_ = w.Write([]string{
			o.ID, o.ERPRef, o.Customer, o.ProductID, o.ProductName,
			o.LotNumber, o.HeatCert, o.Priority,
			strconv.Itoa(o.QtyPlanned), strconv.Itoa(o.QtyCompleted), strconv.Itoa(o.QtyScrap),
			o.Status,
			fmt.Sprintf("%.2f", o.PlannedCostUsd),
			fmt.Sprintf("%.2f", o.ActualCostUsd),
			fmt.Sprintf("%.1f", o.MarginPct),
			onTimeStr,
		})
	}
	w.Flush()
	return buf.Bytes()
}

// ExportShiftReportCSV generates a machine-by-machine shift OEE & energy CSV report.
func (e *PlantEngine) ExportShiftReportCSV() []byte {
	snap := e.Snapshot()
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{
		"Код поста", "Оборудование", "Участок", "Протокол ПЛК", "Статус", "Оператор",
		"OEE (%)", "Доступность (%)", "Производительность (%)", "Качество (%)",
		"Выпуск смены (шт)", "Брак (шт)", "Энергия смены (кВт·ч)", "Вибрация (мм/с)", "Ресурс RUL (ч)",
	})

	for _, m := range snap.Machines {
		_ = w.Write([]string{
			m.ID, m.Name, m.Department, m.Protocol, string(m.Status), m.OperatorName,
			fmt.Sprintf("%.1f", m.OEE), fmt.Sprintf("%.1f", m.Availability),
			fmt.Sprintf("%.1f", m.Performance), fmt.Sprintf("%.1f", m.Quality),
			strconv.Itoa(m.PartsShift), strconv.Itoa(m.ScrapShift),
			fmt.Sprintf("%.1f", m.EnergyKWhShift), fmt.Sprintf("%.2f", m.VibrationMmS),
			fmt.Sprintf("%.0f", m.RULHours),
		})
	}
	w.Flush()
	return buf.Bytes()
}

// FormatPrometheusMetrics exposes real industrial & runtime metrics in Prometheus text format.
func (e *PlantEngine) FormatPrometheusMetrics() string {
	snap := e.Snapshot()
	var sb strings.Builder

	sb.WriteString("# HELP promsys_plant_oee_percent Current plant-wide OEE percentage\n")
	sb.WriteString("# TYPE promsys_plant_oee_percent gauge\n")
	fmt.Fprintf(&sb, "promsys_plant_oee_percent %.2f\n", snap.KPIs.PlantOEE)

	sb.WriteString("# HELP promsys_aps_solve_microseconds Last Go APS solver execution latency in microseconds\n")
	sb.WriteString("# TYPE promsys_aps_solve_microseconds gauge\n")
	fmt.Fprintf(&sb, "promsys_aps_solve_microseconds %d\n", snap.Schedule.SolveTimeUs)

	sb.WriteString("# HELP promsys_plant_power_kw Current total shopfloor electrical load in kW\n")
	sb.WriteString("# TYPE promsys_plant_power_kw gauge\n")
	fmt.Fprintf(&sb, "promsys_plant_power_kw %.2f\n", snap.Energy.CurrentLoadKW)

	sb.WriteString("# HELP promsys_http_api_requests_total Total HTTP API calls processed by Go engine\n")
	sb.WriteString("# TYPE promsys_http_api_requests_total counter\n")
	fmt.Fprintf(&sb, "promsys_http_api_requests_total %d\n", snap.Runtime.TotalAPICalls)

	sb.WriteString("# HELP promsys_machine_oee_percent Individual machine OEE percentage\n")
	sb.WriteString("# TYPE promsys_machine_oee_percent gauge\n")
	for _, m := range snap.Machines {
		fmt.Fprintf(&sb, "promsys_machine_oee_percent{machine=%q,group=%q,status=%q} %.2f\n", m.ID, m.WorkCenterGroup, m.Status, m.OEE)
	}

	sb.WriteString("# HELP promsys_machine_vibration_mms Machine spindle RMS vibration velocity mm/s\n")
	sb.WriteString("# TYPE promsys_machine_vibration_mms gauge\n")
	for _, m := range snap.Machines {
		fmt.Fprintf(&sb, "promsys_machine_vibration_mms{machine=%q} %.3f\n", m.ID, m.VibrationMmS)
	}

	return sb.String()
}

func (e *PlantEngine) SubmitPilotLead(in domain.PilotLead) domain.PilotLead {
	e.mu.Lock()
	lead := domain.PilotLead{
		TicketID:   fmt.Sprintf("PS-%d", 4100+len(e.pilotLeads)*7+(int(time.Now().Unix())%800)),
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
		PlantName:  strings.TrimSpace(in.PlantName),
		PlantScale: strings.TrimSpace(in.PlantScale),
		ERPStack:   strings.TrimSpace(in.ERPStack),
		Phone:      strings.TrimSpace(in.Phone),
		Email:      strings.TrimSpace(in.Email),
		Notes:      strings.TrimSpace(in.Notes),
	}
	e.pilotLeads = append([]domain.PilotLead{lead}, e.pilotLeads...)
	e.appendLogLocked("ERP", "success", "Pilot Desk", fmt.Sprintf("Зарегистрирована заявка на аудит #%s (%s, контур %s)", lead.TicketID, defaultStr(lead.PlantName, "Промышленное предприятие"), defaultStr(lead.ERPStack, "1C:ERP")))
	_ = e.store.SaveJSON("pilot_leads.json", e.pilotLeads)
	e.persistStateLocked()
	e.mu.Unlock()
	e.broadcastSnapshot()
	return lead
}

func (e *PlantEngine) ResetDemo() domain.PlantSnapshot {
	e.mu.Lock()
	_ = e.store.Delete(stateSnapshotFile)
	e.initSeedState()
	e.appendLogLocked("MES", "info", "System Supervisor", "Демо-стенд сброшен к эталонному состоянию смены")
	e.persistStateLocked()
	e.mu.Unlock()
	e.broadcastSnapshot()
	return e.Snapshot()
}

func (e *PlantEngine) consumeRawLocked(sku string, amount float64) {
	for i := range e.warehouse {
		if e.warehouse[i].SKU == sku {
			e.warehouse[i].Qty = round1(math.Max(50, e.warehouse[i].Qty-amount))
			e.warehouse[i].ReservedQty = round1(math.Max(0, e.warehouse[i].ReservedQty-amount))
			e.warehouse[i].UpdatedAt = nowClock()
			return
		}
	}
}

func (e *PlantEngine) depositFinishedGoodsLocked(ord domain.WorkOrder, qty int) {
	for i := range e.warehouse {
		if e.warehouse[i].Zone == "FG" && e.warehouse[i].SKU == ord.ProductID {
			e.warehouse[i].Qty = round1(math.Min(e.warehouse[i].Capacity, e.warehouse[i].Qty+float64(qty)))
			e.warehouse[i].LotNumber = ord.LotNumber
			e.warehouse[i].UpdatedAt = nowClock()
			return
		}
	}
}

func (e *PlantEngine) hasOpenAndonLocked(machineID, category string) bool {
	for _, a := range e.andonAlerts {
		if a.MachineID == machineID && a.Category == category && !a.Resolved {
			return true
		}
	}
	return false
}

func (e *PlantEngine) appendLogLocked(subsystem, severity, actor, msg string) {
	e.nextEventID++
	entry := domain.EventLog{
		ID:        e.nextEventID,
		Timestamp: nowClock(),
		Subsystem: subsystem,
		Severity:  severity,
		Actor:     actor,
		Message:   msg,
	}
	e.eventLogs = append([]domain.EventLog{entry}, e.eventLogs...)
	if len(e.eventLogs) > 50 {
		e.eventLogs = e.eventLogs[:50]
	}
}

func nowClock() string {
	return time.Now().Format("15:04:05")
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

func defaultStr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
