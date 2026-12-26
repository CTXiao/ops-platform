package backend

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	vProject = "synth-project-virt"
	vHostID  = "synth-host-virt-a"
	domA     = "synth-domain-secret-a"
	domB     = "synth-domain-secret-b"
	domC     = "synth-domain-secret-c"
	domD     = "synth-domain-secret-d"
)

func fixedVirtClock() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

type fakeVirtRunner struct {
	mu      sync.Mutex
	outputs map[string][]byte
	errs    map[string]error
	delays  map[string]time.Duration
	calls   [][]string
}

func newFakeVirtRunner() *fakeVirtRunner {
	runner := &fakeVirtRunner{
		outputs: map[string][]byte{},
		errs:    map[string]error{},
		delays:  map[string]time.Duration{},
	}
	runner.installDefaults()
	return runner
}

func (f *fakeVirtRunner) setOutput(key, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.outputs[key] = []byte(value)
	delete(f.errs, key)
}

func (f *fakeVirtRunner) setError(key string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.errs[key] = err
}

func (f *fakeVirtRunner) setDelay(key string, delay time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delays[key] = delay
}

func (f *fakeVirtRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	key := strings.Join(args, " ")
	f.mu.Lock()
	f.calls = append(f.calls, append([]string(nil), args...))
	output := f.outputs[key]
	err := f.errs[key]
	delay := f.delays[key]
	f.mu.Unlock()
	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if err != nil {
		return nil, err
	}
	if output == nil {
		return nil, ErrUnavailable
	}
	return append([]byte(nil), output...), nil
}

func (f *fakeVirtRunner) callSnapshot() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]string, len(f.calls))
	for index, call := range f.calls {
		out[index] = append([]string(nil), call...)
	}
	return out
}

func (f *fakeVirtRunner) installDefaults() {
	f.setOutput("version", `Compiled against library: libvirt 9.0.0
Using library: libvirt 9.0.0
Using API: QEMU 9.0.0
Running hypervisor: QEMU 8.2.0
Host name: SYNTH-HOST-NAME-SECRET
`)
	f.setOutput("list --all", ` Id   Name                     State
------------------------------------------
 1    `+domA+`   running
 2    `+domB+`   paused
 -    `+domC+`   shut off
 4    `+domD+`   crashed
`)
	f.setOutput("dominfo "+domA, `Id:            1
Name:          `+domA+`
UUID:          00000000-0000-4000-8000-00000000000a
OS Type:       hvm
State:         running
CPU(s):        2
CPU time:      12.3s
Max memory:    2097152 KiB
Used memory:   1048576 KiB
Persistent:    yes
Autostart:     disable
Managed save:  no
`)
	f.setOutput("dominfo "+domB, `Id:            2
Name:          `+domB+`
UUID:          00000000-0000-4000-8000-00000000000b
OS Type:       hvm
State:         paused
CPU(s):        4
Max memory:    4194304 KiB
Used memory:   2097152 KiB
Persistent:    yes
Autostart:     enable
`)
	f.setOutput("dominfo "+domC, `Id:            -
Name:          `+domC+`
UUID:          00000000-0000-4000-8000-00000000000c
OS Type:       hvm
State:         shut off
CPU(s):        1
Max memory:    1048576 KiB
Used memory:   0 KiB
Persistent:    yes
Autostart:     disable
`)
	f.setOutput("dominfo "+domD, `Id:            4
Name:          `+domD+`
UUID:          00000000-0000-4000-8000-00000000000d
OS Type:       hvm
State:         crashed
CPU(s):        8
Max memory:    8388608 KiB
Used memory:   4194304 KiB
Persistent:    no
Autostart:     disable
`)

	f.setOutput("domstats "+domA, `Domain: '`+domA+`'
  state.state=1
  state.reason=0
  cpu.time=123456789000
  vcpu.current=2
  vcpu.maximum=2
  balloon.current=1048576
  balloon.maximum=2097152
`)
	f.setOutput("domstats "+domB, `Domain: '`+domB+`'
  state.state=3
  cpu.time=222222222000
  vcpu.current=4
  balloon.current=2097152
`)
	f.setOutput("domstats "+domC, `Domain: '`+domC+`'
  state.state=5
  cpu.time=0
  vcpu.current=0
  balloon.current=0
`)
	f.setOutput("domstats "+domD, `Domain: '`+domD+`'
  state.state=6
  cpu.time=333333333000
  vcpu.current=8
  balloon.current=4194304
`)

	f.setOutput("domblklist "+domA+" --details", ` Type   Device   Target   Source
---------------------------------------------------------------
 file   disk     vda      /synthetic/disks/SYNTH-DISK-PATH-SECRET-a.qcow2
 file   disk     vdb      /synthetic/disks/SYNTH-DISK-PATH-SECRET-a2.qcow2
 file   cdrom    hdc      /synthetic/disks/SYNTH-ISO-SECRET.iso
`)
	f.setOutput("domblklist "+domB+" --details", ` Type   Device   Target   Source
---------------------------------------------------------------
 file   disk     vda      /synthetic/disks/SYNTH-DISK-PATH-SECRET-b.qcow2
`)
	f.setOutput("domblklist "+domC+" --details", ` Type   Device   Target   Source
---------------------------------------------------------------
`)
	f.setOutput("domblklist "+domD+" --details", ` Type   Device   Target   Source
---------------------------------------------------------------
 block  disk     vda      /dev/SYNTH-BLOCK-SECRET-d
`)

	f.setOutput("domblkinfo "+domA+" vda", "Capacity:       20971520\nAllocation:     10485760\nPhysical:       10485760\n")
	f.setOutput("domblkinfo "+domA+" vdb", "Capacity:       1048576\nAllocation:     1048576\nPhysical:       1048576\n")
	f.setOutput("domblkinfo "+domB+" vda", "Capacity:       41943040\nAllocation:     41943040\nPhysical:       41943040\n")
	f.setOutput("domblkinfo "+domD+" vda", "Capacity:       83886080\nAllocation:     83886080\nPhysical:       83886080\n")

	f.setOutput("domiflist "+domA, ` Interface   Type      Source                Model    MAC
------------------------------------------------------------------
 vnet0       network   synth-net-secret-a    virtio   02:00:00:00:00:a1
 vnet1       bridge    synth-br-secret-a     e1000    02:00:00:00:00:a2
`)
	f.setOutput("domiflist "+domB, ` Interface   Type      Source                Model    MAC
------------------------------------------------------------------
 vnet2       direct    synth-src-secret-b    virtio   02:00:00:00:00:b1
`)
	f.setOutput("domiflist "+domC, ` Interface   Type      Source                Model    MAC
------------------------------------------------------------------
`)
	f.setOutput("domiflist "+domD, ` Interface   Type      Source                Model    MAC
------------------------------------------------------------------
 vnet3       network   synth-net-secret-d    virtio   02:00:00:00:00:d1
 vnet4       network   synth-net-secret-d2   virtio   02:00:00:00:00:d2
`)
}

