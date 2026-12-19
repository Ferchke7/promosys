package engine

import (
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

	// Fault CNC-01 and verify zero scheduled tasks remain on CNC-01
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

func TestOrderCreationMESExecutionAndTraceability(t *testing.T) {
	p := NewPlantEngine(t.TempDir())

	ord, err := p.CreateOrder(CreateOrderInput{
		Customer:     "АО Алмалыкский ГМК",
		ProductID:    "PRD-101",
		Priority:     "P0",
		QtyPlanned:   40,
		DueOffsetMin: 180,
	})
	if err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}
	if ord.ID == "" || ord.LotNumber == "" {
		t.Fatal("expected generated order ID and lot number")
	}

	// Execute MES operator HMI report good parts
	if err := p.ExecuteMESAction(MESActionInput{
		MachineID: "CNC-01",
		Action:    "REPORT_GOOD",
		Qty:       15,
	}); err != nil {
		t.Fatalf("ExecuteMESAction failed: %v", err)
	}

	// Run QMS CMM inspection
	qc := p.RunInspection(InspectInput{OrderID: ord.ID})
	if !qc.Passed {
		t.Fatalf("expected CMM inspection pass, got %+v", qc)
	}

	// Verify Traceability Passport
	passport := p.GetTraceability(ord.ID)
	if passport.Order.ID != ord.ID {
		t.Fatalf("expected passport order %s, got %s", ord.ID, passport.Order.ID)
	}
	if len(passport.Chain) < 4 {
		t.Fatalf("expected full genealogy chain, got %d nodes", len(passport.Chain))
	}

	// Verify Pilot Lead submission
	lead := p.SubmitPilotLead(domain.PilotLead{
		PlantName:  "Ташкентский Механический Завод",
		PlantScale: "6—20 LINES",
		ERPStack:   "1C:ERP",
		Phone:      "+998 90 123 45 67",
	})
	if lead.TicketID == "" {
		t.Fatal("expected generated pilot ticket ID")
	}
}
