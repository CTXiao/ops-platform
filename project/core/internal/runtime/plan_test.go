package runtime

import (
	"context"
	"strings"
	"testing"
)

func TestCreateExecutionPlanOrdersStages(t *testing.T) {
	engine := NewEngine()
	created, err := engine.CreateExecutionPlan(context.Background(), CreateOptions{Type: "discovery", Title: "discover"}, []PlanStep{
		{Name: "1 os -> server", CapabilityID: "os.inventory"},
		{Name: "2 server -> rack", CapabilityID: "facility.bind"},
	})
	if err != nil {
		t.Fatalf("CreateExecutionPlan: %v", err)
	}
	if len(created.Stages) != 2 {
		t.Fatalf("stages = %d", len(created.Stages))
	}
	if !strings.HasSuffix(created.Stages[0].ID, ":stage-1") || !strings.HasSuffix(created.Stages[1].ID, ":stage-2") {
		t.Fatalf("stage order = %s, %s", created.Stages[0].ID, created.Stages[1].ID)
	}
	if created.Stages[0].Tasks[0].CapabilityID != "os.inventory" || created.Stages[1].Tasks[0].CapabilityID != "facility.bind" {
		t.Fatalf("capabilities = %s, %s", created.Stages[0].Tasks[0].CapabilityID, created.Stages[1].Tasks[0].CapabilityID)
	}
	if created.Stages[0].ParentID != created.ID {
		t.Fatalf("stage parent = %q", created.Stages[0].ParentID)
	}
}