const vCredentialID = "synth-cred-virt"

type syntheticVirtResolver struct {
	projectID string
	hostID    string
	err       error
	calls     int
	ids       []string
}

func (r *syntheticVirtResolver) Resolve(_ context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	r.calls++
	r.ids = append(r.ids, credentialID)
	if r.err != nil {
		return capapi.CredentialMaterial{}, r.err
	}
	return capapi.CredentialMaterial{
		ID:     credentialID,
		TypeID: "virt_readonly",
		Fields: map[string]string{
			"project_id": r.projectID,
			"host_id":    r.hostID,
			"token":      "SYNTH-VIRT-TOKEN-MUST-NOT-LEAK",
			"password":   "SYNTH-VIRT-PASSWORD-MUST-NOT-LEAK",
			"uri_ref":    "SYNTH-VIRT-URI-MUST-NOT-LEAK",
		},
	}, nil
}

var syntheticVirtResolvers = map[*Handler]*syntheticVirtResolver{}

func bindVirtHandler(h *Handler, projectID, hostID string) *syntheticVirtResolver {
	resolver := &syntheticVirtResolver{projectID: projectID, hostID: hostID}
	syntheticVirtResolvers[h] = resolver
	return resolver
}

func newVirtHandler(runner CommandRunner, options ...Option) *Handler {
	base := []Option{WithRunner(runner), WithClock(fixedVirtClock)}
	base = append(base, options...)
	h := NewHandler(base...)
	bindVirtHandler(h, vProject, vHostID)
	return h
}

func virtInput(extra map[string]any) json.RawMessage {
	value := map[string]any{"credential_id": vCredentialID, "project_id": vProject, "host_id": vHostID}
	for key, item := range extra {
		value[key] = item
	}
	raw, _ := json.Marshal(value)
	return raw
}

func runVirtWithCredentials(t *testing.T, h *Handler, ctx context.Context, input json.RawMessage, timeout time.Duration, credentials capapi.CredentialResolver) (Inventory, capapi.Result, []int, error) {
	t.Helper()
	if ctx == nil {
		ctx = context.Background()
	}
	var progress []int
	request := capapi.Request{
		ExecutionID:  "exec-synth-095",
		StageID:      "stage-synth",
		TaskID:       "task-synth",
		ActionID:     "action-synth",
		ModuleID:     "virt",
		CapabilityID: CapabilityCollect,
		Input:        input,
		Timeout:      timeout,
		Attempt:      1,
		MaxAttempts:  1,
		Credentials:  credentials,
		Progress: func(percent int, _ string) {
			progress = append(progress, percent)
		},
	}
	result, err := h.Handle(ctx, request)
	var inventory Inventory
	if result.Output != nil {
		output, ok := result.Output.(Inventory)
		if !ok {
			t.Fatalf("output type = %T, want Inventory", result.Output)
		}
		inventory = output
	}
	return inventory, result, progress, err
}

