package ceph

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const syntheticFSIDA = "00000000-0000-4000-8000-000000000001"
const syntheticFSIDB = "00000000-0000-4000-8000-000000000002"
const normalVersion = "14.2.8-69.5"
const otherVersion = "14.2.17"

type fixtureOptions struct {
	fsid               string
	health             string
	version            string
	otherVersion       string
	osdTotal           int
	osdUp              int
	osdIn              int
	osdDown            int
	osdOut             int
	treeDown           int
	mixedOSDVersions   bool
	metadataMixed      bool
	missingHealth      bool
	missingOSDUp       bool
	missingPGStates    bool
	missingDFRatio     bool
	missingVersionsOSD bool
	missingTreeNodes   bool
	// Legacy flat synthetic shapes are opt-in compatibility tests only; the
	// default fixture follows real Nautilus v14.2.8 output shapes.
	legacyFlatVersions bool
	legacyFlatMgr      bool
	mgrUnavailable     bool
	missingMgr         bool
}

func defaultFixtureOptions() fixtureOptions {
	return fixtureOptions{
		fsid: syntheticFSIDA, health: "HEALTH_OK", version: normalVersion, otherVersion: otherVersion,
		osdTotal: 216, osdUp: 216, osdIn: 216, osdDown: 0, osdOut: 0, treeDown: 0,
	}
}

func rawCephVersion(version string) string {
	return "ceph version " + version + " (synthetichash) nautilus (stable)"
}

type cephFixture struct {
	options fixtureOptions
	outputs map[string]CommandResult
}

func buildCephFixture(options fixtureOptions) cephFixture {
	const hosts = 9
	const racks = 3
	const osdsPerHost = 24
	osdTotal := options.osdTotal
	if osdTotal == 0 {
		osdTotal = 216
	}
	rootID := int64(-1)
	rackIDs := []int64{-10, -11, -12}
	hostIDs := []int64{-100, -101, -102, -103, -104, -105, -106, -107, -108}
	rootChildren := make([]any, 0, racks)
	for _, id := range rackIDs {
		rootChildren = append(rootChildren, id)
	}
	nodes := []any{map[string]any{"id": rootID, "type": "root", "name": "synthetic-root", "children": rootChildren}}
	for rack := 0; rack < racks; rack++ {
		children := []any{}
		for offset := 0; offset < hosts/racks; offset++ {
			children = append(children, hostIDs[rack*(hosts/racks)+offset])
		}
		nodes = append(nodes, map[string]any{"id": rackIDs[rack], "type": "rack", "name": fmt.Sprintf("synthetic-rack-%02d", rack+1), "children": children})
	}
	for host := 0; host < hosts; host++ {
		children := []any{}
		for offset := 0; offset < osdsPerHost; offset++ {
			children = append(children, int64(host*osdsPerHost+offset))
		}
		nodes = append(nodes, map[string]any{"id": hostIDs[host], "type": "host", "name": fmt.Sprintf("synthetic-host-%02d", host+1), "children": children})
	}
	metadata := make([]any, 0, osdTotal)
	for id := 0; id < osdTotal; id++ {
		status := "up"
		if id < options.treeDown {
			status = "down"
		}
		nodes = append(nodes, map[string]any{
			"id": int64(id), "type": "osd", "name": fmt.Sprintf("osd.%d", id),
			"crush_weight": 1.0, "reweight": 1.0, "device_class": "hdd", "status": status,
			"RAW-MARKER-tree": "RAW-MARKER-tree-extra",
		})
		version := options.version
		if options.metadataMixed && id == 0 {
			version = options.otherVersion
		}
		metadata = append(metadata, map[string]any{
			"id": int64(id), "ceph_version_short": version, "ceph_version": rawCephVersion(version),
			"hostname":   fmt.Sprintf("synthetic-host-%02d", id%hosts+1),
			"front_addr": "192.0.2.216:6800", "back_addr": "192.0.2.217:6801",
			"uuid": "uuid-synthetic-raw", "devices": "RAW-MARKER-device",
			"keyring": "RAW-MARKER-keyring-path", "RAW-MARKER-meta": "RAW-MARKER-meta-extra",
		})
	}

	versionText := rawCephVersion(options.version)
	otherVersionText := rawCephVersion(options.otherVersion)
	osdVersions := map[string]any{versionText: osdTotal}
	if options.mixedOSDVersions {
		osdVersions = map[string]any{versionText: osdTotal - 1, otherVersionText: 1}
	}
	versionsRoles := map[string]any{
		"mon": map[string]any{versionText: 3}, "mgr": map[string]any{versionText: 2},
		"osd": osdVersions, "rgw": map[string]any{versionText: 2},
		"overall": map[string]any{versionText: osdTotal + 7},
	}
	if options.missingVersionsOSD {
		delete(versionsRoles, "osd")
	}
	versionsJSON := map[string]any{"version": versionsRoles}
	if options.legacyFlatVersions {
		versionsJSON = versionsRoles
	}

	healthObj := map[string]any{}
	if !options.missingHealth {
		healthObj["status"] = options.health
	}
	healthObj["checks"] = map[string]any{"RAW-MARKER-health-check": "RAW-MARKER-health-detail"}

	mgrStandbys := []any{map[string]any{"name": "mgr.synthetic-b", "RAW-MARKER-mgr": "RAW-MARKER-mgr-detail"}}
	osdmap := map[string]any{
		"epoch": 1, "num_osds": osdTotal, "num_in_osds": options.osdIn,
		"num_down_osds": options.osdDown, "num_out_osds": options.osdOut,
		"full": false, "nearfull": false,
		// Nested OSDMap dump: real Nautilus keeps computed num_up/in/down/out
		// counts on the outer summary object, not inside this nested map.
		"osdmap": map[string]any{"epoch": 1, "num_osds": osdTotal, "full": false, "nearfull": false},
	}
	if !options.missingOSDUp {
		osdmap["num_up_osds"] = options.osdUp
	}
	pgStates := []any{map[string]any{"state_name": "active+clean", "count": 11648}}
	pgmap := map[string]any{
		"pgs": 11648, "num_objects": 12000,
		"bytes_total": int64(4000000000000), "bytes_used": int64(1000000000000), "bytes_avail": int64(3000000000000),
	}
	if !options.missingPGStates {
		pgmap["pgs_by_state"] = pgStates
	}
	statusJSON := map[string]any{
		"cluster": map[string]any{"id": options.fsid, "fsid": options.fsid, "name": "ceph", "RAW-MARKER-cluster": "RAW-MARKER-cluster-extra"},
		"health":  healthObj,
		"monmap": map[string]any{
			"epoch": 1, "fsid": options.fsid, "num_mons": 3, "min_mon_release": 14, "min_mon_release_name": "nautilus",
			"mons": []any{
				map[string]any{"name": "mon.synthetic-a", "rank": 0, "public_addr": "192.0.2.10:6789", "RAW-MARKER-mon": "RAW-MARKER-mon-extra"},
				map[string]any{"name": "mon.synthetic-b", "rank": 1, "public_addr": "192.0.2.11:6789"},
				map[string]any{"name": "mon.synthetic-c", "rank": 2, "public_addr": "192.0.2.12:6789"},
			},
		},
		"quorum_names": []any{"mon.synthetic-a", "mon.synthetic-b", "mon.synthetic-c"},
		"quorum":       []any{0, 1, 2},
		"osdmap":       osdmap,
		"pgmap":        pgmap,
		"servicemap":   map[string]any{"RAW-MARKER-service": "RAW-MARKER-service-detail"},
	}
	if !options.missingMgr {
		mgrObj := map[string]any{
			"available": !options.mgrUnavailable, "active_name": "mgr.synthetic-a", "standbys": mgrStandbys,
			"RAW-MARKER-mgr": "RAW-MARKER-mgr-extra",
		}
		if options.legacyFlatMgr {
			statusJSON["mgr"] = mgrObj
		} else {
			statusJSON["mgrmap"] = mgrObj
		}
	}

	osdTreeJSON := map[string]any{"stray": []any{map[string]any{"RAW-MARKER-stray": "RAW-MARKER-stray-detail"}}}
	if !options.missingTreeNodes {
		osdTreeJSON["nodes"] = nodes
	}

	pgStatJSON := map[string]any{
		"num_pgs": 11648, "num_objects": 12000,
		"bytes_total": int64(4000000000000), "bytes_used": int64(1000000000000), "bytes_avail": int64(3000000000000),
	}
	if !options.missingPGStates {
		pgStatJSON["pgs_by_state"] = pgStates
	}
	dfStats := map[string]any{
		"total_bytes": int64(4000000000000), "total_avail_bytes": int64(3000000000000), "total_used_raw_bytes": int64(1000000000000),
		"total_used_raw_ratio": 0.25,
	}
	if options.missingDFRatio {
		delete(dfStats, "total_used_raw_ratio")
	}
	dfJSON := map[string]any{
		"stats": dfStats,
		"pools": []any{map[string]any{"name": "RAW-MARKER-business-pool", "id": 1, "stats": map[string]any{"RAW-MARKER-pool": "RAW-MARKER-pool-detail"}}},
	}

	mustMarshal := func(value any) []byte {
		raw, err := json.Marshal(value)
		if err != nil {
			panic(err)
		}
		return raw
	}
	outputs := map[string]CommandResult{
		cmdStatus:      {Stdout: mustMarshal(statusJSON), ExitCode: 0},
		cmdVersions:    {Stdout: mustMarshal(versionsJSON), ExitCode: 0},
		cmdOSDTree:     {Stdout: mustMarshal(osdTreeJSON), ExitCode: 0},
		cmdOSDMetadata: {Stdout: mustMarshal(metadata), ExitCode: 0},
		cmdPGStat:      {Stdout: mustMarshal(pgStatJSON), ExitCode: 0},
		cmdDF:          {Stdout: mustMarshal(dfJSON), ExitCode: 0},
		cmdRGWVersion:  {Stdout: []byte(rawCephVersion(options.version) + "\n"), ExitCode: 0},
	}
	return cephFixture{options: options, outputs: outputs}
}

