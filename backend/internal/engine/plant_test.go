package engine

import (
	"strings"
	"sync"
	"testing"

	"github.com/Ferchke7/promosys/backend/internal/domain"
)

func TestAPSSolverOutperformsFIFOAndRespectsFaults(t *testing.T) {
	p := NewPlantEngine(t.TempDir())
	snap := p.Snapshot()

	if len(snap.Schedule.Tasks) == 0 {
		t.Fatal("expected non-empty scheduled tasks")
	}
	if snap.Schedule.TotalSetupMin >= snap.Schedule.FifoSetupMin {
		t.Fatalf("expected PROMSYS_CP setup (%d) < FIFO setup (%d)", snap.Schedule.TotalSetupMin, snap.Schedule.FifoSetupMin)
	}

	faultTrue := true
	_, err := p.ToggleMachineFault(MachineFaultInput{
		MachineID: "CNC-01",
		Fault:     &faultTrue,
		Reason:    "Spindle overtemp test",
	})
	if err != nil {
		t.Fatalf("ToggleMachineFault failed: %v", err)
	}

	snapAfter := p.Snapshot()
	for _, task := range snapAfter.Schedule.Tasks {
		if task.MachineID == "CNC-01" {
			t.Fatalf("faulted machine CNC-01 still assigned task %s", task.TaskID)
		}
	}
}

func TestAtomicPersistenceRestoresAcrossEngineRestart(t *testing.T) {
	dir := t.TempDir()
	p1 := NewPlantEngine(dir)

	bom, err := p1.CreateProductBOM(CreateBOMInput{
		DrawingNumber:   "УЗ-999.01",
		Name:            "Фланец высокого давления Ду200",
		MaterialSpec:    "Сталь 09Г2С",
		RawMaterialSKU:  "MAT-STEEL-09G2S",
		RawQtyPerUnit:   8.0,
		MaterialCostUsd: 19.50,
		TargetPriceUsd:  62.00,
	})
	if err != nil {
		t.Fatalf("CreateProductBOM failed: %v", err)
	}

	ord, err := p1.CreateOrder(CreateOrderInput{
		Customer:     "АО Узтрансгаз",
		ProductID:    bom.ID,
		Priority:     "P0",
		QtyPlanned:   55,
		DueOffsetMin: 200,
	})
	if err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}

	// Boot a second engine instance on the same directory and verify state survived!
	p2 := NewPlantEngine(dir)
	snap2 := p2.Snapshot()

	foundOrder := false
	for _, o := range snap2.Orders {
		if o.ID == ord.ID && o.Customer == "АО Узтрансгаз" {
			foundOrder = true
			break
		}
	}
	if !foundOrder {
		t.Fatalf("expected order %s to survive disk restart", ord.ID)
	}
}

func TestCMMSCSVExportsPrometheusAndConcurrency(t *testing.T) {
	p := NewPlantEngine(t.TempDir())

	// CMMS create & complete repair
	if err := p.ExecuteCMMSAction(CMMSActionInput{
		Action:    "CREATE_TICKET",
		MachineID: "CNC-03",
		Title:     "Замена подшипника шпинделя",
	}); err != nil {
		t.Fatalf("CMMS CREATE_TICKET failed: %v", err)
	}
	snap := p.Snapshot()
	if err := p.ExecuteCMMSAction(CMMSActionInput{
		Action:   "COMPLETE_REPAIR",
		TicketID: snap.Maintenance[0].ID,
	}); err != nil {
		t.Fatalf("CMMS COMPLETE_REPAIR failed: %v", err)
	}

	// Verify CSV & Prometheus exports
	ordersCSV := string(p.ExportOrdersCSV())
	if !strings.Contains(ordersCSV, "ORD-2401") {
		t.Fatal("expected ORD-2401 in exported CSV")
	}
	shiftCSV := string(p.ExportShiftReportCSV())
	if !strings.Contains(shiftCSV, "DMG MORI") {
		t.Fatal("expected DMG MORI in exported shift report CSV")
	}
	prom := p.FormatPrometheusMetrics()
	if !strings.Contains(prom, "promsys_plant_oee_percent") {
		t.Fatal("expected Prometheus metrics header")
	}

	// Concurrent stress test (-race safe)
	var wg sync.WaitGroup
	for g := 0; g < 12; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = p.Snapshot()
			_ = p.ExecuteMESAction(MESActionInput{
				MachineID: "CNC-02",
				Action:    "REPORT_GOOD",
				Qty:       2,
			})
			_ = p.SubmitPilotLead(domain.PilotLead{
				PlantName: "Concurrent Plant",
				Phone:     "+998900000000",
			})
		}(g)
	}
	wg.Wait()
}