func runVirtResult(t *testing.T, h *Handler, ctx context.Context, input json.RawMessage, timeout time.Duration) (Inventory, capapi.Result, []int, error) {
	t.Helper()
	return runVirtWithCredentials(t, h, ctx, input, timeout, syntheticVirtResolvers[h])
}

func runVirt(t *testing.T, h *Handler, ctx context.Context, input json.RawMessage, timeout time.Duration) (Inventory, capapi.Result, []int) {
	t.Helper()
	inventory, result, progress, err := runVirtResult(t, h, ctx, input, timeout)
	if err != nil {
		t.Fatalf("Handle returned unexpected error: %v", err)
	}
	return inventory, result, progress
}

func virtCapability(t *testing.T, caps []CapabilityState, name string) CapabilityState {
	t.Helper()
	for _, state := range caps {
		if state.Name == name {
			return state
		}
	}
	t.Fatalf("capability state %q not found in %+v", name, caps)
	return CapabilityState{}
}

func domainByRef(t *testing.T, domains []DomainSummary, ref string) DomainSummary {
	t.Helper()
	for _, domain := range domains {
		if domain.Ref == ref {
			return domain
		}
	}
	t.Fatalf("domain ref %q not found", ref)
	return DomainSummary{}
}

func countVirtObjects(inventory Inventory, objectType string) int {
	count := 0
	for _, object := range inventory.Objects {
		if object.Type == objectType {
			count++
		}
	}
	return count
}

func assertVirtProgress(t *testing.T, progress []int) {
	t.Helper()
	if len(progress) == 0 || progress[len(progress)-1] != 100 {
		t.Fatalf("progress = %v, want final 100", progress)
	}
}

func assertVirtCallsReadOnly(t *testing.T, runner *fakeVirtRunner) {
	t.Helper()
	calls := runner.callSnapshot()
	if len(calls) == 0 {
		t.Fatal("no runner calls recorded")
	}
	for _, call := range calls {
		if !IsReadOnlyCommand(call) {
			t.Errorf("non-whitelisted command reached runner: %v", call)
		}
		if len(call) == 0 || !IsReadOnlyVerb(call[0]) {
			t.Errorf("non-read-only verb reached runner: %v", call)
		}
	}
}

func virtForbiddenMarkers() []string {
	return []string{
		vProject, vHostID, vCredentialID,
		"SYNTH-VIRT-TOKEN-MUST-NOT-LEAK", "SYNTH-VIRT-PASSWORD-MUST-NOT-LEAK", "SYNTH-VIRT-URI-MUST-NOT-LEAK",
		domA, domB, domC, domD,
		"00000000-0000-4000-8000-00000000000a", "00000000-0000-4000-8000-00000000000b", "00000000-0000-4000-8000-00000000000c", "00000000-0000-4000-8000-00000000000d",
		"02:00:00:00:00:a1", "02:00:00:00:00:a2", "02:00:00:00:00:b1", "02:00:00:00:00:d1", "02:00:00:00:00:d2",
		"SYNTH-DISK-PATH-SECRET", "/synthetic/disks", "SYNTH-ISO-SECRET", "SYNTH-BLOCK-SECRET", "/dev/",
		"synth-net-secret-a", "synth-br-secret-a", "synth-src-secret-b", "synth-net-secret-d",
		"SYNTH-HOST-NAME-SECRET",
	}
}

func assertVirtNoLeak(t *testing.T, payload []byte) {
	t.Helper()
	text := string(payload)
	for _, marker := range virtForbiddenMarkers() {
		if strings.Contains(text, marker) {
			t.Errorf("output leaked sensitive marker %q", marker)
		}
	}
}