func subsetSnapshot(fixture cephFixture, at time.Time, commands ...string) Snapshot {
	allowed := map[string]bool{}
	if len(commands) == 0 {
		for _, spec := range commandCatalog {
			allowed[spec.name] = true
		}
	} else {
		for _, command := range commands {
			allowed[command] = true
		}
	}
	snapshot := Snapshot{Source: "synthetic-source", ObservedAt: at}
	for _, spec := range commandCatalog {
		if !allowed[spec.name] {
			continue
		}
		result := fixture.outputs[spec.name]
		snapshot.Records = append(snapshot.Records, CommandRecord{Command: spec.name, Stdout: append([]byte(nil), result.Stdout...), Stderr: append([]byte(nil), result.Stderr...), ExitCode: result.ExitCode})
	}
	return snapshot
}

func replaceRecord(snapshot Snapshot, command string, record CommandRecord) Snapshot {
	record.Command = command
	found := false
	for index := range snapshot.Records {
		if snapshot.Records[index].Command == command {
			snapshot.Records[index] = record
			found = true
		}
	}
	if !found {
		snapshot.Records = append(snapshot.Records, record)
	}
	return snapshot
}

func removeRecord(snapshot Snapshot, command string) Snapshot {
	kept := snapshot.Records[:0]
	for _, record := range snapshot.Records {
		if record.Command != command {
			kept = append(kept, record)
		}
	}
	snapshot.Records = kept
	return snapshot
}

type stubCephRunner struct {
	calls [][]string
	run   func(context.Context, []string) (CommandResult, error)
}

func (s *stubCephRunner) Run(ctx context.Context, argv ...string) (CommandResult, error) {
	s.calls = append(s.calls, append([]string(nil), argv...))
	if s.run == nil {
		return CommandResult{ExitCode: -1}, errors.New("unexpected command")
	}
	return s.run(ctx, argv)
}

func fixtureRunner(fixture cephFixture) *stubCephRunner {
	return &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
		if err := ValidateCommand(argv); err != nil {
			return CommandResult{ExitCode: -1}, err
		}
		result, ok := fixture.outputs[strings.Join(argv, " ")]
		if !ok {
			return CommandResult{ExitCode: -1}, errors.New("missing synthetic output")
		}
		return result, nil
	}}
}

func cephInputJSON(t *testing.T, input CollectInput) json.RawMessage {
	t.Helper()
	// Most tests exercise a valid project-bound request; explicit missing/invalid
	// project_id cases use raw JSON instead of this helper.
	if strings.TrimSpace(input.ProjectID) == "" {
		input.ProjectID = "project-1"
	}
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	return raw
}

func newTestCephHandler(runner Runner) *InventoryHandler {
	handler := NewInventoryHandler(runner)
	handler.Now = func() time.Time { return time.Date(2026, 12, 26, 2, 3, 4, 0, time.UTC) }
	return handler
}

func cephResultOf(t *testing.T, result capapi.Result) CollectResult {
	t.Helper()
	output, ok := result.Output.(CollectResult)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	return output
}

func runHealthyCeph(t *testing.T, options fixtureOptions) (*stubCephRunner, capapi.Result, error) {
	t.Helper()
	runner := fixtureRunner(buildCephFixture(options))
	result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
	return runner, result, err
}

func assertAbsentMarkers(t *testing.T, text string, markers []string) {
	t.Helper()
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			t.Fatalf("output leaked sensitive/raw marker %q", marker)
		}
	}
}

type recordingCephRegistry struct {
	handlers map[string]capapi.Handler
}

func (r *recordingCephRegistry) Register(id string, handler capapi.Handler) error {
	if r.handlers == nil {
		r.handlers = map[string]capapi.Handler{}
	}
	r.handlers[id] = handler
	return nil
}

func TestCephInventoryRegisterRegistersReadOnlyCapability(t *testing.T) {
	registry := &recordingCephRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.handlers) != 1 || registry.handlers[CapabilityInventory] == nil {
		t.Fatalf("handlers = %+v", registry.handlers)
	}
	if CapabilityInventory != "cluster.ceph.inventory" {
		t.Fatalf("capability id = %q", CapabilityInventory)
	}
	// Production registration must fail closed without executing host ceph CLI.
	registered := registry.handlers[CapabilityInventory]
	for _, tc := range []struct {
		input    string
		wantCode string
	}{
		{`{"source":"synthetic-source"}`, "project_id_required"},
		{`{"project_id":"project-1","source":"synthetic-source"}`, "target_binding_required"},
		{`{"project_id":"bad project"}`, "invalid_project_id"},
	} {
		_, err := registered.Handle(context.Background(), capapi.Request{Input: json.RawMessage(tc.input)})
		var collectErr *CollectError
		if !errors.As(err, &collectErr) || collectErr.Code != tc.wantCode {
			t.Fatalf("registered input %s: err=%#v want=%q", tc.input, err, tc.wantCode)
		}
	}
}

