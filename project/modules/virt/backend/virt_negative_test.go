package backend

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestVirtDomainStateNormalizationDoesNotGuess(t *testing.T) {
	known := map[string]string{
		"running":       DomainRunning,
		"paused":        DomainPaused,
		"shut off":      DomainShutoff,
		"shutoff":       DomainShutoff,
		"  Shut   Off ": DomainShutoff,
		"CRASHED":       DomainCrashed,
	}
	for raw, want := range known {
		state, ok := normalizeDomainState(raw)
		if !ok || state != want {
			t.Errorf("normalizeDomainState(%q) = (%q,%v), want (%q,true)", raw, state, ok, want)
		}
	}
	for _, raw := range []string{"", "blocked", "idle", "in shutdown", "pmsuspended", "no state", "running-ish", "weird"} {
		state, ok := normalizeDomainState(raw)
		if ok || state != DomainUnknown {
			t.Errorf("normalizeDomainState(%q) = (%q,%v), want (unknown,false) without guessing", raw, state, ok)
		}
	}
	list := " Id   Name                    State\n-----------------------------------\n 1    synth-dom-ok            running\n -    synth-dom-blocked       blocked\n -    synth-dom-odd           oddstate\nbroken\n"
	domains, ok, detail := parseDomainList([]byte(list))
	if !ok {
		t.Fatalf("parseDomainList failed: %s", detail)
	}
	if detail != "malformed_row" {
		t.Fatalf("parseDomainList detail = %q, want malformed_row", detail)
	}
	if len(domains) != 3 {
		t.Fatalf("domains = %d, want 3 parsed rows (broken row skipped): %+v", len(domains), domains)
	}
	if domains[0].name != "synth-dom-ok" || domains[0].state != DomainRunning || !domains[0].stateKnown {
		t.Errorf("running row = %+v", domains[0])
	}
	if domains[1].name != "synth-dom-blocked" || domains[1].state != DomainUnknown || domains[1].stateKnown {
		t.Errorf("blocked row must normalize to unknown, not a guessed state: %+v", domains[1])
	}
	if domains[2].name != "synth-dom-odd" || domains[2].state != DomainUnknown || domains[2].stateKnown {
		t.Errorf("unrecognized state row = %+v", domains[2])
	}
	if _, ok, detail := parseDomainList([]byte("SYNTH-LIST-RAW-MARKER not a domain table")); ok || detail != "malformed_domains" {
		t.Errorf("missing header parse = ok:%v detail:%q, want false/malformed_domains", ok, detail)
	}
}

func requireVirtFatal(t *testing.T, inventory Inventory, err error, wantErr error, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatal("Handle returned nil error, want non-nil classified fatal error")
	}
	var virtErr *VirtError
	if !errors.As(err, &virtErr) || virtErr.Code != wantCode {
		t.Fatalf("Handle error = %v, want VirtError code %q", err, wantCode)
	}
	if wantErr != nil && !errors.Is(err, wantErr) {
		t.Fatalf("Handle error = %v, want errors.Is %v", err, wantErr)
	}
}