func TestVirtInventorySyntheticSuccess(t *testing.T) {
	runner := newFakeVirtRunner()
	h := newVirtHandler(runner)
	inventory, result, progress := runVirt(t, h, nil, virtInput(nil), 2*time.Second)
	assertVirtProgress(t, progress)
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	if inventory.Mode != "read_only" || inventory.ObservedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("mode/observed_at = %q/%q", inventory.Mode, inventory.ObservedAt)
	}
	if !strings.HasPrefix(inventory.HostRef, "virt_host:") {
		t.Fatalf("host ref = %q", inventory.HostRef)
	}
	host := inventory.Host
	if host.Status != CapOK || host.Static.HypervisorType != "qemu" || host.Static.LibvirtVersion != "9.0.0" || host.Static.ToolVersion != "9.0.0" || host.Static.HypervisorVersion != "8.2.0" || host.Static.APIVersion != "9.0.0" {
		t.Fatalf("unexpected host static: %+v (status=%s)", host.Static, host.Status)
	}
	if appVersion := host.Static.APIVersion; appVersion != "9.0.0" {
		t.Fatalf("api version = %q", appVersion)
	}
	if host.Static.Status != CapOK || len(host.Static.MissingFields) != 0 {
		t.Fatalf("host static status/missing = %+v", host.Static)
	}
	dynHost := host.Dynamic
	if dynHost.HostRef != inventory.HostRef || dynHost.ObservedAt != inventory.ObservedAt {
		t.Fatalf("host dynamic ref/observed_at mismatch: %+v", dynHost)
	}
	for name, check := range map[string]struct {
		ptr  *int
		want int
	}{
		"domains_total": {dynHost.DomainsTotal, 4}, "running": {dynHost.Running, 1}, "paused": {dynHost.Paused, 1}, "shutoff": {dynHost.Shutoff, 1}, "crashed": {dynHost.Crashed, 1}, "unknown": {dynHost.Unknown, 0},
	} {
		if check.ptr == nil || *check.ptr != check.want {
			t.Errorf("host dynamic %s = %v, want %d", name, check.ptr, check.want)
		}
	}
	if len(inventory.Domains) != 4 || len(inventory.Static.Domains) != 4 || len(inventory.Dynamic.Domains) != 4 {
		t.Fatalf("domain counts = %d/%d/%d, want 4", len(inventory.Domains), len(inventory.Static.Domains), len(inventory.Dynamic.Domains))
	}
	domains := map[string]DomainSummary{}
	for _, domain := range inventory.Domains {
		domains[domain.Ref] = domain
		if domain.Status != CapOK || len(domain.MissingFields) != 0 || len(domain.Static.MissingFields) != 0 || len(domain.Dynamic.MissingFields) != 0 {
			t.Errorf("domain %s not clean ok: %+v", domain.Ref, domain)
		}
		if domain.HostRef != inventory.HostRef || domain.Dynamic.HostRef != inventory.HostRef || domain.Static.HostRef != inventory.HostRef {
			t.Errorf("domain %s host ref mismatch", domain.Ref)
		}
		if domain.Dynamic.ObservedAt != inventory.ObservedAt {
			t.Errorf("domain %s observed_at = %q", domain.Ref, domain.Dynamic.ObservedAt)
		}
	}
	refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
	refB := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domB)
	refC := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domC)
	refD := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domD)
	a := domainByRef(t, inventory.Domains, refA)
	b := domainByRef(t, inventory.Domains, refB)
	c := domainByRef(t, inventory.Domains, refC)
	d := domainByRef(t, inventory.Domains, refD)
	if a.Dynamic.State != DomainRunning || b.Dynamic.State != DomainPaused || c.Dynamic.State != DomainShutoff || d.Dynamic.State != DomainCrashed {
		t.Fatalf("domain states = %s/%s/%s/%s", a.Dynamic.State, b.Dynamic.State, c.Dynamic.State, d.Dynamic.State)
	}
	if a.Static.VCPUs == nil || *a.Static.VCPUs != 2 || a.Static.MaxMemoryMB == nil || *a.Static.MaxMemoryMB != 2048 || a.Static.OSType != "hvm" || a.Static.Persistent == nil || !*a.Static.Persistent || a.Static.Autostart == nil || *a.Static.Autostart {
		t.Fatalf("domain a static = %+v", a.Static)
	}
	if a.Static.DiskCount == nil || *a.Static.DiskCount != 2 || a.Static.DiskCapacityBytes == nil || *a.Static.DiskCapacityBytes != int64(20971520+1048576) {
		t.Fatalf("domain a disk summary = %+v", a.Static)
	}
	if a.Static.InterfaceCount == nil || *a.Static.InterfaceCount != 2 || len(a.Static.InterfaceTypes) != 2 || a.Static.InterfaceTypes["network"] != 1 || a.Static.InterfaceTypes["bridge"] != 1 {
		t.Fatalf("domain a interface summary = %+v", a.Static)
	}
	if a.Dynamic.VCPUCurrent == nil || *a.Dynamic.VCPUCurrent != 2 || a.Dynamic.MemoryUsedMB == nil || *a.Dynamic.MemoryUsedMB != 1024 || a.Dynamic.CPUTimeNS == nil || *a.Dynamic.CPUTimeNS != 123456789000 {
		t.Fatalf("domain a dynamic = %+v", a.Dynamic)
	}
	if b.Static.VCPUs == nil || *b.Static.VCPUs != 4 || b.Static.MaxMemoryMB == nil || *b.Static.MaxMemoryMB != 4096 || b.Static.Autostart == nil || !*b.Static.Autostart {
		t.Fatalf("domain b static = %+v", b.Static)
	}
	if b.Static.DiskCount == nil || *b.Static.DiskCount != 1 || b.Static.DiskCapacityBytes == nil || *b.Static.DiskCapacityBytes != 41943040 {
		t.Fatalf("domain b disk = %+v", b.Static)
	}
	if b.Static.InterfaceCount == nil || *b.Static.InterfaceCount != 1 || b.Static.InterfaceTypes["direct"] != 1 {
		t.Fatalf("domain b interface = %+v", b.Static)
	}
	if b.Dynamic.State != DomainPaused || b.Dynamic.VCPUCurrent == nil || *b.Dynamic.VCPUCurrent != 4 || b.Dynamic.MemoryUsedMB == nil || *b.Dynamic.MemoryUsedMB != 2048 || b.Dynamic.CPUTimeNS == nil || *b.Dynamic.CPUTimeNS != 222222222000 {
		t.Fatalf("domain b dynamic = %+v", b.Dynamic)
	}
	if c.Static.VCPUs == nil || *c.Static.VCPUs != 1 || c.Static.MaxMemoryMB == nil || *c.Static.MaxMemoryMB != 1024 || c.Static.DiskCount == nil || *c.Static.DiskCount != 0 || c.Static.DiskCapacityBytes == nil || *c.Static.DiskCapacityBytes != 0 {
		t.Fatalf("domain c static (observed zero disks) = %+v", c.Static)
	}
	if c.Static.InterfaceCount == nil || *c.Static.InterfaceCount != 0 || c.Static.InterfaceTypes == nil || len(c.Static.InterfaceTypes) != 0 {
		t.Fatalf("domain c interface (observed zero) = %+v", c.Static)
	}
	if c.Dynamic.State != DomainShutoff || c.Dynamic.VCPUCurrent == nil || *c.Dynamic.VCPUCurrent != 0 || c.Dynamic.MemoryUsedMB == nil || *c.Dynamic.MemoryUsedMB != 0 || c.Dynamic.CPUTimeNS == nil || *c.Dynamic.CPUTimeNS != 0 {
		t.Fatalf("domain c dynamic = %+v", c.Dynamic)
	}
	if d.Static.VCPUs == nil || *d.Static.VCPUs != 8 || d.Static.MaxMemoryMB == nil || *d.Static.MaxMemoryMB != 8192 || d.Static.Persistent == nil || *d.Static.Persistent || d.Static.Autostart == nil || *d.Static.Autostart {
		t.Fatalf("domain d static = %+v", d.Static)
	}
	if d.Static.DiskCount == nil || *d.Static.DiskCount != 1 || d.Static.DiskCapacityBytes == nil || *d.Static.DiskCapacityBytes != 83886080 {
		t.Fatalf("domain d disk = %+v", d.Static)
	}
	if d.Static.InterfaceCount == nil || *d.Static.InterfaceCount != 2 || d.Static.InterfaceTypes["network"] != 2 {
		t.Fatalf("domain d interface = %+v", d.Static)
	}
	if d.Dynamic.State != DomainCrashed || d.Dynamic.VCPUCurrent == nil || *d.Dynamic.VCPUCurrent != 8 || d.Dynamic.MemoryUsedMB == nil || *d.Dynamic.MemoryUsedMB != 4096 || d.Dynamic.CPUTimeNS == nil || *d.Dynamic.CPUTimeNS != 333333333000 {
		t.Fatalf("domain d dynamic = %+v", d.Dynamic)
	}
	if !reflect.DeepEqual(inventory.Static.Host, host.Static) || len(inventory.Static.Domains) != 4 || inventory.Dynamic.Host.DomainsTotal == nil || *inventory.Dynamic.Host.DomainsTotal != 4 {
		t.Fatalf("top-level static/dynamic views inconsistent")
	}
	if countVirtObjects(inventory, "virt_host") != 1 || countVirtObjects(inventory, "virt_domain") != 4 || len(inventory.Objects) != 5 {
		t.Fatalf("unexpected objects: %+v", inventory.Objects)
	}
	if len(inventory.Relations) != 4 {
		t.Fatalf("relations = %d, want 4", len(inventory.Relations))
	}
	targets := map[string]bool{}
	for _, relation := range inventory.Relations {
		if relation.Kind != "virt_hosts" || relation.SourceType != "virt_host" || relation.TargetType != "virt_domain" || relation.SourceID != inventory.HostRef {
			t.Errorf("unexpected relation: %+v", relation)
		}
		targets[relation.TargetID] = true
	}
	for _, ref := range []string{refA, refB, refC, refD} {
		if !targets[ref] {
			t.Errorf("missing host->domain relation for %s", ref)
		}
	}
	wantCaps := []string{"host.version", "domains.list", "domain.dominfo", "domain.domstats", "domain.domblklist", "domain.domblkinfo", "domain.domiflist"}
	if len(inventory.Capabilities) != len(wantCaps) || len(inventory.Evidence) != len(wantCaps) {
		t.Fatalf("capabilities=%d evidence=%d, want %d", len(inventory.Capabilities), len(inventory.Evidence), len(wantCaps))
	}
	for index, name := range wantCaps {
		state := inventory.Capabilities[index]
		if state.Name != name || state.Status != CapOK {
			t.Errorf("capability[%d] = %+v, want %s ok", index, state, name)
		}
		if !IsReadOnlyVerb(state.Verb) {
			t.Errorf("capability %s verb %q is not whitelisted", name, state.Verb)
		}
		evidence := inventory.Evidence[index]
		if evidence.Capability != name || evidence.Status != CapOK || evidence.Source != "libvirt-readonly-query" || evidence.ObservedAt != inventory.ObservedAt {
			t.Errorf("evidence[%d] = %+v", index, evidence)
		}
	}
	seenEvidence := map[string]bool{}
	for _, evidence := range inventory.Evidence {
		if evidence.ID == "" || seenEvidence[evidence.ID] {
			t.Errorf("evidence id missing/duplicate: %q", evidence.ID)
		}
		seenEvidence[evidence.ID] = true
	}
	if len(result.Artifacts) != 0 {
		t.Fatalf("artifacts = %v, want none", result.Artifacts)
	}
	raw, err := json.Marshal(result.Output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	assertVirtNoLeak(t, raw)
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	staticSection, _ := decoded["static"].(map[string]any)
	dynamicSection, _ := decoded["dynamic"].(map[string]any)
	staticDomains, _ := staticSection["domains"].([]any)
	dynamicDomains, _ := dynamicSection["domains"].([]any)
	if len(staticDomains) != 4 || len(dynamicDomains) != 4 {
		t.Fatalf("static/dynamic domains arrays missing")
	}
	firstStatic, _ := staticDomains[0].(map[string]any)
	firstDynamic, _ := dynamicDomains[0].(map[string]any)
	if _, exists := firstStatic["state"]; exists {
		t.Errorf("runtime state leaked into static domain section: %v", firstStatic)
	}
	if _, exists := firstDynamic["vcpus"]; exists {
		t.Errorf("static vcpus leaked into dynamic domain section: %v", firstDynamic)
	}
	if _, exists := firstDynamic["state"]; !exists {
		t.Errorf("dynamic domain missing state: %v", firstDynamic)
	}
	assertVirtCallsReadOnly(t, runner)
	calls := runner.callSnapshot()
	expectedCalls := 1 + 1 + 4 + 4 + 4 + 4 + 4
	if len(calls) != expectedCalls {
		t.Errorf("runner calls = %d, want %d: %v", len(calls), expectedCalls, calls)
	}
}

