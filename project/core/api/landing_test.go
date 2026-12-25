package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func landingTestRegistry() *registry.Registry {
	return &registry.Registry{
		Nodes: map[string]*registry.Node{
			"server.bmc":    {ID: "server.bmc", ObjectTypes: []registry.ObjectTypeRef{{Name: "server", DisplayName: "服务器", ModuleID: "server.bmc", Match: &registry.ObjectTypeMatch{Signals: []string{"bmc", "ipmi", "server"}}}}},
			"os":            {ID: "os", ObjectTypes: []registry.ObjectTypeRef{{Name: "os", DisplayName: "操作系统", ModuleID: "os", Match: &registry.ObjectTypeMatch{Signals: []string{"os", "ssh", "linux", "winrm"}}}}},
			"service.mysql": {ID: "service.mysql", ObjectTypes: []registry.ObjectTypeRef{{Name: "mysql", DisplayName: "MySQL 实例", ModuleID: "service.mysql", Match: &registry.ObjectTypeMatch{Signals: []string{"mysql"}}}}},
			"system":        {ID: "system", Kind: "service", Title: "System"},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions: map[string]*registry.FunctionRef{
			"system.credential.test":  {ID: "system.credential.test", Title: "校验凭据引用", ModuleID: "system", SideEffect: "read", Handler: registry.FunctionHandler{Type: "core", ID: "system.credential.test"}},
			"system.object.query":     {ID: "system.object.query", Title: "查询对象", ModuleID: "system", SideEffect: "read", Handler: registry.FunctionHandler{Type: "core", ID: "system.object.query"}},
			"system.baseline.list":    {ID: "system.baseline.list", Title: "查询基线", ModuleID: "system", SideEffect: "read", Handler: registry.FunctionHandler{Type: "core", ID: "system.baseline.list"}},
			"system.baseline.confirm": {ID: "system.baseline.confirm", Title: "确认基线", ModuleID: "system", SideEffect: "write", Handler: registry.FunctionHandler{Type: "core", ID: "system.baseline.confirm"}},
		},
	}
}

func landingTestServer(t *testing.T) (http.Handler, *store.MemoryStore, *runtime.Engine, *registry.Registry) {
	t.Helper()
	memory := store.NewMemoryStore()
	ctx := context.Background()
	for _, name := range []string{"project", "credential", "target", "baseline", "server", "os", "mysql", "kafka"} {
		if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: name, DisplayName: name, CreatedAt: time.Now().UTC()}); err != nil {
			t.Fatalf("object type %s: %v", name, err)
		}
	}
	reg := landingTestRegistry()
	engine := runtime.NewEngine(memory)
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithLanding(memory))
	return handler, memory, engine, reg
}

func apiJSON(t *testing.T, handler http.Handler, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
	payload := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec, payload
}

func addEvidenceAPI(t *testing.T, handler http.Handler, projectID, address string, signals []string, observed time.Time) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"address": address, "source": "fixture-observer", "signals": signals, "observed_at": observed.UTC().Format(time.RFC3339), "facts": map[string]any{"port": 443}})
	rec, payload := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+projectID+"/evidence", string(body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("add evidence %s: %d %v", address, rec.Code, payload)
	}
}