func TestCephInventoryMissingProjectIDDoesNotTouchInjectedRunner(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	runner := fixtureRunner(fixture)
	result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"source":"synthetic-source"}`)})
	var collectErr *CollectError
	if !errors.As(err, &collectErr) || collectErr.Code != "project_id_required" {
		t.Fatalf("err = %#v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("runner must not be touched without project_id: %v", runner.calls)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusError || inv.Reason != "project_id_required" {
		t.Fatalf("result = %+v", inv)
	}
}

func TestCephInventoryNormalNautilusHealthySynthetic(t *testing.T) {
	runner, result, err := runHealthyCeph(t, defaultFixtureOptions())
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusOK || inv.Reason != "" || inv.CollectedAt != "2026-12-26T02:03:04Z" {
		t.Fatalf("status=%q reason=%q collected=%q", inv.Status, inv.Reason, inv.CollectedAt)
	}
	if len(inv.Clusters) != 1 || len(inv.Missing) != 0 {
		t.Fatalf("clusters=%d missing=%+v", len(inv.Clusters), inv.Missing)
	}
	if len(runner.calls) != 7 {
		t.Fatalf("calls = %d", len(runner.calls))
	}
	for _, call := range runner.calls {
		if err := ValidateCommand(call); err != nil {
			t.Fatalf("non-whitelisted command executed: %v", call)
		}
	}
	cluster := inv.Clusters[0]
	if cluster.Status != StatusOK || cluster.ID != "ceph_cluster:"+digestFSID(syntheticFSIDA) || cluster.ObjectType != "ceph_cluster" {
		t.Fatalf("cluster identity = %+v", cluster)
	}
	if cluster.Static.FSIDDigest != digestFSID(syntheticFSIDA) || strings.Contains(cluster.Static.FSIDDigest, syntheticFSIDA) {
		t.Fatalf("fsid digest = %q", cluster.Static.FSIDDigest)
	}
	if cluster.Static.ObservedAt != "2026-12-26T02:03:04Z" {
		t.Fatalf("observed_at = %q", cluster.Static.ObservedAt)
	}
	matrix := cluster.Static.Versions
	if !matrix.Mon.Known || len(matrix.Mon.Value) != 1 || matrix.Mon.Value[0].Version != normalVersion || matrix.Mon.Value[0].Count != 3 {
		t.Fatalf("mon versions = %+v", matrix.Mon)
	}
	if !matrix.Mgr.Known || matrix.Mgr.Value[0].Count != 2 || matrix.Mgr.Value[0].Version != normalVersion {
		t.Fatalf("mgr versions = %+v", matrix.Mgr)
	}
	if !matrix.OSD.Known || len(matrix.OSD.Value) != 1 || matrix.OSD.Value[0].Count != 216 || matrix.OSD.Value[0].Version != normalVersion {
		t.Fatalf("osd versions = %+v", matrix.OSD)
	}
	if !matrix.RGW.Known || matrix.RGW.Value[0].Count != 2 || matrix.RGW.Value[0].Version != normalVersion {
		t.Fatalf("rgw versions = %+v", matrix.RGW)
	}
	if !cluster.Static.RGWAdminVersion.Known || cluster.Static.RGWAdminVersion.Value != normalVersion {
		t.Fatalf("rgw admin version = %+v", cluster.Static.RGWAdminVersion)
	}

	dynamic := cluster.Dynamic
	if dynamic.Health != "OK" {
		t.Fatalf("health = %q", dynamic.Health)
	}
	if !dynamic.Mon.Known || len(dynamic.Mon.Value) != 3 {
		t.Fatalf("mon = %+v", dynamic.Mon)
	}
	for _, mon := range dynamic.Mon.Value {
		if strings.Contains(mon.Alias, "synthetic") || !strings.HasPrefix(mon.Alias, "mon-") || !mon.InQuorum.Known || !mon.InQuorum.Value || !mon.RankKnown {
			t.Fatalf("mon normalization = %+v", mon)
		}
	}
	if !dynamic.Quorum.Known || !dynamic.Quorum.Value.Available.Known || !dynamic.Quorum.Value.Available.Value || dynamic.Quorum.Value.Voters.Value != 3 || dynamic.Quorum.Value.MonCount.Value != 3 {
		t.Fatalf("quorum = %+v", dynamic.Quorum)
	}
	if !dynamic.Mgr.Known || !dynamic.Mgr.Value.Available.Known || !dynamic.Mgr.Value.Available.Value || dynamic.Mgr.Value.StandbyCount.Value != 1 || !strings.HasPrefix(dynamic.Mgr.Value.Active, "mgr-") {
		t.Fatalf("mgr = %+v", dynamic.Mgr)
	}
	if !dynamic.OSDCounts.Known {
		t.Fatalf("osd counts unknown")
	}
	counts := dynamic.OSDCounts.Value
	if counts.Total.Value != 216 || counts.Up.Value != 216 || counts.In.Value != 216 || counts.Down.Value != 0 || counts.Out.Value != 0 {
		t.Fatalf("osd counts = %+v", counts)
	}
	if !counts.Total.Known || !counts.Up.Known || !counts.In.Known || !counts.Down.Known || !counts.Out.Known {
		t.Fatalf("osd count fields must be known: %+v", counts)
	}
	if !dynamic.OSDTree.Known || len(dynamic.OSDTree.Value) != 13 {
		t.Fatalf("tree buckets = %d", len(dynamic.OSDTree.Value))
	}
	countsByType := dynamic.TreeCounts.Value
	if countsByType["root"] != 1 || countsByType["rack"] != 3 || countsByType["host"] != 9 || countsByType["osd"] != 216 {
		t.Fatalf("tree counts = %+v", countsByType)
	}
	if !dynamic.OSDs.Known || len(dynamic.OSDs.Value) != 216 {
		t.Fatalf("osds = %d", len(dynamic.OSDs.Value))
	}
	hostAliases := map[string]bool{}
	for _, osd := range dynamic.OSDs.Value {
		if !osd.HostKnown || strings.Contains(osd.Host, "synthetic") || !strings.HasPrefix(osd.Host, "host-") || osd.HostID == "" || osd.DeviceClass != "hdd" || osd.Status != "up" || osd.Version != normalVersion || osd.CrushWeight.Value != 1.0 || osd.Reweight.Value != 1.0 {
			t.Fatalf("osd normalization = %+v", osd)
		}
		hostAliases[osd.Host] = true
	}
	if len(hostAliases) != 9 {
		t.Fatalf("host aliases = %d", len(hostAliases))
	}
	if !dynamic.PG.Known || dynamic.PG.Value.Count.Value != 11648 || dynamic.PG.Value.ByState.Value["active+clean"] != 11648 || dynamic.PG.Value.Objects.Value != 12000 {
		t.Fatalf("pg = %+v", dynamic.PG)
	}
	if !dynamic.Capacity.Known || dynamic.Capacity.Value.TotalBytes.Value != 4000000000000 || dynamic.Capacity.Value.UsedBytes.Value != 1000000000000 || dynamic.Capacity.Value.AvailBytes.Value != 3000000000000 || dynamic.Capacity.Value.UsedRatio.Value != 0.25 {
		t.Fatalf("capacity = %+v", dynamic.Capacity)
	}
	if !dynamic.RGW.Known || dynamic.RGW.Value.BinaryVersion != normalVersion || !dynamic.RGW.Value.DaemonVersions.Known || dynamic.RGW.Value.DaemonVersions.Value[0].Count != 2 {
		t.Fatalf("rgw = %+v", dynamic.RGW)
	}
	if !cluster.Summary.DeviceClasses.Known || cluster.Summary.DeviceClasses.Value["hdd"] != 216 || len(cluster.Summary.Warnings) != 0 || cluster.Summary.OSDVersionMixed {
		t.Fatalf("summary = %+v", cluster.Summary)
	}
	if len(cluster.Missing) != 0 || len(cluster.Conflicts) != 0 {
		t.Fatalf("missing=%+v conflicts=%+v", cluster.Missing, cluster.Conflicts)
	}

	relationCounts := map[string]int{}
	for _, relation := range cluster.Relations {
		relationCounts[relation.SourceType+">"+relation.TargetType+":"+relation.Semantics]++
		if relation.Semantics != "contains" {
			t.Fatalf("unexpected semantics: %+v", relation)
		}
	}
	if relationCounts["ceph_cluster>ceph_mon:contains"] != 3 || relationCounts["ceph_cluster>ceph_mon_quorum:contains"] != 1 || relationCounts["ceph_cluster>ceph_mgr:contains"] != 1 || relationCounts["ceph_cluster>ceph_osd_tree_root:contains"] != 1 || relationCounts["ceph_cluster>ceph_pg:contains"] != 1 || relationCounts["ceph_cluster>ceph_rgw:contains"] != 1 {
		t.Fatalf("cluster relations = %+v", relationCounts)
	}
	if relationCounts["ceph_osd_tree_root>ceph_osd_tree_rack:contains"] != 3 || relationCounts["ceph_osd_tree_rack>ceph_osd_tree_host:contains"] != 9 || relationCounts["ceph_osd_tree_host>ceph_osd:contains"] != 216 {
		t.Fatalf("tree relations = %+v", relationCounts)
	}

	if len(inv.Evidence) != 7 {
		t.Fatalf("evidence = %d", len(inv.Evidence))
	}
	for _, evidence := range inv.Evidence {
		if evidence.Capability != CapabilityInventory || evidence.Source != "synthetic-source" || evidence.Outcome != "ok" || evidence.ObservedAt != "2026-12-26T02:03:04Z" || evidence.Bytes <= 0 {
			t.Fatalf("evidence = %+v", evidence)
		}
		if ValidateCommand(strings.Fields(evidence.Command)) != nil {
			t.Fatalf("evidence command not whitelisted: %q", evidence.Command)
		}
	}

	raw, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	text := string(raw) + " " + result.Summary
	assertAbsentMarkers(t, text, []string{
		"RAW-MARKER", syntheticFSIDA, "synthetic-host", "synthetic-rack", "synthetic-root", "mon.synthetic", "mgr.synthetic",
		"192.0.2.10", "192.0.2.11", "192.0.2.216", "uuid-synthetic-raw", "RAW-MARKER-business-pool",
		"synthetichash", "nautilus (stable)", "ceph version 14.2", "\"pools\"", "\"devices\"", "front_addr",
	})
}

func TestCephInventoryHealthStates(t *testing.T) {
	cases := []struct {
		name       string
		options    func(*fixtureOptions)
		health     string
		warnings   []string
		status     string
		resultCode string
	}{
		{"ok", func(*fixtureOptions) {}, "OK", nil, StatusOK, StatusOK},
		{"warn", func(o *fixtureOptions) { o.health = "HEALTH_WARN" }, "WARN", []string{"health_warn"}, StatusOK, StatusOK},
		{"err", func(o *fixtureOptions) { o.health = "HEALTH_ERR" }, "ERR", []string{"health_err"}, StatusOK, StatusOK},
		{"unknown health field", func(o *fixtureOptions) { o.missingHealth = true }, "UNKNOWN", []string{"health_unknown"}, StatusPartial, StatusPartial},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			options := defaultFixtureOptions()
			tc.options(&options)
			_, result, err := runHealthyCeph(t, options)
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			inv := cephResultOf(t, result)
			cluster := inv.Clusters[0]
			if inv.Status != tc.resultCode || cluster.Status != tc.status {
				t.Fatalf("inv status=%q cluster status=%q", inv.Status, cluster.Status)
			}
			if cluster.Dynamic.Health != tc.health {
				t.Fatalf("health = %q, want %q", cluster.Dynamic.Health, tc.health)
			}
			warningSet := map[string]bool{}
			for _, warning := range cluster.Summary.Warnings {
				warningSet[warning] = true
			}
			for _, warning := range tc.warnings {
				if !warningSet[warning] {
					t.Fatalf("missing warning %q in %+v", warning, cluster.Summary.Warnings)
				}
			}
			if len(tc.warnings) == 0 && len(cluster.Summary.Warnings) != 0 {
				t.Fatalf("unexpected warnings %+v", cluster.Summary.Warnings)
			}
			if tc.health == "UNKNOWN" {
				assertAbsentMarkers(t, fmt.Sprintf("%+v", cluster.Dynamic), []string{"HEALTH_OK"})
			}
		})
	}
}

func TestCephInventoryOSDDownAndInMismatchAreReported(t *testing.T) {
	options := defaultFixtureOptions()
	options.health = "HEALTH_WARN"
	options.osdDown = 2
	options.osdOut = 1
	options.osdUp = 214
	options.osdIn = 215
	options.treeDown = 2
	_, result, err := runHealthyCeph(t, options)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	cluster := cephResultOf(t, result).Clusters[0]
	counts := cluster.Dynamic.OSDCounts.Value
	if counts.Total.Value != 216 || counts.Up.Value != 214 || counts.In.Value != 215 || counts.Down.Value != 2 || counts.Out.Value != 1 {
		t.Fatalf("counts = %+v", counts)
	}
	warnings := map[string]bool{}
	for _, warning := range cluster.Summary.Warnings {
		warnings[warning] = true
	}
	for _, wanted := range []string{"health_warn", "osd_down", "osd_out", "osd_up_in_mismatch"} {
		if !warnings[wanted] {
			t.Fatalf("missing warning %q in %+v", wanted, cluster.Summary.Warnings)
		}
	}
	if cluster.Dynamic.Health != "WARN" {
		t.Fatalf("health = %q", cluster.Dynamic.Health)
	}
	down := 0
	for _, osd := range cluster.Dynamic.OSDs.Value {
		if osd.Status == "down" {
			down++
		}
	}
	if down != 2 {
		t.Fatalf("tree down osds = %d", down)
	}
	if cluster.Summary.DeviceClasses.Value["hdd"] != 216 {
		t.Fatalf("device classes = %+v", cluster.Summary.DeviceClasses)
	}
}

func TestCephInventoryOSDVersionMismatchIsReported(t *testing.T) {
	t.Run("versions command mixed", func(t *testing.T) {
		options := defaultFixtureOptions()
		options.mixedOSDVersions = true
		_, result, err := runHealthyCeph(t, options)
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		cluster := cephResultOf(t, result).Clusters[0]
		list := cluster.Static.Versions.OSD.Value
		if len(list) != 2 {
			t.Fatalf("osd version matrix = %+v", list)
		}
		counts := map[string]int64{}
		for _, item := range list {
			counts[item.Version] = item.Count
		}
		if counts[normalVersion] != 215 || counts[otherVersion] != 1 {
			t.Fatalf("osd version counts = %+v", counts)
		}
		if !cluster.Summary.OSDVersionMixed {
			t.Fatalf("OSDVersionMixed = false")
		}
		found := false
		for _, warning := range cluster.Summary.Warnings {
			if warning == "osd_version_mixed" {
				found = true
			}
		}
		if !found {
			t.Fatalf("warnings = %+v", cluster.Summary.Warnings)
		}
	})
	t.Run("metadata per osd mixed", func(t *testing.T) {
		options := defaultFixtureOptions()
		options.metadataMixed = true
		_, result, err := runHealthyCeph(t, options)
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		cluster := cephResultOf(t, result).Clusters[0]
		if !cluster.Summary.OSDVersionMixed || cluster.Dynamic.OSDs.Value[0].Version != otherVersion || cluster.Dynamic.OSDs.Value[1].Version != normalVersion {
			t.Fatalf("osd versions mixed=%v first=%+v", cluster.Summary.OSDVersionMixed, cluster.Dynamic.OSDs.Value[:2])
		}
		found := false
		for _, warning := range cluster.Summary.Warnings {
			if warning == "osd_version_mixed" {
				found = true
			}
		}
		if !found {
			t.Fatalf("warnings = %+v", cluster.Summary.Warnings)
		}
	})
}

func TestCephInventoryMissingFieldsAreUnknownAndPartial(t *testing.T) {
	options := defaultFixtureOptions()
	options.missingHealth = true
	options.missingOSDUp = true
	options.missingPGStates = true
	options.missingDFRatio = true
	options.missingVersionsOSD = true
	_, result, err := runHealthyCeph(t, options)
	if err != nil {
		t.Fatalf("field-missing observation should be explicit partial, got error: %v", err)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "field_missing" {
		t.Fatalf("status=%q reason=%q", inv.Status, inv.Reason)
	}
	cluster := inv.Clusters[0]
	if cluster.Status != StatusPartial || cluster.Dynamic.Health != "UNKNOWN" {
		t.Fatalf("cluster status=%q health=%q", cluster.Status, cluster.Dynamic.Health)
	}
	missingFields := map[string]bool{}
	for _, item := range cluster.Missing {
		missingFields[item.Field] = true
	}
	for _, field := range []string{"health", "osd.up", "pg.by_state", "capacity.used_ratio", "versions.osd"} {
		if !missingFields[field] {
			t.Fatalf("missing field %q not recorded: %+v", field, cluster.Missing)
		}
	}
	raw, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	clusterDoc := decoded["clusters"].([]any)[0].(map[string]any)
	static := clusterDoc["static"].(map[string]any)
	versions := static["versions"].(map[string]any)
	dynamic := clusterDoc["dynamic"].(map[string]any)
	if versions["osd"] != "unknown" {
		t.Fatalf("versions.osd = %#v", versions["osd"])
	}
	osdCounts := dynamic["osd_counts"].(map[string]any)
	if osdCounts["up"] != "unknown" {
		t.Fatalf("osd_counts.up = %#v", osdCounts["up"])
	}
	if osdCounts["total"] != float64(216) || osdCounts["in"] != float64(216) {
		t.Fatalf("known osd counts lost: %#v", osdCounts)
	}
	pg := dynamic["pg"].(map[string]any)
	if pg["by_state"] != "unknown" || pg["count"] != float64(11648) {
		t.Fatalf("pg = %#v", pg)
	}
	capacity := dynamic["capacity"].(map[string]any)
	if capacity["used_ratio"] != "unknown" || capacity["total_bytes"] != float64(4000000000000) {
		t.Fatalf("capacity = %#v", capacity)
	}
	if dynamic["health"] != "UNKNOWN" {
		t.Fatalf("health = %#v", dynamic["health"])
	}
	assertAbsentMarkers(t, string(raw), []string{"RAW-MARKER", syntheticFSIDA, "synthetic-host", "192.0.2.216"})
}

func TestCephInventoryTreeMissingFallsBackToUnknownTreeWithoutGuessing(t *testing.T) {
	options := defaultFixtureOptions()
	options.missingTreeNodes = true
	_, result, err := runHealthyCeph(t, options)
	if err != nil {
		t.Fatalf("missing tree nodes should be explicit partial, got error: %v", err)
	}
	inv := cephResultOf(t, result)
	cluster := inv.Clusters[0]
	if inv.Status != StatusPartial || cluster.Status != StatusPartial || cluster.Dynamic.OSDTree.Known || cluster.Dynamic.TreeCounts.Known {
		t.Fatalf("inv=%q cluster=%q treeKnown=%v countsKnown=%v", inv.Status, cluster.Status, cluster.Dynamic.OSDTree.Known, cluster.Dynamic.TreeCounts.Known)
	}
	if !cluster.Dynamic.OSDs.Known || len(cluster.Dynamic.OSDs.Value) != 216 {
		t.Fatalf("metadata fallback osds = %d", len(cluster.Dynamic.OSDs.Value))
	}
	for _, osd := range cluster.Dynamic.OSDs.Value {
		if osd.Status != "unknown" || osd.DeviceClass != "unknown" || osd.HostKnown || osd.Version != normalVersion {
			t.Fatalf("metadata-only osd = %+v", osd)
		}
	}
	raw, _ := json.Marshal(inv)
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)
	clusterDoc := decoded["clusters"].([]any)[0].(map[string]any)
	dynamic := clusterDoc["dynamic"].(map[string]any)
	if dynamic["osd_tree"] != "unknown" || dynamic["tree_counts"] != "unknown" {
		t.Fatalf("tree fields = %#v / %#v", dynamic["osd_tree"], dynamic["tree_counts"])
	}
	if dynamic["osds"].([]any)[0].(map[string]any)["status"] != "unknown" {
		t.Fatalf("osd status guessed: %#v", dynamic["osds"].([]any)[0])
	}
}

func TestCephInventoryPermissionAndConfigFailuresAreClassified(t *testing.T) {
	cases := []struct {
		name         string
		command      string
		result       CommandResult
		transportErr error
		code         string
	}{
		{"permission denied rc13", cmdStatus, CommandResult{ExitCode: 13, Stderr: []byte("Error initializing cluster client: Permission denied (13) RAW-MARKER-stderr")}, nil, "permission_denied"},
		{"rc0 stderr config unreadable", cmdStatus, CommandResult{ExitCode: 0, Stdout: []byte(`{"cluster":{"fsid":"` + syntheticFSIDA + `"}}`), Stderr: []byte("monclient: error reading config file /etc/ceph/ceph.conf RAW-MARKER-stderr")}, nil, "config_unreadable"},
		{"rc0 stderr error is not success", cmdStatus, CommandResult{ExitCode: 0, Stdout: []byte(`{"cluster":{"fsid":"` + syntheticFSIDA + `"},"health":{"status":"HEALTH_OK"}}`), Stderr: []byte("monclient: RAW-MARKER monclient failure")}, nil, "stderr_error"},
		{"rc1 keyring permission is config unreadable", cmdStatus, CommandResult{ExitCode: 1, Stderr: []byte("unable to parse config /etc/ceph/ceph.conf: permission denied RAW-MARKER-keyring")}, nil, "config_unreadable"},
		{"command missing", cmdStatus, CommandResult{}, fmt.Errorf("exec: %q: %w", "ceph", exec.ErrNotFound), "command_missing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := buildCephFixture(defaultFixtureOptions())
			calls := 0
			runner := &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
				calls++
				if err := ValidateCommand(argv); err != nil {
					return CommandResult{}, err
				}
				if strings.Join(argv, " ") == tc.command {
					return tc.result, tc.transportErr
				}
				return fixture.outputs[strings.Join(argv, " ")], nil
			}}
			result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
			var collectErr *CollectError
			if !errors.As(err, &collectErr) || collectErr.Code != tc.code || collectErr.Command != cmdStatus {
				t.Fatalf("err = %#v", err)
			}
			inv := cephResultOf(t, result)
			if inv.Status != StatusError || inv.Reason != tc.code || len(inv.Clusters) != 0 {
				t.Fatalf("status=%q reason=%q clusters=%d", inv.Status, inv.Reason, len(inv.Clusters))
			}
			if calls != 1 {
				t.Fatalf("calls after fatal ceph -s failure = %d", calls)
			}
			found := false
			for _, missing := range inv.Missing {
				if missing.Command == cmdStatus && missing.Reason == tc.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing = %+v", inv.Missing)
			}
			raw, _ := json.Marshal(inv)
			combined := err.Error() + " " + result.Summary + " " + string(raw)
			assertAbsentMarkers(t, combined, []string{"RAW-MARKER", syntheticFSIDA, "Permission denied", "ceph.conf", "monclient", "/etc/ceph"})
		})
	}
}

func TestCephInventoryPartialPermissionAndMissingCommand(t *testing.T) {
	t.Run("versions permission denied", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		runner := &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
			name := strings.Join(argv, " ")
			if name == cmdVersions {
				return CommandResult{ExitCode: 1, Stderr: []byte("Error initializing cluster client: Permission denied (13) RAW-MARKER-stderr")}, nil
			}
			return fixture.outputs[name], nil
		}}
		result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("partial permission must not be fatal: %v", err)
		}
		inv := cephResultOf(t, result)
		if inv.Status != StatusPartial || inv.Reason != "permission_denied" || len(inv.Clusters) != 1 {
			t.Fatalf("status=%q reason=%q clusters=%d", inv.Status, inv.Reason, len(inv.Clusters))
		}
		cluster := inv.Clusters[0]
		if cluster.Status != StatusPartial || cluster.Static.Versions.Mon.Known || cluster.Static.Versions.OSD.Known {
			t.Fatalf("cluster status=%q versions=%+v", cluster.Status, cluster.Static.Versions)
		}
		if !cluster.Dynamic.OSDTree.Known || !cluster.Dynamic.OSDCounts.Value.Up.Known || cluster.Dynamic.Health != "OK" {
			t.Fatalf("independent observations must remain: %+v", cluster.Dynamic)
		}
		found := false
		for _, missing := range inv.Missing {
			if missing.Command == cmdVersions && missing.Reason == "permission_denied" {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing = %+v", inv.Missing)
		}
		for _, evidence := range inv.Evidence {
			if evidence.Command == cmdVersions && evidence.Outcome != "permission_denied" {
				t.Fatalf("versions evidence = %+v", evidence)
			}
		}
		raw, _ := json.Marshal(inv)
		assertAbsentMarkers(t, string(raw)+result.Summary, []string{"RAW-MARKER", syntheticFSIDA, "Permission denied", "synthetic-host", "192.0.2.216"})
	})
	t.Run("radosgw-admin missing", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		runner := &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
			name := strings.Join(argv, " ")
			if name == cmdRGWVersion {
				return CommandResult{}, fmt.Errorf("exec: %q: %w", "radosgw-admin", exec.ErrNotFound)
			}
			return fixture.outputs[name], nil
		}}
		result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("missing radosgw-admin must be partial, got error: %v", err)
		}
		inv := cephResultOf(t, result)
		cluster := inv.Clusters[0]
		if inv.Status != StatusPartial || cluster.Status != StatusPartial || cluster.Static.RGWAdminVersion.Known {
			t.Fatalf("inv=%q cluster=%q rgwAdmin=%+v", inv.Status, cluster.Status, cluster.Static.RGWAdminVersion)
		}
		if !cluster.Dynamic.RGW.Known || cluster.Dynamic.RGW.Value.BinaryVersion != "unknown" || !cluster.Dynamic.RGW.Value.DaemonVersions.Known {
			t.Fatalf("rgw = %+v", cluster.Dynamic.RGW)
		}
		found := false
		for _, missing := range inv.Missing {
			if missing.Command == cmdRGWVersion && missing.Reason == "command_missing" {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing = %+v", inv.Missing)
		}
	})
	t.Run("rc0 stderr on osd tree is explicit partial", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		runner := &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
			name := strings.Join(argv, " ")
			if name == cmdOSDTree {
				return CommandResult{ExitCode: 0, Stdout: fixture.outputs[name].Stdout, Stderr: []byte("monclient: permission denied RAW-MARKER-stderr")}, nil
			}
			return fixture.outputs[name], nil
		}}
		result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("non-first rc0 stderr must be partial, got error: %v", err)
		}
		inv := cephResultOf(t, result)
		cluster := inv.Clusters[0]
		if inv.Status != StatusPartial || cluster.Dynamic.OSDTree.Known || cluster.Dynamic.TreeCounts.Known {
			t.Fatalf("inv=%q treeKnown=%v", inv.Status, cluster.Dynamic.OSDTree.Known)
		}
		found := false
		for _, missing := range inv.Missing {
			if missing.Command == cmdOSDTree && missing.Reason == "permission_denied" {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing = %+v", inv.Missing)
		}
		raw, _ := json.Marshal(inv)
		assertAbsentMarkers(t, string(raw)+result.Summary, []string{"RAW-MARKER", "monclient", syntheticFSIDA})
	})
}

func TestCephInventoryTimeoutReturnsPartialWhenClusterIdentified(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	runner := &stubCephRunner{run: func(ctx context.Context, argv []string) (CommandResult, error) {
		name := strings.Join(argv, " ")
		if name == cmdOSDTree {
			<-ctx.Done()
			return CommandResult{}, ctx.Err()
		}
		return fixture.outputs[name], nil
	}}
	input := CollectInput{Source: "synthetic-source", TimeoutMS: 20}
	start := time.Now()
	result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, input)})
	if time.Since(start) > 2*time.Second {
		t.Fatalf("timeout was not enforced promptly")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error must match DeadlineExceeded: %v", err)
	}
	var collectErr *CollectError
	if !errors.As(err, &collectErr) || collectErr.Code != "timeout" || collectErr.Command != cmdOSDTree {
		t.Fatalf("classified error = %#v", err)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "timeout" || len(inv.Clusters) != 1 {
		t.Fatalf("status=%q reason=%q clusters=%d", inv.Status, inv.Reason, len(inv.Clusters))
	}
	cluster := inv.Clusters[0]
	if cluster.Status != StatusPartial || cluster.Static.Versions.OSD.Known != true || cluster.Dynamic.Health != "OK" || cluster.Dynamic.OSDTree.Known || cluster.Dynamic.OSDs.Known {
		t.Fatalf("partial timeout cluster unexpected: %+v", cluster)
	}
	if len(runner.calls) != 3 {
		t.Fatalf("calls after timeout = %d", len(runner.calls))
	}
	foundTimeout, foundSkipped := false, false
	for _, missing := range inv.Missing {
		if missing.Command == cmdOSDTree && missing.Reason == "timeout" {
			foundTimeout = true
		}
		if missing.Command == cmdOSDMetadata && missing.Reason == "timeout" {
			foundSkipped = true
		}
	}
	if !foundTimeout || !foundSkipped {
		t.Fatalf("missing = %+v", inv.Missing)
	}
	foundEvidence := false
	for _, evidence := range inv.Evidence {
		if evidence.Command == cmdOSDTree && evidence.Outcome == "timeout" {
			foundEvidence = true
		}
	}
	if !foundEvidence {
		t.Fatalf("evidence missing timeout: %+v", inv.Evidence)
	}
	raw, _ := json.Marshal(inv)
	assertAbsentMarkers(t, string(raw)+result.Summary+err.Error(), []string{"RAW-MARKER", syntheticFSIDA, "synthetic-host", "deadline exceeded"})
}

func TestCephInventoryTimeoutBeforeAnyObservationReturnsClassifiedError(t *testing.T) {
	runner := &stubCephRunner{run: func(ctx context.Context, _ []string) (CommandResult, error) {
		<-ctx.Done()
		return CommandResult{}, ctx.Err()
	}}
	input := CollectInput{Source: "synthetic-source", TimeoutMS: 10}
	result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, input)})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error must match DeadlineExceeded: %v", err)
	}
	var collectErr *CollectError
	if !errors.As(err, &collectErr) || collectErr.Code != "timeout" {
		t.Fatalf("classified error = %v", err)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusError || inv.Reason != "timeout" || len(inv.Clusters) != 0 {
		t.Fatalf("status=%q reason=%q clusters=%d", inv.Status, inv.Reason, len(inv.Clusters))
	}
	if len(runner.calls) != 1 {
		t.Fatalf("calls after timeout = %d", len(runner.calls))
	}
}

func TestCephInventorySizeLimitIsExplicit(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	budget := int64(len(fixture.outputs[cmdStatus].Stdout) + len(fixture.outputs[cmdVersions].Stdout) + 10)
	result, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source", MaxBytes: budget})})
	var collectErr *CollectError
	if !errors.As(err, &collectErr) || collectErr.Code != "size_limit" {
		t.Fatalf("err = %v", err)
	}
	inv := cephResultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "size_limit" || len(inv.Clusters) != 1 {
		t.Fatalf("status=%q reason=%q clusters=%d", inv.Status, inv.Reason, len(inv.Clusters))
	}
	cluster := inv.Clusters[0]
	if cluster.Status != StatusPartial || !cluster.Static.Versions.OSD.Known || cluster.Dynamic.OSDTree.Known || cluster.Dynamic.OSDs.Known {
		t.Fatalf("oversized responses must not be parsed: %+v", cluster)
	}
	if inv.Limits.MaxBytes != budget {
		t.Fatalf("limits = %+v", inv.Limits)
	}
	found := false
	for _, missing := range inv.Missing {
		if missing.Command == cmdOSDTree && missing.Reason == "size_limit" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing = %+v", inv.Missing)
	}
	raw, _ := json.Marshal(inv)
	assertAbsentMarkers(t, string(raw)+result.Summary, []string{"RAW-MARKER", syntheticFSIDA, "synthetic-host", "192.0.2.216"})

	result2, err2 := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source", MaxBytes: 16})})
	var tinyErr *CollectError
	if !errors.As(err2, &tinyErr) || tinyErr.Code != "size_limit" {
		t.Fatalf("tiny budget err = %v", err2)
	}
	inv2 := cephResultOf(t, result2)
	if inv2.Status != StatusError || inv2.Reason != "size_limit" || len(inv2.Clusters) != 0 {
		t.Fatalf("tiny budget result = %+v", inv2)
	}
}

func TestCephInventoryMalformedResponsesAreExplicit(t *testing.T) {
	t.Run("partial malformed versions", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		runner := &stubCephRunner{run: func(_ context.Context, argv []string) (CommandResult, error) {
			name := strings.Join(argv, " ")
			if name == cmdVersions {
				return CommandResult{ExitCode: 0, Stdout: []byte(`{"mon":RAW-MARKER-malformed`)}, nil
			}
			return fixture.outputs[name], nil
		}}
		result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("single malformed command must be explicit partial, got error: %v", err)
		}
		inv := cephResultOf(t, result)
		cluster := inv.Clusters[0]
		if inv.Status != StatusPartial || inv.Reason != "malformed" || cluster.Status != StatusPartial || cluster.Static.Versions.OSD.Known {
			t.Fatalf("status=%q reason=%q cluster=%q versionsKnown=%v", inv.Status, inv.Reason, cluster.Status, cluster.Static.Versions.OSD.Known)
		}
		if !cluster.Dynamic.OSDs.Known || !cluster.Dynamic.PG.Known || !cluster.Dynamic.Capacity.Known {
			t.Fatalf("valid observations must remain")
		}
		raw, _ := json.Marshal(inv)
		assertAbsentMarkers(t, string(raw)+result.Summary, []string{"RAW-MARKER", syntheticFSIDA, "synthetic-host"})
	})
	t.Run("malformed versions count", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		fixture.outputs[cmdVersions] = CommandResult{ExitCode: 0, Stdout: []byte(`{"mon":{"ceph version 14.2.8":"bad-count"}}`)}
		result, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inv := cephResultOf(t, result)
		if inv.Status != StatusPartial || inv.Reason != "malformed" {
			t.Fatalf("status=%q reason=%q", inv.Status, inv.Reason)
		}
		for _, evidence := range inv.Evidence {
			if evidence.Command == cmdVersions && evidence.Outcome != "malformed" {
				t.Fatalf("versions evidence = %+v", evidence)
			}
		}
	})
	t.Run("ceph -s malformed is fatal", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		fixture.outputs[cmdStatus] = CommandResult{ExitCode: 0, Stdout: []byte(`{"cluster":RAW-MARKER-malformed`)}
		result, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		var collectErr *CollectError
		if !errors.As(err, &collectErr) || collectErr.Code != "malformed" {
			t.Fatalf("err = %v", err)
		}
		inv := cephResultOf(t, result)
		if inv.Status != StatusError || inv.Reason != "malformed" || len(inv.Clusters) != 0 {
			t.Fatalf("result = %+v", inv)
		}
		raw, _ := json.Marshal(inv)
		assertAbsentMarkers(t, string(raw)+err.Error(), []string{"RAW-MARKER", syntheticFSIDA})
	})
	t.Run("osd tree malformed keeps metadata osds unknown", func(t *testing.T) {
		fixture := buildCephFixture(defaultFixtureOptions())
		fixture.outputs[cmdOSDTree] = CommandResult{ExitCode: 0, Stdout: []byte(`{"nodes":"RAW-MARKER-not-an-array"}`)}
		result, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inv := cephResultOf(t, result)
		cluster := inv.Clusters[0]
		if inv.Status != StatusPartial || cluster.Dynamic.OSDTree.Known || !cluster.Dynamic.OSDs.Known || cluster.Dynamic.OSDs.Value[0].Status != "unknown" {
			t.Fatalf("status=%q tree=%v osds=%v", inv.Status, cluster.Dynamic.OSDTree.Known, cluster.Dynamic.OSDs.Known)
		}
		raw, _ := json.Marshal(inv)
		assertAbsentMarkers(t, string(raw), []string{"RAW-MARKER", syntheticFSIDA, "synthetic-host"})
	})

}

func TestCephInventoryCommandWhitelist(t *testing.T) {
	expected := []string{
		"ceph -s --format json",
		"ceph versions --format json",
		"ceph osd tree --format json",
		"ceph osd metadata --format json",
		"ceph pg stat --format json",
		"ceph df --format json",
		"radosgw-admin --version",
	}
	allowed := AllowedCommands()
	if len(allowed) != len(expected) {
		t.Fatalf("allowed = %+v", allowed)
	}
	for index := range expected {
		if allowed[index] != expected[index] {
			t.Fatalf("allowed[%d] = %q, want %q", index, allowed[index], expected[index])
		}
	}
	allowed[0] = "ceph osd create"
	if AllowedCommands()[0] != expected[0] {
		t.Fatalf("AllowedCommands must return a copy")
	}
	for _, spec := range commandCatalog {
		if err := ValidateCommand(spec.argv); err != nil {
			t.Fatalf("whitelisted command rejected: %v", spec.argv)
		}
	}
	rejected := [][]string{
		{"ceph", "osd", "create", "0"},
		{"ceph", "osd", "destroy", "0"},
		{"ceph", "osd", "purge", "0"},
		{"ceph", "osd", "rm", "0"},
		{"ceph", "osd", "reweight", "0", "0.9"},
		{"ceph", "osd", "out", "0"},
		{"ceph", "osd", "in", "0"},
		{"ceph", "osd", "down", "0"},
		{"ceph", "osd", "scrub", "0"},
		{"ceph", "osd", "deep-scrub", "0"},
		{"ceph", "pg", "repair", "1.0"},
		{"ceph", "pg", "scrub", "1.0"},
		{"ceph", "pg", "force-recovery", "1.0"},
		{"ceph", "osd", "pool", "create", "RAW-MARKER-business-pool", "128"},
		{"ceph", "osd", "pool", "set", "RAW-MARKER-business-pool", "size", "3"},
		{"ceph", "osd", "pool", "delete", "RAW-MARKER-business-pool", "--yes-i-really-really-mean-it"},
		{"ceph", "crush", "add", "osd.0", "1.0", "host=x"},
		{"ceph", "crush", "rule", "create-simple", "x", "x", "x"},
		{"ceph", "mgr", "module", "enable", "dashboard"},
		{"ceph", "mgr", "module", "disable", "dashboard"},
		{"ceph", "config", "set", "mon", "x", "y"},
		{"ceph", "daemon", "osd.0", "start"},
		{"ceph", "daemon", "osd.0", "stop"},
		{"ceph", "daemon", "osd.0", "restart"},
		{"ceph", "tell", "osd.0", "something"},
		{"radosgw-admin", "bucket", "list"},
		{"radosgw-admin", "user", "create", "--uid=x"},
		{"radosgw-admin", "gc", "process"},
		{"ceph", "-s", "--format", "json", "--debug"},
		{"ceph", "-s", "--format", "json", "--connect-timeout", "1"},
		{"ceph", "versions", "--format", "json", "--extra"},
		{"ceph", "osd", "tree", "--format", "json", "--watch"},
		{"ceph", "osd", "metadata", "--format", "json", "extra"},
		{"ceph", "pg", "stat", "--format", "json", "--raw"},
		{"ceph", "df", "--format", "json", "--detail"},
		{"radosgw-admin", "--version", "--extra"},
		{"sh", "-c", "ceph -s --format json"},
		{"ceph", "osd", "tree", "--format", "json", ";", "rm", "-rf", "x"},
		{},
		{"ceph", "-s", "--format", "json", ""},
	}
	for _, argv := range rejected {
		if err := ValidateCommand(argv); err == nil {
			t.Fatalf("non-whitelisted command accepted: %v", argv)
		}
	}
	if _, err := (ExecRunner{}).Run(context.Background(), "ceph", "osd", "create", "0"); err == nil {
		t.Fatalf("ExecRunner must reject a write command before execution")
	}
	if _, err := (ExecRunner{}).Run(context.Background(), "sh", "-c", "ceph -s --format json"); err == nil {
		t.Fatalf("ExecRunner must reject a shell command")
	}
}

func TestCephInventoryGroupsByFSIDAndNeverMergesDifferentFSIDs(t *testing.T) {
	at := time.Date(2026, 12, 26, 3, 4, 5, 0, time.UTC)
	optionsA := defaultFixtureOptions()
	optionsB := defaultFixtureOptions()
	optionsB.fsid = syntheticFSIDB
	optionsB.version = "16.2.7"
	fixtureA := buildCephFixture(optionsA)
	fixtureB := buildCephFixture(optionsB)
	snapshotA := subsetSnapshot(fixtureA, at)
	snapshotB := subsetSnapshot(fixtureB, at)
	result := MergeSnapshots([]Snapshot{snapshotA, snapshotB})
	if result.Status != StatusOK || len(result.Clusters) != 2 || len(result.Missing) != 0 {
		t.Fatalf("status=%q clusters=%d missing=%+v", result.Status, len(result.Clusters), result.Missing)
	}
	byDigest := map[string]ClusterInventory{}
	for _, cluster := range result.Clusters {
		byDigest[cluster.Static.FSIDDigest] = cluster
	}
	clusterA, okA := byDigest[digestFSID(syntheticFSIDA)]
	clusterB, okB := byDigest[digestFSID(syntheticFSIDB)]
	if !okA || !okB || digestFSID(syntheticFSIDA) == digestFSID(syntheticFSIDB) {
		t.Fatalf("clusters not grouped independently: %+v", result.Clusters)
	}
	if clusterA.ID == clusterB.ID || clusterA.Static.Versions.OSD.Value[0].Version != normalVersion || clusterB.Static.Versions.OSD.Value[0].Version != "16.2.7" || clusterB.Static.RGWAdminVersion.Value != "16.2.7" {
		t.Fatalf("cross-cluster contamination: A=%+v B=%+v", clusterA.Static, clusterB.Static)
	}
	raw, _ := json.Marshal(result)
	assertAbsentMarkers(t, string(raw), []string{syntheticFSIDA, syntheticFSIDB, "RAW-MARKER", "synthetic-host", "192.0.2.216"})
}

func TestCephInventoryMergesSameFSIDComplementarySnapshots(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	early := time.Date(2026, 12, 26, 4, 0, 0, 0, time.UTC)
	late := time.Date(2026, 12, 26, 4, 5, 0, 0, time.UTC)
	snapshot1 := subsetSnapshot(fixture, early, cmdStatus, cmdVersions)
	snapshot2 := subsetSnapshot(fixture, late, cmdStatus, cmdOSDTree, cmdOSDMetadata, cmdPGStat, cmdDF, cmdRGWVersion)
	result := MergeSnapshots([]Snapshot{snapshot1, snapshot2})
	if len(result.Clusters) != 1 {
		t.Fatalf("same fsid clusters = %d", len(result.Clusters))
	}
	if result.Status != StatusOK || result.Reason != "" || len(result.Missing) != 0 {
		t.Fatalf("status=%q reason=%q missing=%+v", result.Status, result.Reason, result.Missing)
	}
	cluster := result.Clusters[0]
	if cluster.Status != StatusOK || len(cluster.Missing) != 0 || len(cluster.Conflicts) != 0 {
		t.Fatalf("cluster status=%q missing=%+v conflicts=%+v", cluster.Status, cluster.Missing, cluster.Conflicts)
	}
	if cluster.Static.ObservedAt != "2026-12-26T04:05:00Z" {
		t.Fatalf("observed_at = %q", cluster.Static.ObservedAt)
	}
	if !cluster.Static.Versions.OSD.Known || !cluster.Static.RGWAdminVersion.Known || !cluster.Dynamic.OSDTree.Known || !cluster.Dynamic.OSDs.Known || !cluster.Dynamic.PG.Known || !cluster.Dynamic.Capacity.Known || !cluster.Dynamic.RGW.Known {
		t.Fatalf("complementary fields not merged: %+v", cluster)
	}
	if cluster.Dynamic.OSDs.Value[0].Version != normalVersion || cluster.Dynamic.Capacity.Value.UsedRatio.Value != 0.25 || cluster.Dynamic.PG.Value.Count.Value != 11648 {
		t.Fatalf("merged values unexpected: firstOSD=%+v pg=%+v capacity=%+v", cluster.Dynamic.OSDs.Value[0], cluster.Dynamic.PG, cluster.Dynamic.Capacity)
	}
	if len(result.Evidence) != 8 {
		t.Fatalf("evidence entries = %d, want 8 (ceph -s twice plus six other commands)", len(result.Evidence))
	}
}

func TestCephInventorySameFSIDConflictIsExplicitNotSilentlyOverwritten(t *testing.T) {
	at := time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)
	fixtureOK := buildCephFixture(defaultFixtureOptions())
	optionsWarn := defaultFixtureOptions()
	optionsWarn.health = "HEALTH_WARN"
	fixtureWarn := buildCephFixture(optionsWarn)
	result := MergeSnapshots([]Snapshot{subsetSnapshot(fixtureOK, at), subsetSnapshot(fixtureWarn, at.Add(time.Minute))})
	if len(result.Clusters) != 1 {
		t.Fatalf("same fsid clusters = %d", len(result.Clusters))
	}
	cluster := result.Clusters[0]
	if cluster.Dynamic.Health != "OK" {
		t.Fatalf("first observed health must not be silently overwritten: %q", cluster.Dynamic.Health)
	}
	conflictFound := false
	for _, conflict := range cluster.Conflicts {
		if conflict == "health" {
			conflictFound = true
		}
	}
	if !conflictFound || cluster.Status != StatusPartial || result.Status != StatusPartial || result.Reason != "observation_conflict" {
		t.Fatalf("conflicts=%+v cluster=%q result=%q/%q", cluster.Conflicts, cluster.Status, result.Status, result.Reason)
	}
	warningFound := false
	for _, warning := range cluster.Summary.Warnings {
		if warning == "observation_conflict" {
			warningFound = true
		}
	}
	if !warningFound {
		t.Fatalf("warnings = %+v", cluster.Summary.Warnings)
	}
}

func TestCephInventoryLimitsAndInputValidation(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	runner := fixtureRunner(fixture)
	result, err := newTestCephHandler(runner).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source", TimeoutMS: 999999, MaxBytes: hardMaxBytes * 10})})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	limits := cephResultOf(t, result).Limits
	if limits.TimeoutMS != hardTimeoutMS || limits.MaxBytes != hardMaxBytes {
		t.Fatalf("limits = %+v", limits)
	}
	for _, input := range []CollectInput{{Source: "synthetic-source", TimeoutMS: -1}, {Source: "synthetic-source", MaxBytes: -1}} {
		_, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, input)})
		var collectErr *CollectError
		if !errors.As(err, &collectErr) || collectErr.Code != "invalid_limits" {
			t.Fatalf("negative limit err = %v", err)
		}
	}
	for code, rawInput := range map[string]json.RawMessage{
		"invalid_source": json.RawMessage(`{"project_id":"project-1","source":"bad host"}`),
		"invalid_input":  json.RawMessage(`{`),
	} {
		_, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: rawInput})
		var collectErr *CollectError
		if !errors.As(err, &collectErr) || collectErr.Code != code {
			t.Fatalf("%s err = %v", code, err)
		}
	}
	_, err = (&InventoryHandler{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"project-1"}`)})
	var collectErr *CollectError
	if !errors.As(err, &collectErr) || collectErr.Code != "target_binding_required" {
		t.Fatalf("unbound runner err = %v", err)
	}
}