func TestVirtEmptyDomainListObservedZero(t *testing.T) {
	runner := newFakeVirtRunner()
	runner.setOutput("list --all", " Id   Name   State\n---------------------\n")
	h := newVirtHandler(runner)
	inventory, _, _ := runVirt(t, h, nil, virtInput(nil), 2*time.Second)
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	if inventory.Domains == nil || len(inventory.Domains) != 0 || inventory.Static.Domains == nil || len(inventory.Static.Domains) != 0 || inventory.Dynamic.Domains == nil || len(inventory.Dynamic.Domains) != 0 {
		t.Fatalf("observed empty domains must be empty non-nil slices: %#v", inventory.Domains)
	}
	hostDynamic := inventory.Host.Dynamic
	if hostDynamic.DomainsTotal == nil || *hostDynamic.DomainsTotal != 0 || hostDynamic.Running == nil || *hostDynamic.Running != 0 || hostDynamic.Paused == nil || *hostDynamic.Paused != 0 || hostDynamic.Shutoff == nil || *hostDynamic.Shutoff != 0 || hostDynamic.Crashed == nil || *hostDynamic.Crashed != 0 || hostDynamic.Unknown == nil || *hostDynamic.Unknown != 0 {
		t.Fatalf("observed zero host counts not explicit: %+v", hostDynamic)
	}
	if countVirtObjects(inventory, "virt_host") != 1 || countVirtObjects(inventory, "virt_domain") != 0 || len(inventory.Objects) != 1 {
		t.Fatalf("unexpected objects: %+v", inventory.Objects)
	}
	if inventory.Relations == nil || len(inventory.Relations) != 0 {
		t.Fatalf("observed empty relations must be empty non-nil slice")
	}
	if len(inventory.Capabilities) != 2 || inventory.Capabilities[0].Name != "host.version" || inventory.Capabilities[1].Name != "domains.list" || inventory.Capabilities[1].Items != 0 {
		t.Fatalf("capabilities = %+v", inventory.Capabilities)
	}
	raw, _ := json.Marshal(inventory)
	if !strings.Contains(string(raw), `"domains":[]`) {
		t.Fatalf("observed zero domains should serialize as [] rather than null/omitted")
	}
	assertVirtCallsReadOnly(t, runner)
	if calls := runner.callSnapshot(); len(calls) != 2 {
		t.Fatalf("runner calls = %v, want only version and list", calls)
	}
}

