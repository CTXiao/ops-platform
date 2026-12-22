package runtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestExecutionJSONContractKeys(t *testing.T) {
	now := time.Now().UTC()
	value := Execution{
		ID: "exec-1", NodeType: "execution", Type: "inspection", Title: "demo", Status: StatusRunning,
		CreatedAt: now, Operator: "alice", TargetObject: "server-1",
		Stages: []*Stage{{
			ID: "stage-1", ParentID: "exec-1", NodeType: "stage", Name: "执行", Status: StatusRunning,
			Tasks: []*Task{{
				ID: "task-1", ParentID: "stage-1", NodeType: "task", Name: "任务", Status: StatusRunning,
				Actions: []*Action{{ID: "action-1", ParentID: "task-1", NodeType: "action", Name: "准备", Status: StatusRunning}},
			}},
		}},
	}
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var execution map[string]any
	if err := json.Unmarshal(raw, &execution); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"id", "parent_id", "node_type", "type", "title", "status", "progress", "created_at", "started_at", "finished_at", "heartbeat_at", "stuck", "retry_count", "operator", "target_object", "audit_id", "output_summary", "output_ref", "error_code", "error_message", "stages"} {
		if _, ok := execution[key]; !ok {
			t.Fatalf("execution missing key %q: %s", key, raw)
		}
	}
	stage := execution["stages"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "parent_id", "node_type", "name", "status", "progress", "started_at", "finished_at", "heartbeat_at", "stuck", "retry_count", "operator", "target_object", "audit_id", "output_summary", "output_ref", "error_code", "error_message", "tasks"} {
		if _, ok := stage[key]; !ok {
			t.Fatalf("stage missing key %q: %s", key, raw)
		}
	}
	task := stage["tasks"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "parent_id", "node_type", "name", "status", "progress", "capability_id", "mode", "started_at", "finished_at", "heartbeat_at", "stuck", "retry_count", "operator", "target_object", "audit_id", "output_summary", "output_ref", "error_code", "error_message", "actions"} {
		if _, ok := task[key]; !ok {
			t.Fatalf("task missing key %q: %s", key, raw)
		}
	}
	action := task["actions"].([]any)[0].(map[string]any)
	for _, key := range []string{"id", "parent_id", "node_type", "name", "status", "progress", "output_summary", "output_ref", "error_code", "error_message", "retry_count", "audit_id", "started_at", "finished_at", "heartbeat_at", "stuck", "operator", "target_object"} {
		if _, ok := action[key]; !ok {
			t.Fatalf("action missing key %q: %s", key, raw)
		}
	}
}