func TestCephInventoryNormalFixtureUsesRealNautilusShapes(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	var statusDoc map[string]any
	if err := json.Unmarshal(fixture.outputs[cmdStatus].Stdout, &statusDoc); err != nil {
		t.Fatalf("status fixture JSON: %v", err)
	}
	if _, ok := statusDoc["mgrmap"]; !ok {
		t.Fatalf("normal status fixture must use real Nautilus top-level mgrmap")
	}
	if _, legacy := statusDoc["mgr"]; legacy {
		t.Fatalf("normal status fixture must not use legacy top-level mgr")
	}
	mgrmap, ok := statusDoc["mgrmap"].(map[string]any)
	if !ok || mgrmap["active_name"] == nil || mgrmap["available"] == nil || mgrmap["standbys"] == nil {
		t.Fatalf("mgrmap fixture fields = %#v", statusDoc["mgrmap"])
	}
	if _, ok := statusDoc["quorum_names"]; !ok {
		t.Fatalf("normal status fixture must carry root quorum_names")
	}
	monmap := statusDoc["monmap"].(map[string]any)
	if _, legacy := monmap["quorum_names"]; legacy {
		t.Fatalf("normal monmap fixture must not duplicate legacy quorum_names")
	}
	osdmap := statusDoc["osdmap"].(map[string]any)
	if _, ok := osdmap["num_up_osds"]; !ok {
		t.Fatalf("outer osdmap must carry num_up_osds")
	}
	inner := osdmap["osdmap"].(map[string]any)
	for _, computed := range []string{"num_up_osds", "num_in_osds", "num_down_osds", "num_out_osds"} {
		if _, exists := inner[computed]; exists {
			t.Fatalf("nested osdmap dump must not carry computed %s", computed)
		}
	}

	var versionsDoc map[string]any
	if err := json.Unmarshal(fixture.outputs[cmdVersions].Stdout, &versionsDoc); err != nil {
		t.Fatalf("versions fixture JSON: %v", err)
	}
	wrapped, ok := versionsDoc["version"].(map[string]any)
	if !ok {
		t.Fatalf("normal versions fixture must use real Nautilus top-level version wrapper: %#v", versionsDoc)
	}
	for _, role := range []string{"mon", "mgr", "osd", "rgw"} {
		if _, ok := wrapped[role]; !ok {
			t.Fatalf("wrapped versions fixture lacks role %q", role)
		}
		if _, flat := versionsDoc[role]; flat {
			t.Fatalf("normal versions fixture must not also expose flat role %q", role)
		}
	}
}