func TestVirtPseudonymizedStableRefsAndHostBinding(t *testing.T) {
	first := newFakeVirtRunner()
	inventoryA, _, _ := runVirt(t, newVirtHandler(first), nil, virtInput(nil), 2*time.Second)
	second := newFakeVirtRunner()
	inventoryB, _, _ := runVirt(t, newVirtHandler(second), nil, virtInput(nil), 2*time.Second)
	rawA, _ := json.Marshal(inventoryA)
	rawB, _ := json.Marshal(inventoryB)
	if string(rawA) != string(rawB) {
		t.Fatalf("same synthetic input/clock must produce deterministic output")
	}
	refsA := map[string]bool{}
	for _, domain := range inventoryA.Domains {
		if refsA[domain.Ref] {
			t.Errorf("duplicate domain ref: %q", domain.Ref)
		}
		refsA[domain.Ref] = true
		if !strings.HasPrefix(domain.Ref, "virt_domain:") || strings.Contains(domain.Ref, domA) || strings.Contains(domain.Ref, domB) {
			t.Errorf("domain ref is not opaque: %q", domain.Ref)
		}
	}
	if len(refsA) != 4 {
		t.Fatalf("expected 4 distinct domain refs, got %d", len(refsA))
	}
	assertVirtNoLeak(t, rawA)
	// Domain refs are bound to both project and host identity.
	otherHostHandler := newVirtHandler(newFakeVirtRunner())
	bindVirtHandler(otherHostHandler, vProject, "synth-host-virt-b")
	otherHost, _, _ := runVirt(t, otherHostHandler, nil, virtInput(map[string]any{"host_id": "synth-host-virt-b"}), 2*time.Second)
	if otherHost.HostRef == inventoryA.HostRef {
		t.Fatal("different host_id must produce a different host ref")
	}
	if len(otherHost.Domains) != 4 {
		t.Fatalf("other host domains = %d", len(otherHost.Domains))
	}
	refsB := map[string]bool{}
	for _, domain := range otherHost.Domains {
		if refsA[domain.Ref] {
			t.Errorf("domain ref %q reused across hosts", domain.Ref)
		}
		refsB[domain.Ref] = true
	}
	otherProjectHandler := newVirtHandler(newFakeVirtRunner())
	bindVirtHandler(otherProjectHandler, "synth-project-other", vHostID)
	otherProject, _, _ := runVirt(t, otherProjectHandler, nil, virtInput(map[string]any{"project_id": "synth-project-other"}), 2*time.Second)
	if otherProject.HostRef == inventoryA.HostRef {
		t.Fatal("different project_id must produce a different host ref")
	}
	for _, domain := range otherProject.Domains {
		if refsA[domain.Ref] {
			t.Errorf("domain ref %q reused across projects", domain.Ref)
		}
	}
}