func refreshAPI(t *testing.T, handler http.Handler, projectID string) LandingOverview {
	t.Helper()
	rec, payload := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+projectID+"/refreshes", `{}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("refresh: %d %s", rec.Code, rec.Body.String())
	}
	raw, _ := json.Marshal(payload["overview"])
	var overview LandingOverview
	if err := json.Unmarshal(raw, &overview); err != nil {
		t.Fatalf("decode overview: %v", err)
	}
	return overview
}

func candidateByAddress(t *testing.T, handler http.Handler, projectID, address string) CandidateView {
	t.Helper()
	rec, payload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/"+projectID+"/candidates", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list candidates: %d %s", rec.Code, rec.Body.String())
	}
	raw, _ := json.Marshal(payload["items"])
	var items []CandidateView
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("decode candidates: %v", err)
	}
	for _, item := range items {
		if item.Address == address {
			return item
		}
	}
	t.Fatalf("candidate %s not found in %+v", address, items)
	return CandidateView{}
}

func confirmCandidateAPI(t *testing.T, handler http.Handler, projectID, candidateID string) CandidateView {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"project_id": projectID, "status": "confirmed"})
	rec, payload := apiJSON(t, handler, http.MethodPatch, "/api/v1/candidates/"+candidateID, string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm %s: %d %s", candidateID, rec.Code, rec.Body.String())
	}
	raw, _ := json.Marshal(payload["candidate"])
	var view CandidateView
	if err := json.Unmarshal(raw, &view); err != nil {
		t.Fatalf("decode confirmed candidate: %v", err)
	}
	return view
}

func addBaseline(t *testing.T, memory *store.MemoryStore, projectID, objectType string) {
	t.Helper()
	assets, _ := memory.ListAssets(context.Background(), objectType)
	var resourceID string
	for _, asset := range assets {
		if asset.ProjectID == projectID {
			resourceID = asset.ID
		}
	}
	if resourceID == "" {
		t.Fatalf("resource %s not landed", objectType)
	}
	now := time.Now().UTC()
	if err := memory.UpsertAsset(context.Background(), storage.Asset{ProjectID: projectID, ObjectType: "baseline", IdentityKey: resourceID, Name: "baseline-" + resourceID, Labels: map[string]string{"project_id": projectID, "object_id": resourceID}, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("seed baseline: %v", err)
	}
}

func TestProjectLandingEvidenceDrivenLifecycle(t *testing.T) {
	handler, memory, engine, reg := landingTestServer(t)
	now := time.Now().UTC()
	rec, created := apiJSON(t, handler, http.MethodPost, "/api/v1/projects", `{"name":"互联区接维","code":"LANDING-1","owner":"ops","customer":"customer-a"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create project: %d %s", rec.Code, rec.Body.String())
	}
	rawProject, _ := json.Marshal(created["project"])
	var project storage.Asset
	if err := json.Unmarshal(rawProject, &project); err != nil {
		t.Fatalf("decode project: %v", err)
	}
	pid := project.ID
	if pid == "" || project.ProjectID != pid || project.ObjectType != "project" {
		t.Fatalf("project identity not self-scoped: %+v", project)
	}

	getOverview := func() LandingOverview {
		rec, payload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/"+pid+"/landing", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("get landing: %d %s", rec.Code, rec.Body.String())
		}
		raw, _ := json.Marshal(payload)
		var overview LandingOverview
		_ = json.Unmarshal(raw, &overview)
		return overview
	}
	if overview := getOverview(); overview.Status != "initialization" || overview.Readiness.Configured {
		t.Fatalf("new project status = %+v", overview)
	}
	// Access configuration is project foundation data: register references directly for this fixture.
	for _, item := range []storage.Asset{
		{ID: "cred-1", ProjectID: pid, ObjectType: "credential", IdentityKey: pid + ":ssh", Name: "ssh", Labels: map[string]string{"project_id": pid, "secret_ref": "ref://demo"}, CreatedAt: now, UpdatedAt: now},
		{ID: "target-1", ProjectID: pid, ObjectType: "target", IdentityKey: pid + ":10.0.0.0/24", Name: "10.0.0.0/24", Labels: map[string]string{"project_id": pid}, CreatedAt: now, UpdatedAt: now},
	} {
		if err := memory.UpsertAsset(context.Background(), item); err != nil {
			t.Fatalf("seed config: %v", err)
		}
	}
	if overview := getOverview(); overview.Status != "seeding" || !overview.Readiness.Configured {
		t.Fatalf("configured empty status = %+v", overview)
	}

	// An IP-only seed is recorded as evidence but is not guessed into a concrete type.
	addEvidenceAPI(t, handler, pid, "10.0.0.9", nil, now)
	addEvidenceAPI(t, handler, pid, "10.0.0.1", []string{"bmc", "ipmi"}, now)
	addEvidenceAPI(t, handler, pid, "10.0.0.2", []string{"linux", "ssh"}, now)
	overview := refreshAPI(t, handler, pid)
	if overview.Counts.Evidence != 3 || overview.Counts.Pending != 2 || overview.Counts.Unmatched != 1 || overview.Status != "discovering" {
		t.Fatalf("first refresh overview = %+v", overview)
	}
	server := candidateByAddress(t, handler, pid, "10.0.0.1")
	osCandidate := candidateByAddress(t, handler, pid, "10.0.0.2")
	if server.ObjectType != "server" || server.State != "candidate" || osCandidate.ObjectType != "os" {
		t.Fatalf("matched candidates = %+v / %+v", server, osCandidate)
	}
	if seed := candidateByAddress(t, handler, pid, "10.0.0.9"); seed.State != "unmatched" {
		t.Fatalf("ip seed must stay unmatched: %+v", seed)
	}

	confirmedServer := confirmCandidateAPI(t, handler, pid, server.ID)
	if confirmedServer.State != "landed" || confirmedServer.Status != "confirmed" {
		t.Fatalf("confirmed server = %+v", confirmedServer)
	}
	confirmedOS := confirmCandidateAPI(t, handler, pid, osCandidate.ID)
	if confirmedOS.State != "landed" {
		t.Fatalf("confirmed os = %+v", confirmedOS)
	}
	assets, _ := memory.ListAssets(context.Background(), "server")
	foundScoped := false
	for _, asset := range assets {
		if asset.ProjectID == pid && asset.IP == "10.0.0.1" && asset.Labels["landing_candidate_id"] == server.ID {
			foundScoped = true
		}
	}
	if !foundScoped {
		t.Fatalf("confirmed candidate was not materialized as project asset: %+v", assets)
	}
	if overview = getOverview(); overview.Status != "discovering" || overview.Counts.Confirmed != 2 || overview.Counts.Unmatched != 1 {
		t.Fatalf("unmatched evidence must still block completion after confirmations: %+v", overview)
	}

	addEvidenceAPI(t, handler, pid, "10.0.0.3", []string{"mystery-port-9999"}, now)
	refreshAPI(t, handler, pid)
	for _, address := range []string{"10.0.0.3", "10.0.0.9"} {
		candidate := candidateByAddress(t, handler, pid, address)
		body, _ := json.Marshal(map[string]any{"project_id": pid, "status": "rejected"})
		patchRec, _ := apiJSON(t, handler, http.MethodPatch, "/api/v1/candidates/"+candidate.ID, string(body))
		if patchRec.Code != http.StatusOK {
			t.Fatalf("reject %s: %d %s", address, patchRec.Code, patchRec.Body.String())
		}
	}
	if overview = getOverview(); overview.Status != "landing" || overview.Counts.Unmatched != 0 {
		t.Fatalf("confirmed scope awaiting baselines should be landing: %+v", overview)
	}
	addBaseline(t, memory, pid, "server")
	if overview = getOverview(); overview.Status != "landing" {
		t.Fatalf("partial baseline status = %+v", overview)
	}
	addBaseline(t, memory, pid, "os")
	overview = getOverview()
	if overview.Status != "landed" || len(overview.Domains) != 2 {
		t.Fatalf("fully confirmed scope should be landed: %+v", overview)
	}
	for _, domain := range overview.Domains {
		if domain.Confirmed != 1 || domain.Landed != 0 {
			t.Fatalf("domain coverage wrong: %+v", domain)
		}
	}

	// A newly observed old MySQL candidate can still be confirmed, but is stale, not fresh/landed.
	addEvidenceAPI(t, handler, pid, "10.0.0.5", []string{"mysql"}, now.Add(-72*time.Hour))
	overview = refreshAPI(t, handler, pid)
	mysqlCandidate := candidateByAddress(t, handler, pid, "10.0.0.5")
	confirmedMySQL := confirmCandidateAPI(t, handler, pid, mysqlCandidate.ID)
	if confirmedMySQL.State != "stale" {
		t.Fatalf("old observation should be stale: %+v", confirmedMySQL)
	}
	if overview = getOverview(); overview.Status != "updating" {
		t.Fatalf("stale status = %+v", overview)
	}

	// A newer observation of the OS address that no longer matches OS signals is drift, not a silent success.
	addEvidenceAPI(t, handler, pid, "10.0.0.2", []string{"unrelated-service"}, now.Add(time.Minute))
	refreshAPI(t, handler, pid)
	if drifted := candidateByAddress(t, handler, pid, "10.0.0.2"); drifted.Status != "confirmed" || drifted.State != "drifted" {
		t.Fatalf("os should drift while confirmation stays: %+v", drifted)
	}
	if overview = getOverview(); overview.Status != "updating" {
		t.Fatalf("drift status = %+v", overview)
	}

	// Initially unknown Kafka evidence is explicit and prevents completion.
	addEvidenceAPI(t, handler, pid, "10.0.0.6", []string{"kafka-9092"}, now.Add(2*time.Minute))
	refreshAPI(t, handler, pid)
	if unknown := candidateByAddress(t, handler, pid, "10.0.0.6"); unknown.State != "unmatched" {
		t.Fatalf("kafka before module declaration = %+v", unknown)
	}
	if overview = getOverview(); overview.Counts.Unmatched != 1 || overview.Status != "discovering" {
		t.Fatalf("unmatched evidence must block completion: %+v", overview)
	}

	// Adding a new grandchild declaration and re-matching expands candidates without losing confirmations.
	reg.Nodes["service.kafka"] = &registry.Node{ID: "service.kafka", ObjectTypes: []registry.ObjectTypeRef{{Name: "kafka", DisplayName: "Kafka 集群", ModuleID: "service.kafka", Match: &registry.ObjectTypeMatch{Signals: []string{"kafka-9092"}}}}}
	getOverview2 := refreshAPI(t, handler, pid)
	if getOverview2.Counts.Pending != 1 || getOverview2.Counts.Unmatched != 0 || getOverview2.Counts.Confirmed != 3 {
		t.Fatalf("expanded module match overview = %+v", getOverview2)
	}
	if kafka := candidateByAddress(t, handler, pid, "10.0.0.6"); kafka.Status != "candidate" || kafka.ObjectType != "kafka" {
		t.Fatalf("new declaration did not create candidate: %+v", kafka)
	}
	if still := candidateByAddress(t, handler, pid, "10.0.0.1"); still.Status != "confirmed" || still.ObjectType != "server" {
		t.Fatalf("existing confirmation overwritten: %+v", still)
	}

	countsByType := map[string]int{}
	for _, execution := range engine.All() {
		if execution.ProjectID != pid {
			t.Fatalf("execution without project attribution: %+v", execution)
		}
		countsByType[execution.Type]++
		if execution.Status != runtime.StatusSuccess {
			t.Fatalf("landing activity not completed: %+v", execution)
		}
	}
	for _, needed := range []string{"project_create", "landing_collect", "landing_refresh", "landing_confirm"} {
		if countsByType[needed] == 0 {
			t.Fatalf("missing completed activity %s in %+v", needed, countsByType)
		}
	}
}