func TestCephInventoryRealWrappedVersionsAndMgrmapNormalize(t *testing.T) {
	_, result, err := runHealthyCeph(t, defaultFixtureOptions())
	if err != nil {
		t.Fatalf("Handle real shapes: %v", err)
	}
	inv := cephResultOf(t, result)
	cluster := inv.Clusters[0]
	if inv.Status != StatusOK || cluster.Static.Versions.OSD.Known == false || cluster.Static.Versions.Mgr.Known == false {
		t.Fatalf("wrapped versions not normalized: status=%q versions=%+v", inv.Status, cluster.Static.Versions)
	}
	if !cluster.Dynamic.Mgr.Known || !cluster.Dynamic.Mgr.Value.Available.Known || !cluster.Dynamic.Mgr.Value.Available.Value {
		t.Fatalf("mgrmap not normalized: %+v", cluster.Dynamic.Mgr)
	}
	if len(cluster.Missing) != 0 || len(inv.Missing) != 0 {
		t.Fatalf("real Nautilus shapes must be complete: clusterMissing=%+v resultMissing=%+v", cluster.Missing, inv.Missing)
	}
}

func TestCephInventoryLegacyFlatSyntheticShapeStillParses(t *testing.T) {
	options := defaultFixtureOptions()
	options.legacyFlatVersions = true
	options.legacyFlatMgr = true
	_, result, err := runHealthyCeph(t, options)
	if err != nil {
		t.Fatalf("Handle legacy flat shape: %v", err)
	}
	inv := cephResultOf(t, result)
	cluster := inv.Clusters[0]
	if inv.Status != StatusOK || !cluster.Static.Versions.OSD.Known || !cluster.Dynamic.Mgr.Known || !cluster.Dynamic.Mgr.Value.Available.Value {
		t.Fatalf("legacy flat compatibility broken: status=%q osdKnown=%v mgrKnown=%v", inv.Status, cluster.Static.Versions.OSD.Known, cluster.Dynamic.Mgr.Known)
	}
}