func TestVirtReadOnlyWhitelistAndForbiddenVerbs(t *testing.T) {
	forbiddenVerbs := []string{
		"start", "shutdown", "destroy", "reboot", "suspend", "resume", "migrate", "save", "restore",
		"snapshot", "snapshot-create", "snapshot-delete", "snapshot-revert", "snapshot-list",
		"attach-device", "attach-disk", "attach-interface", "detach-device", "detach-disk", "detach-interface",
		"define", "undefine", "autostart", "setmaxmem", "setvcpus", "setmem", "setvcpus", "blockresize",
		"vol-create", "vol-delete", "net-create", "net-define", "pool-create", "pool-define", "edit", "change-media",
		"qemu-monitor-command", "managed-save", "undefine", "reset", "managedsave", "inject-nmi", "send-key",
	}
	for _, verb := range forbiddenVerbs {
		for _, args := range [][]string{{verb}, {verb, "synth-domain-arg"}, {verb, "synth-domain-arg", "--all"}} {
			if IsReadOnlyCommand(args) {
				t.Errorf("forbidden command accepted by whitelist: %v", args)
			}
		}
		if IsReadOnlyVerb(verb) {
			t.Errorf("forbidden verb %q reported as read-only", verb)
		}
	}
	for _, verb := range ReadOnlyVerbs {
		if !IsReadOnlyVerb(verb) {
			t.Errorf("whitelisted verb %q not reported read-only", verb)
		}
	}
	allowed := [][]string{
		{"version"},
		{"nodeinfo"},
		{"list", "--all"},
		{"dominfo", "synth-domain-arg"},
		{"domstats", "synth-domain-arg"},
		{"domblklist", "synth-domain-arg", "--details"},
		{"domblkinfo", "synth-domain-arg", "vda"},
		{"domiflist", "synth-domain-arg"},
	}
	for _, args := range allowed {
		if !IsReadOnlyCommand(args) {
			t.Errorf("expected read-only command rejected: %v", args)
		}
	}
	rejected := [][]string{
		{},
		{"list"},
		{"list", "--all", "--extra"},
		{"list", "--name"},
		{"version", "--extra"},
		{"nodeinfo", "--all"},
		{"dominfo"},
		{"dominfo", ""},
		{"dominfo", "-x"},
		{"dominfo", "--all"},
		{"dominfo", "synth-domain-arg", "extra"},
		{"domstats", "--all"},
		{"domblklist", "synth-domain-arg"},
		{"domblklist", "synth-domain-arg", "--all"},
		{"domblkinfo", "synth-domain-arg", "../etc/passwd"},
		{"domblkinfo", "synth-domain-arg", "-x"},
		{"domiflist", "-x"},
		{"domiflist", "synth-domain-arg", "extra"},
		{"unknown", "synth-domain-arg"},
	}
	for _, args := range rejected {
		if IsReadOnlyCommand(args) {
			t.Errorf("expected malformed/unsafe command rejected: %v", args)
		}
	}
	execRunner := ExecRunner{Binary: "synthetic-virsh-binary-that-does-not-exist"}
	for _, verb := range []string{"start", "shutdown", "destroy", "define", "undefine", "snapshot", "attach-device", "detach-disk", "migrate"} {
		if _, err := execRunner.Run(context.Background(), verb, "synth-domain-arg"); !errors.Is(err, ErrCommandNotAllowed) {
			t.Errorf("ExecRunner.Run(%q) error = %v, want ErrCommandNotAllowed", verb, err)
		}
	}
	if _, err := execRunner.Run(context.Background(), "version"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("ExecRunner.Run(version) error = %v, want sanitized ErrUnavailable", err)
	}
	if err := classifyStderr("error: operation failed: SYNTH-RAW-STDERR-MARKER"); !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), "SYNTH-RAW-STDERR-MARKER") {
		t.Errorf("stderr classification leaked raw text: %v", err)
	}
	if err := classifyStderr("error: Permission denied SYNTH-RAW-STDERR-MARKER"); !errors.Is(err, ErrForbidden) || strings.Contains(err.Error(), "SYNTH-RAW-STDERR-MARKER") {
		t.Errorf("forbidden stderr classification wrong/leaky: %v", err)
	}
	// Handler only issues whitelisted commands against the injected runner.
	runner := newFakeVirtRunner()
	inventory, _, _ := runVirt(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
	if inventory.Status != StatusOK {
		t.Fatalf("synthetic success status = %q", inventory.Status)
	}
	assertVirtCallsReadOnly(t, runner)
}