func TestVirtNegativeStatesExplicit(t *testing.T) {
	t.Run("domains list forbidden", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("list --all", ErrForbidden)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrForbidden, "forbidden")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		state := virtCapability(t, inventory.Capabilities, "domains.list")
		if state.Status != CapForbidden || state.Detail != "forbidden" {
			t.Fatalf("domains.list = %+v", state)
		}
		if inventory.Domains != nil || countVirtObjects(inventory, "virt_domain") != 0 || len(inventory.Relations) != 0 {
			t.Fatalf("forbidden list must not fabricate domains or relations")
		}
		if inventory.Host.Dynamic.DomainsTotal != nil || !containsString(inventory.Host.MissingFields, "domains") || !containsString(inventory.Host.MissingFields, "domain_counts") {
			t.Fatalf("host dynamic counts must be explicit unknown: %+v missing=%v", inventory.Host.Dynamic, inventory.Host.MissingFields)
		}
		if inventory.Host.Status != CapForbidden || inventory.Host.Static.Status != CapOK {
			t.Fatalf("host statuses = %q/%q", inventory.Host.Status, inventory.Host.Static.Status)
		}
		if len(inventory.Capabilities) != 2 || len(inventory.Evidence) != 2 {
			t.Fatalf("unexpected caps/evidence: %+v", inventory.Capabilities)
		}
		assertVirtCallsReadOnly(t, runner)
		raw, _ := json.Marshal(inventory)
		assertVirtNoLeak(t, raw)
	})
	t.Run("version unavailable still collects domains", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("version", ErrUnavailable)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrUnavailable, "unavailable")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "host.version")
		if state.Status != CapUnavailable || state.Detail != "unavailable" {
			t.Fatalf("host.version = %+v", state)
		}
		hostStatic := inventory.Host.Static
		if hostStatic.HypervisorType != CapUnknown || hostStatic.LibvirtVersion != CapUnknown || hostStatic.HypervisorVersion != CapUnknown || hostStatic.Status != CapUnavailable {
			t.Fatalf("host static after unavailable version = %+v", hostStatic)
		}
		for _, field := range []string{"libvirt_version", "hypervisor_type", "hypervisor_version"} {
			if !containsString(hostStatic.MissingFields, field) {
				t.Errorf("host static missing_fields lacks %q: %v", field, hostStatic.MissingFields)
			}
		}
		if inventory.Host.Status != CapUnavailable || inventory.Host.Dynamic.DomainsTotal == nil || *inventory.Host.Dynamic.DomainsTotal != 4 {
			t.Fatalf("host summary = %+v", inventory.Host)
		}
		if len(inventory.Domains) != 4 {
			t.Fatalf("domains = %d, want 4", len(inventory.Domains))
		}
		for _, domain := range inventory.Domains {
			if domain.Status != CapOK {
				t.Errorf("domain %s status = %q, want ok", domain.Ref, domain.Status)
			}
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("dominfo forbidden for one domain", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("dominfo "+domB, ErrForbidden)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrForbidden, "forbidden")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		state := virtCapability(t, inventory.Capabilities, "domain.dominfo")
		if state.Status != CapForbidden || state.Detail != "forbidden" {
			t.Fatalf("domain.dominfo = %+v", state)
		}
		refB := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domB)
		b := domainByRef(t, inventory.Domains, refB)
		if b.Status != CapForbidden {
			t.Fatalf("domain b status = %q, want forbidden", b.Status)
		}
		if b.Dynamic.State != DomainPaused {
			t.Fatalf("domain b state = %q, want observed list state paused (not fabricated)", b.Dynamic.State)
		}
		if b.Static.VCPUs != nil || b.Static.MaxMemoryMB != nil || b.Static.Persistent != nil || b.Static.Autostart != nil {
			t.Fatalf("domain b static fields must stay nil when dominfo is denied: %+v", b.Static)
		}
		for _, field := range []string{"vcpus", "max_memory_mb", "os_type", "persistent", "autostart"} {
			if !containsString(b.MissingFields, field) {
				t.Errorf("domain b missing_fields lacks %q: %v", field, b.MissingFields)
			}
		}
		refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
		if a := domainByRef(t, inventory.Domains, refA); a.Status != CapOK {
			t.Fatalf("other domain a status = %q, want ok", a.Status)
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("domstats timeout retains observed state and dominfo fallback", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("domstats "+domA, ErrTimeout)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, context.DeadlineExceeded, "timeout")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "domain.domstats")
		if state.Status != CapTimeout || state.Detail != "timeout" {
			t.Fatalf("domain.domstats = %+v", state)
		}
		refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
		a := domainByRef(t, inventory.Domains, refA)
		if a.Status != CapTimeout {
			t.Fatalf("domain a status = %q, want timeout", a.Status)
		}
		if a.Dynamic.State != DomainRunning {
			t.Fatalf("domain a state = %q, want running from list/dominfo evidence", a.Dynamic.State)
		}
		if a.Dynamic.VCPUCurrent != nil || a.Dynamic.CPUTimeNS != nil {
			t.Fatalf("timed out domstats must leave vcpu/cpu time nil: %+v", a.Dynamic)
		}
		if a.Dynamic.MemoryUsedMB == nil || *a.Dynamic.MemoryUsedMB != 1024 {
			t.Fatalf("dominfo used memory fallback = %v, want 1024", a.Dynamic.MemoryUsedMB)
		}
		for _, field := range []string{"vcpu_current", "cpu_time_ns"} {
			if !containsString(a.Dynamic.MissingFields, field) {
				t.Errorf("domain a dynamic missing_fields lacks %q: %v", field, a.Dynamic.MissingFields)
			}
		}
		if a.Static.VCPUs == nil || *a.Static.VCPUs != 2 {
			t.Fatalf("static config from dominfo must remain available: %+v", a.Static)
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("domblklist unsupported", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("domblklist "+domA+" --details", ErrUnsupported)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrUnsupported, "unsupported")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "domain.domblklist")
		if state.Status != CapUnsupported || state.Detail != "unsupported" {
			t.Fatalf("domain.domblklist = %+v", state)
		}
		refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
		a := domainByRef(t, inventory.Domains, refA)
		if a.Status != CapUnsupported {
			t.Fatalf("domain a status = %q, want unsupported", a.Status)
		}
		if a.Static.DiskCount != nil || a.Static.DiskCapacityBytes != nil {
			t.Fatalf("unsupported disk list must leave disk fields nil: %+v", a.Static)
		}
		if !containsString(a.MissingFields, "disk_count") || !containsString(a.MissingFields, "disk_capacity_bytes") {
			t.Errorf("domain a missing_fields = %v", a.MissingFields)
		}
		if a.Static.InterfaceCount == nil || *a.Static.InterfaceCount != 2 {
			t.Fatalf("independent interface summary should still be collected: %+v", a.Static)
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("domiflist unavailable", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("domiflist "+domB, ErrUnavailable)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrUnavailable, "unavailable")
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "domain.domiflist")
		if state.Status != CapUnavailable || state.Detail != "unavailable" {
			t.Fatalf("domain.domiflist = %+v", state)
		}
		refB := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domB)
		b := domainByRef(t, inventory.Domains, refB)
		if b.Status != CapUnavailable || b.Static.InterfaceCount != nil || b.Static.InterfaceTypes != nil {
			t.Fatalf("domain b interface summary = %+v status=%s", b.Static, b.Status)
		}
		if !containsString(b.MissingFields, "interface_count") || !containsString(b.MissingFields, "interface_types") {
			t.Errorf("domain b missing_fields = %v", b.MissingFields)
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("all attempted queries unavailable yields error", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setError("version", ErrUnavailable)
		runner.setError("list --all", ErrUnavailable)
		inventory, _, _, handleErr := runVirtResult(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		requireVirtFatal(t, inventory, handleErr, ErrUnavailable, "unavailable")
		if inventory.Status != StatusError {
			t.Fatalf("status = %q, want error; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		for _, name := range []string{"host.version", "domains.list"} {
			state := virtCapability(t, inventory.Capabilities, name)
			if state.Status != CapUnavailable {
				t.Errorf("capability %s = %+v, want unavailable", name, state)
			}
		}
		if inventory.Domains != nil || countVirtObjects(inventory, "virt_domain") != 0 || len(inventory.Objects) != 1 {
			t.Fatalf("error inventory must only contain the host object: %+v", inventory.Objects)
		}
		if inventory.Relations == nil || len(inventory.Relations) != 0 {
			t.Fatalf("relations should be an observed empty list when list command failed before any edge")
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("domain limit bounds queries", func(t *testing.T) {
		runner := newFakeVirtRunner()
		inventory, _, _ := runVirt(t, newVirtHandler(runner, WithMaxDomains(2)), nil, virtInput(nil), 2*time.Second)
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		state := virtCapability(t, inventory.Capabilities, "domains.list")
		if state.Status != CapDegraded || state.Detail != "domain_limit_exceeded" || state.Items != 2 {
			t.Fatalf("domains.list = %+v", state)
		}
		if len(inventory.Domains) != 2 {
			t.Fatalf("domains = %d, want bounded 2", len(inventory.Domains))
		}
		if inventory.Host.Dynamic.DomainsTotal != nil || !containsString(inventory.Host.MissingFields, "domain_counts") {
			t.Fatalf("truncated domain list must not report complete host counts: %+v", inventory.Host)
		}
		dominfoCalls := 0
		for _, call := range runner.callSnapshot() {
			if len(call) > 0 && call[0] == "dominfo" {
				dominfoCalls++
			}
		}
		if dominfoCalls != 2 {
			t.Fatalf("dominfo calls = %d, want bounded 2", dominfoCalls)
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("malformed version output degrades", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setOutput("version", "SYNTH-VERSION-RAW-MARKER not a version document")
		inventory, result, _ := runVirt(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "host.version")
		if state.Status != CapDegraded || state.Detail != "missing_fields" {
			t.Fatalf("host.version = %+v", state)
		}
		if inventory.Host.Static.HypervisorType != CapUnknown || inventory.Host.Static.LibvirtVersion != CapUnknown || inventory.Host.Static.HypervisorVersion != CapUnknown {
			t.Fatalf("unparsed version must stay unknown: %+v", inventory.Host.Static)
		}
		if len(inventory.Domains) != 4 {
			t.Fatalf("domains should still be collected despite version parse failure")
		}
		raw, _ := json.Marshal(result.Output)
		assertVirtNoLeak(t, raw)
		if strings.Contains(string(raw), "SYNTH-VERSION-RAW-MARKER") {
			t.Fatalf("raw version output leaked")
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("malformed domain list degrades explicitly", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setOutput("list --all", "SYNTH-LIST-RAW-MARKER not a domain table")
		inventory, result, _ := runVirt(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		state := virtCapability(t, inventory.Capabilities, "domains.list")
		if state.Status != CapDegraded || state.Detail != "malformed_domains" {
			t.Fatalf("domains.list = %+v", state)
		}
		if inventory.Domains != nil || countVirtObjects(inventory, "virt_domain") != 0 {
			t.Fatalf("malformed list must not fabricate domains")
		}
		if inventory.Host.Dynamic.DomainsTotal != nil || !containsString(inventory.Host.MissingFields, "domains") || !containsString(inventory.Host.MissingFields, "domain_counts") {
			t.Fatalf("host dynamic counts must stay nil: %+v", inventory.Host)
		}
		raw, _ := json.Marshal(result.Output)
		if strings.Contains(string(raw), "SYNTH-LIST-RAW-MARKER") {
			t.Fatalf("raw list output leaked")
		}
		assertVirtCallsReadOnly(t, runner)
	})
	t.Run("malformed dominfo fields degrade without guessing", func(t *testing.T) {
		runner := newFakeVirtRunner()
		runner.setOutput("dominfo "+domA, "Name: "+domA+"\nUUID: 00000000-0000-4000-8000-00000000dead\nState: running\nCPU(s): not-a-number\nMax memory: many KiB\nOS Type: hvm\n")
		inventory, result, _ := runVirt(t, newVirtHandler(runner), nil, virtInput(nil), 2*time.Second)
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded", inventory.Status)
		}
		state := virtCapability(t, inventory.Capabilities, "domain.dominfo")
		if state.Status != CapDegraded || state.Detail != "missing_fields" {
			t.Fatalf("domain.dominfo = %+v", state)
		}
		refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
		a := domainByRef(t, inventory.Domains, refA)
		if a.Status != CapDegraded || a.Dynamic.State != DomainRunning {
			t.Fatalf("domain a = %+v", a)
		}
		if a.Static.VCPUs != nil || a.Static.MaxMemoryMB != nil || a.Static.Persistent != nil || a.Static.Autostart != nil {
			t.Fatalf("malformed numeric/boolean fields must be nil: %+v", a.Static)
		}
		for _, field := range []string{"vcpus", "max_memory_mb", "persistent", "autostart"} {
			if !containsString(a.Static.MissingFields, field) {
				t.Errorf("domain a static missing_fields lacks %q: %v", field, a.Static.MissingFields)
			}
		}
		raw, _ := json.Marshal(result.Output)
		if strings.Contains(string(raw), "00000000-0000-4000-8000-00000000dead") {
			t.Fatalf("dominfo UUID leaked")
		}
		assertVirtCallsReadOnly(t, runner)
	})
}

func TestVirtMissingFieldsDegraded(t *testing.T) {
	runner := newFakeVirtRunner()
	runner.setOutput("dominfo "+domA, "Id: 1\nName: "+domA+"\nUUID: 00000000-0000-4000-8000-00000000dead\nUsed memory: 1048576 KiB\n")
	runner.setOutput("domstats "+domA, "Domain: '"+domA+"'\n  state.state=1\n  balloon.current=1048576\n")
	runner.setOutput("domblklist "+domB+" --details", " Type Device Target Source\n-------------------------------\n file disk\n")
	runner.setOutput("domblkinfo "+domA+" vda", "Capacity: not-a-number\nAllocation: 1\nPhysical: 1\n")
	runner.setOutput("domiflist "+domD, "SYNTH-IFLIST-RAW-MARKER not an interface table")
	h := newVirtHandler(runner)
	inventory, result, _ := runVirt(t, h, nil, virtInput(nil), 2*time.Second)
	if inventory.Status != StatusDegraded {
		t.Fatalf("status = %q, want degraded; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	wantCaps := map[string]struct{ status, detail string }{
		"domain.dominfo":    {CapDegraded, "missing_fields"},
		"domain.domstats":   {CapDegraded, "missing_fields"},
		"domain.domblklist": {CapDegraded, "malformed_row"},
		"domain.domblkinfo": {CapDegraded, "malformed_capacity"},
		"domain.domiflist":  {CapDegraded, "malformed_domiflist"},
	}
	for name, want := range wantCaps {
		state := virtCapability(t, inventory.Capabilities, name)
		if state.Status != want.status || state.Detail != want.detail {
			t.Errorf("capability %s = %+v, want status=%s detail=%s", name, state, want.status, want.detail)
		}
	}
	for _, name := range []string{"host.version", "domains.list"} {
		if state := virtCapability(t, inventory.Capabilities, name); state.Status != CapOK {
			t.Errorf("capability %s = %+v, want ok", name, state)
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
	if a.Status != CapDegraded || a.Dynamic.State != DomainRunning {
		t.Fatalf("domain a status/state = %q/%q", a.Status, a.Dynamic.State)
	}
	if a.Static.VCPUs != nil || a.Static.MaxMemoryMB != nil || a.Static.Persistent != nil || a.Static.Autostart != nil || a.Static.OSType != "" {
		t.Fatalf("missing dominfo fields must stay nil/empty: %+v", a.Static)
	}
	for _, field := range []string{"vcpus", "max_memory_mb", "os_type", "persistent", "autostart"} {
		if !containsString(a.Static.MissingFields, field) {
			t.Errorf("domain a static missing_fields lacks %q: %v", field, a.Static.MissingFields)
		}
	}
	if !containsString(a.Dynamic.MissingFields, "dominfo.state") {
		t.Errorf("missing dominfo state must be explicit: %v", a.Dynamic.MissingFields)
	}
	if a.Dynamic.VCPUCurrent != nil || a.Dynamic.CPUTimeNS != nil || a.Dynamic.MemoryUsedMB == nil || *a.Dynamic.MemoryUsedMB != 1024 {
		t.Fatalf("domain a dynamic usage = %+v", a.Dynamic)
	}
	for _, field := range []string{"vcpu_current", "cpu_time_ns"} {
		if !containsString(a.Dynamic.MissingFields, field) {
			t.Errorf("domain a dynamic missing_fields lacks %q: %v", field, a.Dynamic.MissingFields)
		}
	}
	if a.Static.DiskCount == nil || *a.Static.DiskCount != 2 || a.Static.DiskCapacityBytes != nil {
		t.Fatalf("domain a disk summary should have count but nil capacity: %+v", a.Static)
	}
	if !containsString(a.Static.MissingFields, "disk_capacity_bytes") {
		t.Errorf("domain a static missing_fields lacks disk_capacity_bytes: %v", a.Static.MissingFields)
	}
	if b.Status != CapDegraded || b.Static.DiskCount != nil || b.Static.DiskCapacityBytes != nil {
		t.Fatalf("domain b malformed disk row = %+v status=%q", b.Static, b.Status)
	}
	if !containsString(b.Static.MissingFields, "disk_count") || !containsString(b.Static.MissingFields, "disk_capacity_bytes") {
		t.Errorf("domain b disk missing fields = %v", b.Static.MissingFields)
	}
	if c.Status != CapOK {
		t.Fatalf("domain c (observed zero disk/interface) status = %q, want ok", c.Status)
	}
	if d.Status != CapDegraded || d.Static.InterfaceCount != nil || d.Static.InterfaceTypes != nil {
		t.Fatalf("domain d malformed interface table = %+v status=%q", d.Static, d.Status)
	}
	if !containsString(d.Static.MissingFields, "interface_count") || !containsString(d.Static.MissingFields, "interface_types") {
		t.Errorf("domain d missing_fields = %v", d.Static.MissingFields)
	}
	// All domain objects must remain present with static/dynamic sections.
	if len(inventory.Domains) != 4 || countVirtObjects(inventory, "virt_domain") != 4 {
		t.Fatalf("degraded domains should still be normalized")
	}
	raw, _ := json.Marshal(result.Output)
	if strings.Contains(string(raw), "SYNTH-IFLIST-RAW-MARKER") || strings.Contains(string(raw), "00000000-0000-4000-8000-00000000dead") {
		t.Fatalf("raw dominfo/domiflist content leaked")
	}
	assertVirtNoLeak(t, raw)
	assertVirtCallsReadOnly(t, runner)
}

func TestVirtTimeoutAndCancellation(t *testing.T) {
	runner := newFakeVirtRunner()
	runner.setDelay("dominfo "+domA, 2*time.Second)
	h := newVirtHandler(runner)
	started := time.Now()
	inventory, _, _, handleErr := runVirtResult(t, h, nil, virtInput(nil), 40*time.Millisecond)
	elapsed := time.Since(started)
	if elapsed > time.Second {
		t.Fatalf("timeout handling took %v, want bounded", elapsed)
	}
	requireVirtFatal(t, inventory, handleErr, context.DeadlineExceeded, "timeout")
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	state := virtCapability(t, inventory.Capabilities, "domain.dominfo")
	if state.Status != CapTimeout || state.Detail != "timeout" {
		t.Fatalf("domain.dominfo = %+v", state)
	}
	if len(inventory.Domains) != 4 {
		t.Fatalf("domains observed from list before timeout = %d, want 4", len(inventory.Domains))
	}
	refA := refFor("virt_domain", vProject+"\x00"+vHostID+"\x00"+domA)
	a := domainByRef(t, inventory.Domains, refA)
	if a.Status != CapTimeout || a.Static.VCPUs != nil || a.Dynamic.State != DomainRunning {
		t.Fatalf("timed out domain a = %+v", a)
	}
	// All subsequent queries observe the expired context before hitting the runner.
	if calls := runner.callSnapshot(); len(calls) != 3 {
		t.Fatalf("runner calls = %v, want version/list/dominfo only", calls)
	}
	assertVirtCallsReadOnly(t, runner)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	runner2 := newFakeVirtRunner()
	inventory2, _, _, handleErr2 := runVirtResult(t, newVirtHandler(runner2), canceled, virtInput(nil), 2*time.Second)
	requireVirtFatal(t, inventory2, handleErr2, context.Canceled, "cancelled")
	if inventory2.Status != StatusError {
		t.Fatalf("canceled context status = %q, want error", inventory2.Status)
	}
	bindingState := virtCapability(t, inventory2.Capabilities, "binding")
	if bindingState.Status != CapUnavailable || bindingState.Detail != "cancelled" {
		t.Fatalf("canceled binding state = %+v", bindingState)
	}
	if inventory2.Domains != nil || len(runner2.callSnapshot()) != 0 {
		t.Fatalf("canceled context must not query runner or fabricate domains")
	}
}

func TestVirtInputValidation(t *testing.T) {
	runner := newFakeVirtRunner()
	h := newVirtHandler(runner)
	badInputs := []struct {
		name string
		raw  string
	}{
		{"missing credential id", `{"project_id":"synth-project-virt","host_id":"synth-host-virt-a"}`},
		{"missing project", `{"credential_id":"synth-cred-virt","host_id":"synth-host-virt-a"}`},
		{"missing host", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt"}`},
		{"empty host", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt","host_id":""}`},
		{"option-like host", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt","host_id":"-bad"}`},
		{"slash host", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt","host_id":"bad/host"}`},
		{"slash credential id", `{"credential_id":"synth-cred/../other","project_id":"synth-project-virt","host_id":"synth-host-virt-a"}`},
		{"unknown command field", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt","host_id":"synth-host-virt-a","command":"start"}`},
		{"unknown credential field", `{"credential_id":"synth-cred-virt","project_id":"synth-project-virt","host_id":"synth-host-virt-a","credentials":{"password":"SYNTH-PASS-SECRET"}}`},
		{"invalid json", `{"credential_id":`},
		{"empty", ``},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			var progress []int
			_, err := h.Handle(context.Background(), capapi.Request{
				Input: json.RawMessage(tc.raw),
				Progress: func(percent int, _ string) {
					progress = append(progress, percent)
				},
			})
			if err == nil {
				t.Fatal("expected validation error")
			}
			text := err.Error()
			for _, marker := range []string{"SYNTH-PASS-SECRET", "synth-host-virt-a", "synth-project-virt", "synth-cred-virt", "bad/host", "synth-cred/../other"} {
				if strings.Contains(text, marker) {
					t.Errorf("error leaked input marker %q: %q", marker, text)
				}
			}
			if len(progress) == 0 {
				t.Error("expected progress report before validation failure")
			}
		})
	}
	if calls := runner.callSnapshot(); len(calls) != 0 {
		t.Fatalf("invalid inputs must not call runner, got %v", calls)
	}
}

func TestVirtHandlerNilAndUnboundRunnerFailClosed(t *testing.T) {
	var nilHandler *Handler
	if _, err := nilHandler.Handle(context.Background(), capapi.Request{Input: virtInput(nil)}); err == nil {
		t.Fatal("nil handler must fail")
	}
	h := NewHandler()
	if h.Runner != nil {
		t.Fatal("NewHandler must not default to the local platform ExecRunner")
	}
	resolver := &syntheticVirtResolver{projectID: vProject, hostID: vHostID}
	for name, handler := range map[string]*Handler{"NewHandler": h, "explicit nil runner": {Runner: nil, Now: fixedVirtClock}} {
		inventory, _, _, err := runVirtWithCredentials(t, handler, nil, virtInput(nil), 2*time.Second, resolver)
		requireVirtFatal(t, inventory, err, ErrTargetBindingRequired, "target_binding_required")
		if inventory.Status != StatusError || inventory.HostRef != "" || len(inventory.Objects) != 0 || len(inventory.Relations) != 0 || len(inventory.Domains) != 0 {
			t.Fatalf("%s unbound result = %+v, want redacted error payload without host attribution", name, inventory)
		}
		state := virtCapability(t, inventory.Capabilities, "binding")
		if state.Status != CapUnsupported || state.Detail != "target_binding_required" {
			t.Fatalf("%s binding state = %+v, want unsupported/target_binding_required", name, state)
		}
		if !strings.Contains(err.Error(), "target_binding_required") || strings.Contains(err.Error(), vHostID) || strings.Contains(err.Error(), vProject) {
			t.Fatalf("%s error leaked or lost classification: %v", name, err)
		}
	}
	if withNil := NewHandler(WithRunner(nil)); withNil.Runner != nil {
		t.Fatal("explicit WithRunner(nil) must remain unbound, not fall back to local virsh")
	}
}

func TestVirtDefaultRegisterRequiresServerBoundRunner(t *testing.T) {
	registry := &virtCaptureRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.handlers) != 2 {
		t.Fatalf("registered handlers = %d, want 2", len(registry.handlers))
	}
	resolver := &syntheticVirtResolver{projectID: vProject, hostID: vHostID}
	for index, registered := range registry.handlers {
		handler, ok := registered.(*Handler)
		if !ok {
			t.Fatalf("registered handler %d type = %T, want *Handler", index, registered)
		}
		if handler.Runner != nil {
			t.Fatalf("default Register handler %d must not be bound to a runner", index)
		}
		inventory, _, _, err := runVirtWithCredentials(t, handler, nil, virtInput(nil), 2*time.Second, resolver)
		requireVirtFatal(t, inventory, err, ErrTargetBindingRequired, "target_binding_required")
		state := virtCapability(t, inventory.Capabilities, "binding")
		if state.Status != CapUnsupported || state.Detail != "target_binding_required" {
			t.Fatalf("default Register binding state = %+v", state)
		}
		if len(inventory.Objects) != 0 || len(inventory.Domains) != 0 || inventory.HostRef != "" {
			t.Fatalf("default Register must fail closed without querying local virsh")
		}
	}
	if resolver.calls != 0 {
		t.Fatalf("unbound runner must fail before resolving credentials, resolver calls = %d", resolver.calls)
	}
}

func TestVirtCredentialBindingGuards(t *testing.T) {
	runner := newFakeVirtRunner()
	h := newVirtHandler(runner)
	cases := []struct {
		name      string
		input     json.RawMessage
		creds     capapi.CredentialResolver
		wantErr   error
		wantCode  string
		capStatus string
		capDetail string
	}{
		{"nil credentials", virtInput(nil), nil, ErrCredentialRequired, "credential_binding_required", CapUnauthorized, "credential_binding_required"},
		{"resolver error", virtInput(nil), &syntheticVirtResolver{err: errors.New("SYNTH-VIRT-RESOLVER-ERROR-MUST-NOT-LEAK")}, ErrCredentialRequired, "credential_unavailable", CapUnavailable, "credential_unavailable"},
		{"material missing project", virtInput(nil), &syntheticVirtResolver{projectID: "", hostID: vHostID}, ErrCredentialRequired, "credential_incomplete", CapUnauthorized, "credential_incomplete"},
		{"material missing host", virtInput(nil), &syntheticVirtResolver{projectID: vProject, hostID: ""}, ErrCredentialRequired, "credential_incomplete", CapUnauthorized, "credential_incomplete"},
		{"material project mismatch", virtInput(nil), &syntheticVirtResolver{projectID: "synth-project-other", hostID: vHostID}, ErrCredentialMismatch, "credential_mismatch", CapForbidden, "credential_mismatch"},
		{"material host mismatch", virtInput(nil), &syntheticVirtResolver{projectID: vProject, hostID: "synth-host-virt-b"}, ErrCredentialMismatch, "credential_mismatch", CapForbidden, "credential_mismatch"},
		{"input project mismatch", virtInput(map[string]any{"project_id": "synth-project-other"}), &syntheticVirtResolver{projectID: vProject, hostID: vHostID}, ErrCredentialMismatch, "credential_mismatch", CapForbidden, "credential_mismatch"},
		{"input host mismatch", virtInput(map[string]any{"host_id": "synth-host-virt-b"}), &syntheticVirtResolver{projectID: vProject, hostID: vHostID}, ErrCredentialMismatch, "credential_mismatch", CapForbidden, "credential_mismatch"},
	}
	leakMarkers := []string{"SYNTH-VIRT-RESOLVER-ERROR-MUST-NOT-LEAK", "SYNTH-VIRT-TOKEN-MUST-NOT-LEAK", "SYNTH-VIRT-PASSWORD-MUST-NOT-LEAK", "SYNTH-VIRT-URI-MUST-NOT-LEAK", vProject, vHostID, vCredentialID, "synth-project-other", "synth-host-virt-b"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inventory, result, _, err := runVirtWithCredentials(t, h, nil, tc.input, 2*time.Second, tc.creds)
			requireVirtFatal(t, inventory, err, tc.wantErr, tc.wantCode)
			if inventory.Status != StatusError {
				t.Fatalf("status = %q, want error", inventory.Status)
			}
			state := virtCapability(t, inventory.Capabilities, "binding")
			if state.Status != tc.capStatus || state.Detail != tc.capDetail {
				t.Fatalf("binding state = %+v, want %s/%s", state, tc.capStatus, tc.capDetail)
			}
			if inventory.HostRef != "" || len(inventory.Objects) != 0 || len(inventory.Relations) != 0 || len(inventory.Domains) != 0 {
				t.Fatalf("failed binding must not attribute or emit objects: %+v", inventory)
			}
			assertVirtNoLeak(t, []byte(err.Error()))
			assertVirtNoLeak(t, []byte(result.Summary))
			if result.Output != nil {
				raw, _ := json.Marshal(result.Output)
				assertVirtNoLeak(t, raw)
			}
			for _, marker := range leakMarkers {
				if strings.Contains(err.Error(), marker) {
					t.Errorf("error leaked marker %q: %v", marker, err)
				}
			}
		})
	}
	if calls := runner.callSnapshot(); len(calls) != 0 {
		t.Fatalf("failed credential binding must not touch runner, got %v", calls)
	}
	// A complete matching server-bound credential still drives the injected runner.
	okRunner := newFakeVirtRunner()
	okHandler := newVirtHandler(okRunner)
	resolver := &syntheticVirtResolver{projectID: vProject, hostID: vHostID}
	inventory, _, _, err := runVirtWithCredentials(t, okHandler, nil, virtInput(nil), 2*time.Second, resolver)
	if err != nil {
		t.Fatalf("bound success returned unexpected error: %v", err)
	}
	if inventory.Status != StatusOK || resolver.calls != 1 || len(resolver.ids) != 1 || resolver.ids[0] != vCredentialID {
		t.Fatalf("bound success status=%q resolver calls=%d ids=%v", inventory.Status, resolver.calls, resolver.ids)
	}
}