type projectExecutionReader struct{ items []runtime.Execution }

func (r projectExecutionReader) ListExecutions(context.Context, int) ([]runtime.Execution, error) {
	return r.items, nil
}
func (r projectExecutionReader) ListProjectExecutions(_ context.Context, projectID string, limit int) ([]runtime.Execution, error) {
	out := make([]runtime.Execution, 0)
	for _, item := range r.items {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func TestProjectScopeRejectsCrossProjectReadsAndWrites(t *testing.T) {
	handler, memory, engine, reg := landingTestServer(t)
	ctx := context.Background()
	now := time.Now().UTC()
	ids := []string{}
	for index, code := range []string{"P-A", "P-B"} {
		rec, payload := apiJSON(t, handler, http.MethodPost, "/api/v1/projects", `{"name":"Project `+code+`","code":"`+code+`"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: %d %s", code, rec.Code, rec.Body.String())
		}
		raw, _ := json.Marshal(payload["project"])
		var project storage.Asset
		_ = json.Unmarshal(raw, &project)
		ids = append(ids, project.ID)
		asset := storage.Asset{ID: "server-" + code, ProjectID: project.ID, ObjectType: "server", IdentityKey: "SN-" + code, Name: "server-" + code, IP: "10.0.1." + string(rune('1'+index)), CreatedAt: now, UpdatedAt: now}
		if err := memory.UpsertAsset(ctx, asset); err != nil {
			t.Fatalf("seed scoped asset: %v", err)
		}
	}
	p1, p2 := ids[0], ids[1]
	if p1 == "" || p2 == "" || p1 == p2 {
		t.Fatalf("project ids = %v", ids)
	}

	rec, _ := apiJSON(t, handler, http.MethodGet, "/api/v1/objects", "")
	if rec.Code != http.StatusBadRequest || !bytes.Contains(rec.Body.Bytes(), []byte("project.scope_required")) {
		t.Fatalf("missing project context: %d %s", rec.Code, rec.Body.String())
	}
	rec, payload := apiJSON(t, handler, http.MethodGet, "/api/v1/objects?project_id="+p1, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list scoped objects: %d %s", rec.Code, rec.Body.String())
	}
	rawItems, _ := json.Marshal(payload["items"])
	var assets []storage.Asset
	_ = json.Unmarshal(rawItems, &assets)
	if len(assets) != 1 || assets[0].ID != "server-P-A" {
		t.Fatalf("project leak in list: %+v", assets)
	}
	rec, _ = apiJSON(t, handler, http.MethodGet, "/api/v1/objects/server-P-B?project_id="+p1, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project get status = %d %s", rec.Code, rec.Body.String())
	}
	rec, _ = apiJSON(t, handler, http.MethodGet, "/api/v1/objects/server-P-A?project_id="+p2, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project object read allowed: %d %s", rec.Code, rec.Body.String())
	}

	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/associations", `{"project_id":"`+p1+`","source_id":"server-P-A","target_id":"server-P-B","kind":"runs"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project association write status = %d %s", rec.Code, rec.Body.String())
	}

	addEvidenceAPI(t, handler, p1, "10.0.0.1", []string{"bmc"}, now)
	refreshAPI(t, handler, p1)
	candidate := candidateByAddress(t, handler, p1, "10.0.0.1")
	rec, _ = apiJSON(t, handler, http.MethodPatch, "/api/v1/candidates/"+candidate.ID, `{"project_id":"`+p2+`","status":"confirmed"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project candidate confirm status = %d %s", rec.Code, rec.Body.String())
	}

	execP1, _ := engine.CreateExecution(ctx, runtime.CreateOptions{Type: "function", Title: "p1 op", ProjectID: p1})
	rec, _ = apiJSON(t, handler, http.MethodGet, "/api/v1/executions/"+execP1.ID+"?project_id="+p2, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project execution read status = %d %s", rec.Code, rec.Body.String())
	}
	// A project-scoped execution listing returns only records attributed to that project.
	reader := projectExecutionReader{items: []runtime.Execution{{ID: "exec-a", ProjectID: p1, Title: "A"}, {ID: "exec-b", ProjectID: p2, Title: "B"}}}
	isolated := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithLanding(memory), WithExecutions(reader))
	rec, payload = apiJSON(t, isolated, http.MethodGet, "/api/v1/executions?project_id="+p1, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("scoped execution list: %d %s", rec.Code, rec.Body.String())
	}
	listed, _ := json.Marshal(payload["items"])
	var executions []runtime.Execution
	_ = json.Unmarshal(listed, &executions)
	if len(executions) != 1 || executions[0].ProjectID != p1 {
		t.Fatalf("execution list leaked other project: %+v", executions)
	}

	// Credential validation must not disclose another project's object.
	for _, item := range []storage.Asset{
		{ID: "cred-A", ProjectID: p1, ObjectType: "credential", IdentityKey: p1 + ":cred", Name: "cred-a", Labels: map[string]string{"project_id": p1, "secret_ref": "ref://a"}, CreatedAt: now, UpdatedAt: now},
		{ID: "cred-B", ProjectID: p2, ObjectType: "credential", IdentityKey: p2 + ":cred", Name: "cred-b", Labels: map[string]string{"project_id": p2, "secret_ref": "ref://b"}, CreatedAt: now, UpdatedAt: now},
	} {
		if err := memory.UpsertAsset(ctx, item); err != nil {
			t.Fatalf("seed credential: %v", err)
		}
	}
	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/functions/system.credential.test/runs", `{"project_id":"`+p1+`","input":{"credential_id":"cred-B"}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("cross-project credential test allowed: %d %s", rec.Code, rec.Body.String())
	}
	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/functions/system.credential.test/runs", `{"project_id":"`+p1+`","input":{"credential_id":"cred-A"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("own-project credential test failed: %d %s", rec.Code, rec.Body.String())
	}

	// Core function read paths must also filter by project.
	rec, payload = apiJSON(t, handler, http.MethodPost, "/api/v1/functions/system.object.query/runs", `{"project_id":"`+p1+`","input":{"object_type":"server"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("object query function: %d %s", rec.Code, rec.Body.String())
	}
	queryOut, _ := payload["output"].(map[string]any)
	queryItems, _ := queryOut["items"].([]any)
	if len(queryItems) != 1 {
		t.Fatalf("object query leaked project assets: %+v", queryOut)
	}
	firstQuery, _ := queryItems[0].(map[string]any)
	if firstQuery["id"] != "server-P-A" {
		t.Fatalf("object query returned wrong project: %+v", firstQuery)
	}

	for _, id := range []string{"server-P-A", "server-P-B"} {
		owner := p1
		if id == "server-P-B" {
			owner = p2
		}
		baseline := storage.Asset{ID: "baseline-" + id, ProjectID: owner, ObjectType: "baseline", IdentityKey: id, Name: "baseline-" + id, Labels: map[string]string{"project_id": owner, "object_id": id}, CreatedAt: now, UpdatedAt: now}
		if err := memory.UpsertAsset(ctx, baseline); err != nil {
			t.Fatalf("seed baseline: %v", err)
		}
	}
	rec, payload = apiJSON(t, handler, http.MethodPost, "/api/v1/functions/system.baseline.list/runs", `{"project_id":"`+p1+`","input":{}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("baseline list function: %d %s", rec.Code, rec.Body.String())
	}
	baselineOut, _ := payload["output"].(map[string]any)
	baselineItems, _ := baselineOut["items"].([]any)
	if len(baselineItems) != 1 {
		t.Fatalf("baseline list leaked projects: %+v", baselineOut)
	}

	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/functions/system.baseline.confirm/runs", `{"project_id":"`+p1+`","input":{"object_id":"server-P-B","assessment":{"status":"corroborated"}}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("cross-project baseline confirm allowed: %d %s", rec.Code, rec.Body.String())
	}
}
func TestSameObjectIdentityInTwoProjectsDoesNotCollide(t *testing.T) {
	handler, memory, _, _ := landingTestServer(t)
	now := time.Now().UTC()
	projects := make([]string, 0, 2)
	for _, code := range []string{"COLLIDE-A", "COLLIDE-B"} {
		rec, payload := apiJSON(t, handler, http.MethodPost, "/api/v1/projects", `{"name":"Collision `+code+`","code":"`+code+`"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: %d %s", code, rec.Code, rec.Body.String())
		}
		raw, _ := json.Marshal(payload["project"])
		var project storage.Asset
		_ = json.Unmarshal(raw, &project)
		projects = append(projects, project.ID)
		addEvidenceAPI(t, handler, project.ID, "10.20.9.9", []string{"bmc", "ipmi"}, now)
		refreshAPI(t, handler, project.ID)
		candidate := candidateByAddress(t, handler, project.ID, "10.20.9.9")
		confirmCandidateAPI(t, handler, project.ID, candidate.ID)
	}
	assets, err := memory.ListAssets(context.Background(), "server")
	if err != nil {
		t.Fatalf("list servers: %v", err)
	}
	if len(assets) != 2 {
		t.Fatalf("same identity collided into %d assets: %+v", len(assets), assets)
	}
	owners := map[string]string{}
	for _, asset := range assets {
		owners[asset.ProjectID] = asset.ID
	}
	if owners[projects[0]] == "" || owners[projects[1]] == "" || owners[projects[0]] == owners[projects[1]] {
		t.Fatalf("project ownership wrong: projects=%v owners=%v assets=%+v", projects, owners, assets)
	}
}