type virtCaptureRegistry struct {
	ids      []string
	handlers []capapi.Handler
	failID   string
	err      error
}

func (r *virtCaptureRegistry) Register(capabilityID string, handler capapi.Handler) error {
	if r.failID != "" && capabilityID == r.failID {
		return r.err
	}
	r.ids = append(r.ids, capabilityID)
	r.handlers = append(r.handlers, handler)
	return nil
}

func TestVirtRegisterRegistersBothReadOnlyCapabilities(t *testing.T) {
	registry := &virtCaptureRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 2 || registry.ids[0] != CapabilityInventory || registry.ids[1] != CapabilityCollect {
		t.Fatalf("registered ids = %v", registry.ids)
	}
	for index, handler := range registry.handlers {
		if handler == nil {
			t.Fatalf("handler %d is nil", index)
		}
	}
	failure := errors.New("synthetic virt register failure")
	failing := &virtCaptureRegistry{failID: CapabilityCollect, err: failure}
	if err := Register(capapi.Deps{}, failing); !errors.Is(err, failure) {
		t.Fatalf("Register error = %v, want propagated failure", err)
	}
	if len(failing.ids) != 1 || failing.ids[0] != CapabilityInventory {
		t.Fatalf("partial registration ids = %v", failing.ids)
	}
}