func TestCephInventoryWrappedVersionsDoNotFallBackToFlatTopLevel(t *testing.T) {
	fixture := buildCephFixture(defaultFixtureOptions())
	var doc map[string]any
	if err := json.Unmarshal(fixture.outputs[cmdVersions].Stdout, &doc); err != nil {
		t.Fatalf("versions fixture JSON: %v", err)
	}
	// Wrapper present but missing roles; flat top-level role maps must not mask it.
	flat := buildCephFixture(defaultFixtureOptions())
	var flatDoc map[string]any
	_ = json.Unmarshal(flat.outputs[cmdVersions].Stdout, &flatDoc)
	flatRoles := flatDoc["version"].(map[string]any)
	doc = map[string]any{"version": map[string]any{"mon": flatRoles["mon"], "mgr": flatRoles["mgr"], "rgw": flatRoles["rgw"]}, "osd": flatRoles["osd"]}
	raw, _ := json.Marshal(doc)
	fixture.outputs[cmdVersions] = CommandResult{ExitCode: 0, Stdout: raw}
	result, err := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
	if err != nil {
		t.Fatalf("wrapped missing role should be partial, got error: %v", err)
	}
	inv := cephResultOf(t, result)
	cluster := inv.Clusters[0]
	if inv.Status != StatusPartial || cluster.Static.Versions.OSD.Known {
		t.Fatalf("flat top-level osd must not override wrapper: status=%q osd=%+v", inv.Status, cluster.Static.Versions.OSD)
	}
	found := false
	for _, item := range cluster.Missing {
		if item.Field == "versions.osd" && item.Command == cmdVersions {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing wrapped osd role not recorded: %+v", cluster.Missing)
	}
	// Invalid wrapper type is malformed, not silently replaced by flat keys.
	fixture.outputs[cmdVersions] = CommandResult{ExitCode: 0, Stdout: []byte(`{"version":"RAW-MARKER-bad-wrapper","mon":{"x":1}}`)}
	result2, err2 := newTestCephHandler(fixtureRunner(fixture)).Handle(context.Background(), capapi.Request{Input: cephInputJSON(t, CollectInput{Source: "synthetic-source"})})
	if err2 != nil {
		t.Fatalf("bad wrapper should be partial, got error: %v", err2)
	}
	inv2 := cephResultOf(t, result2)
	if inv2.Status != StatusPartial || inv2.Reason != "malformed" {
		t.Fatalf("bad wrapper status=%q reason=%q", inv2.Status, inv2.Reason)
	}
	raw2, _ := json.Marshal(inv2)
	assertAbsentMarkers(t, string(raw2), []string{"RAW-MARKER"})
}

func TestCephInventoryMgrmapUnavailableAndMissing(t *testing.T) {
	t.Run("mgrmap unavailable triggers warning", func(t *testing.T) {
		options := defaultFixtureOptions()
		options.health = "HEALTH_WARN"
		options.mgrUnavailable = true
		_, result, err := runHealthyCeph(t, options)
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		cluster := cephResultOf(t, result).Clusters[0]
		if !cluster.Dynamic.Mgr.Known || !cluster.Dynamic.Mgr.Value.Available.Known || cluster.Dynamic.Mgr.Value.Available.Value {
			t.Fatalf("mgrmap unavailable not normalized: %+v", cluster.Dynamic.Mgr)
		}
		warnings := map[string]bool{}
		for _, warning := range cluster.Summary.Warnings {
			warnings[warning] = true
		}
		if !warnings["mgr_unavailable"] || !warnings["health_warn"] {
			t.Fatalf("warnings = %+v", cluster.Summary.Warnings)
		}
	})
	t.Run("mgrmap missing is explicit unknown partial", func(t *testing.T) {
		options := defaultFixtureOptions()
		options.missingMgr = true
		_, result, err := runHealthyCeph(t, options)
		if err != nil {
			t.Fatalf("missing mgrmap should be partial, got error: %v", err)
		}
		inv := cephResultOf(t, result)
		cluster := inv.Clusters[0]
		if inv.Status != StatusPartial || cluster.Dynamic.Mgr.Known {
			t.Fatalf("status=%q mgrKnown=%v", inv.Status, cluster.Dynamic.Mgr.Known)
		}
		raw, _ := json.Marshal(cluster.Dynamic)
		var dynamicDoc map[string]any
		_ = json.Unmarshal(raw, &dynamicDoc)
		if dynamicDoc["mgr"] != "unknown" {
			t.Fatalf("mgr field = %#v, want unknown", dynamicDoc["mgr"])
		}
		fields := map[string]bool{}
		for _, item := range cluster.Missing {
			fields[item.Field] = true
		}
		if !fields["mgr.available"] || !fields["mgr.standby_count"] {
			t.Fatalf("missing fields = %+v", cluster.Missing)
		}
	})
}
