package backend

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

const hygonOSRelease = `NAME="BigCloud Enterprise Linux"
ID="bclinux"
VERSION_ID="21.10"
VERSION_CODENAME="synthetic"
PRETTY_NAME="BigCloud Enterprise Linux 21.10"`

const hygonUname = `Linux 5.10.0-synth.x86_64 x86_64`

const hygonLscpu = `Architecture:                    x86_64
CPU op-mode(s):                  32-bit, 64-bit
Byte Order:                      Little Endian
CPU(s):                          64
On-line CPU(s) list:             0-63
Thread(s) per core:              2
Core(s) per socket:              32
Socket(s):                       1
NUMA node(s):                    2
Vendor ID:                       HygonGenuine
CPU family:                      24
Model:                           1
Model name:                      Hygon C86 7380 32-core Processor
Stepping:                        1
Virtualization:                  AMD-V
Microcode:                       0x10000`

const hygonMeminfo = `MemTotal:       65536000 kB
MemFree:        1000000 kB
MemAvailable:   50000000 kB
SwapTotal:      8388608 kB
HugePages_Total:       0`

const hygonLsblk = `NAME="sda" TYPE="disk" SIZE="1073741824" FSTYPE="" MOUNTPOINT="" PKNAME=""
NAME="sda1" TYPE="part" SIZE="536870912" FSTYPE="ext4" MOUNTPOINT="/" PKNAME="sda"
NAME="sda2" TYPE="part" SIZE="536870912" FSTYPE="LVM2_member" MOUNTPOINT="" PKNAME="sda"
NAME="sdb" TYPE="disk" SIZE="2147483648" FSTYPE="" MOUNTPOINT="" PKNAME=""
NAME="vg0-lv_root" TYPE="lvm" SIZE="536870912" FSTYPE="xfs" MOUNTPOINT="/var" PKNAME="dm-0"
NAME="loop0" TYPE="loop" SIZE="65536" FSTYPE="squashfs" MOUNTPOINT="/snap/synth" PKNAME=""
NAME="sr0" TYPE="rom" SIZE="1024" FSTYPE="" MOUNTPOINT="" PKNAME=""`

const hygonLVM = `{"report":[{"pv":[{"pv_name":"/dev/sda2","vg_name":"vg0","pv_size":"536870912"},{"pv_name":"/dev/sdb","vg_name":"","pv_size":"2147483648"}],"vg":[{"vg_name":"vg0","vg_size":"536870912","vg_free":"268435456"}],"lv":[{"lv_name":"lv_root","vg_name":"vg0","lv_size":"268435456","lv_attr":"-wi-ao----"},{"lv_name":"lv_var","vg_name":"vg0","lv_size":"268435456","lv_attr":"-wi-ao----"},{"lv_name":"lv_data","vg_name":"vg0","lv_size":"268435456","lv_attr":"twi-a-t---"}]}]}`

const hygonDf = `Filesystem     Type  1-blocks      Used  Available Capacity Mounted on
/dev/sda1      ext4   536870912 107374182 429496730        20% /
/dev/mapper/vg0-lv_var xfs 268435456 26843546 241591910 10% /var
tmpfs          tmpfs  1048576        0   1048576         0% /run/synthetic`

const hygonIP = `1: lo    inet 127.0.0.1/8 scope host lo       valid_lft forever preferred_lft forever
1: lo    inet6 ::1/128 scope host        valid_lft forever preferred_lft forever
1: lo    link/loopback 00:00:00:00:00:00 brd 00:00:00:00:00:00
2: eth0    inet 192.0.2.10/24 brd 192.0.2.255 scope global dynamic eth0       valid_lft 86400sec preferred_lft 86400sec
2: eth0    inet6 2001:db8::10/64 scope global        valid_lft forever preferred_lft forever
2: eth0    link/ether 02:00:00:00:00:01 brd ff:ff:ff:ff:ff:ff
3: eth1    inet 198.51.100.20/24 scope global eth1       valid_lft forever preferred_lft forever
3: eth1    link/ether 02:00:00:00:00:02 brd ff:ff:ff:ff:ff:ff
4: bond0    inet 192.0.2.30/24 scope global bond0       valid_lft forever preferred_lft forever
4: bond0    link/ether 02:00:00:00:00:03 brd ff:ff:ff:ff:ff:ff
5: br0    inet 192.0.2.40/24 scope global br0       valid_lft forever preferred_lft forever
5: br0    link/ether 02:00:00:00:00:04 brd ff:ff:ff:ff:ff:ff
6: veth0@if17    link/ether 02:00:00:00:00:05 brd ff:ff:ff:ff:ff:ff link-netnsid 0
7: tun0    inet 198.51.100.50/24 scope global tun0       valid_lft forever preferred_lft forever
7: tun0    link/none
8: dummy0    inet 192.0.2.60/24 scope global dummy0       valid_lft forever preferred_lft forever
8: dummy0    link/ether 02:00:00:00:00:06 brd ff:ff:ff:ff:ff:ff
9: foo0    link/ether 02:00:00:00:00:07 brd ff:ff:ff:ff:ff:ff`

const hygonRoute = `default via 192.0.2.1 dev eth0 proto static metric 100
192.0.2.0/24 dev eth0 proto kernel scope link src 192.0.2.10 metric 100
198.51.100.0/24 dev eth1 proto kernel scope link src 198.51.100.20
default via 2001:db8::1 dev eth0 metric 1024 pref medium
2001:db8::/64 dev eth0 proto kernel metric 256 pref medium
fe80::/64 dev eth0 proto kernel metric 256 pref medium`

const hygonSystemctl = `ssh.service loaded active running Synthetic secure shell
crond.service loaded active running Synthetic scheduler
demo-worker.service loaded active exited Synthetic demo worker
demo-failed.service loaded failed failed Synthetic failed unit
demo-inactive.service loaded inactive dead Synthetic inactive unit`

const hygonRPM = `kernel 5.10.0-synthetic
openssl 3.0.7-synthetic
openssh 8.8p1-synthetic
glibc 2.34-synthetic
systemd 249-synthetic
bash 5.1-synthetic
python3 3.9-synthetic
demo-agent 1.0.0-synthetic`

const hygonSS = `tcp LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:(("sshd",pid=101,fd=3))
tcp LISTEN 0 128 192.0.2.10:8080 0.0.0.0:* users:(("demo-api",pid=202,fd=4))
tcp6 LISTEN 0 128 [::]:443 [::]:* users:(("edge-proxy",pid=303,fd=5))
udp UNCONN 0 0 192.0.2.10:123 0.0.0.0:* users:(("chronyd",pid=404,fd=6))`

const hygonLsmod = `Module                  Size  Used by
dm_mod                163840  2
bonding               204800  0
dummy                  16384  0
tun                    57344  1`

const kunpengOSRelease = `NAME="BigCloud Enterprise Linux"
ID="bclinux"
VERSION_ID="21.10"
VERSION_CODENAME="synthetic-arm"`

const kunpengUname = `Linux 5.10.0-synth.aarch64 aarch64`

const kunpengLscpu = `Architecture:                    aarch64
CPU op-mode(s):                  64-bit
Byte Order:                      Little Endian
CPU(s):                          96
On-line CPU(s) list:             0-95
Thread(s) per core:              1
Core(s) per socket:              48
Socket(s):                       2
NUMA node(s):                    4
Vendor ID:                       HiSilicon
BIOS Vendor ID:                  HiSilicon
Model name:                      Kunpeng-920
CPU implementer:                 0x48
CPU architecture:                8
CPU variant:                     0x1
CPU part:                        0xd01
CPU revision:                    0`

const kunpengMeminfo = `MemTotal:       131072000 kB
MemFree:        2000000 kB
MemAvailable:   100000000 kB`

const kunpengLsblk = `NAME="nvme0n1" TYPE="disk" SIZE="2147483648" FSTYPE="" MOUNTPOINT="" PKNAME=""
NAME="nvme0n1p1" TYPE="part" SIZE="536870912" FSTYPE="vfat" MOUNTPOINT="/boot/efi" PKNAME="nvme0n1"
NAME="nvme0n1p2" TYPE="part" SIZE="1610612736" FSTYPE="LVM2_member" MOUNTPOINT="" PKNAME="nvme0n1"
NAME="vg0-lv_root" TYPE="lvm" SIZE="1073741824" FSTYPE="ext4" MOUNTPOINT="/" PKNAME="dm-0"
NAME="vg0-lv_swap" TYPE="lvm" SIZE="536870912" FSTYPE="swap" MOUNTPOINT="[SWAP]" PKNAME="dm-1"`

const kunpengLVM = `{"report":[{"pv":[{"pv_name":"/dev/nvme0n1p2","vg_name":"vg0","pv_size":"1610612736"}],"vg":[{"vg_name":"vg0","vg_size":"1610612736","vg_free":"33554432"}],"lv":[{"lv_name":"lv_root","vg_name":"vg0","lv_size":"1073741824","lv_attr":"-wi-ao----"},{"lv_name":"lv_swap","vg_name":"vg0","lv_size":"536870912","lv_attr":"-wi-ao----"}]}]}`

const kunpengDf = `Filesystem     Type  1-blocks      Used  Available Capacity Mounted on
/dev/nvme0n1p1 vfat  536870912   1048576  535822336        1% /boot/efi
/dev/mapper/vg0-lv_root ext4 2147483648 107374182 2040109466 5% /`

const kunpengIP = `1: lo    inet 127.0.0.1/8 scope host lo
1: lo    inet6 ::1/128 scope host
1: lo    link/loopback 00:00:00:00:00:00 brd 00:00:00:00:00:00
2: enp125s0f0    inet 198.51.100.11/24 scope global enp125s0f0
2: enp125s0f0    inet6 2001:db8:1::11/64 scope global
2: enp125s0f0    link/ether 02:00:00:00:00:11 brd ff:ff:ff:ff:ff:ff
3: enp125s0f1    inet 198.51.100.12/24 scope global enp125s0f1
4: bond0    inet 192.0.2.100/24 scope global bond0
4: bond0    link/ether 02:00:00:00:00:13 brd ff:ff:ff:ff:ff:ff
5: br-data    inet 192.0.2.110/24 scope global br-data
5: br-data    link/ether 02:00:00:00:00:14 brd ff:ff:ff:ff:ff:ff
6: veth9@if2    link/ether 02:00:00:00:00:15 brd ff:ff:ff:ff:ff:ff
7: tun1    inet 198.51.100.111/24 scope global tun1
8: dummy1    inet 192.0.2.120/24 scope global dummy1`

const kunpengRoute = `default via 192.0.2.1 dev bond0 proto static metric 100
192.0.2.0/24 dev bond0 proto kernel scope link src 192.0.2.100 metric 100
default via 2001:db8:1::1 dev bond0 metric 1024 pref medium
2001:db8:1::/64 dev bond0 proto kernel metric 256 pref medium`

const kunpengSystemctl = `sshd.service loaded active running Synthetic remote login
kubelet-demo.service loaded active running Synthetic workload agent
k8s-failed.service loaded failed failed Synthetic failed workload
k8s-inactive.service loaded inactive dead Synthetic inactive workload`

const kunpengDPKG = `bash 5.1-2ubuntu1.synthetic
libc6:arm64 2.34-0ubuntu3.synthetic
openssl 3.0.7-1.synthetic
openssh-server 1:8.8p1-1.synthetic
systemd 249.11-0ubuntu3.synthetic
python3 3.10.6-1.synthetic
demo-pkg:arm64 1.0.synthetic`

const kunpengSS = `tcp LISTEN 0 128 0.0.0.0:22 0.0.0.0:* users:(("sshd",pid=111,fd=3))
tcp6 LISTEN 0 128 [::]:6443 [::]:* users:(("kube-demo",pid=222,fd=4))
udp6 UNCONN 0 0 [::]:5353 [::]:* users:(("mdns-demo",pid=333,fd=5))`

const kunpengLsmod = `Module                  Size  Used by
bonding               204800  0
veth                   24576  0
kvm                  1234567  1`

func hygonSnapshot() map[string]any {
	return map[string]any{
		"os_release": hygonOSRelease,
		"uname":      hygonUname,
		"lscpu":      hygonLscpu,
		"meminfo":    hygonMeminfo,
		"lsblk":      hygonLsblk,
		"lvm":        hygonLVM,
		"df":         hygonDf,
		"ip":         hygonIP,
		"route":      hygonRoute,
		"systemctl":  hygonSystemctl,
		"rpm":        hygonRPM,
		"ss":         hygonSS,
		"lsmod":      hygonLsmod,
	}
}

func kunpengSnapshot() map[string]any {
	return map[string]any{
		"os_release": kunpengOSRelease,
		"uname":      kunpengUname,
		"lscpu":      kunpengLscpu,
		"meminfo":    kunpengMeminfo,
		"lsblk":      kunpengLsblk,
		"lvm":        kunpengLVM,
		"df":         kunpengDf,
		"ip":         kunpengIP,
		"route":      kunpengRoute,
		"systemctl":  kunpengSystemctl,
		"dpkg":       kunpengDPKG,
		"ss":         kunpengSS,
		"lsmod":      kunpengLsmod,
	}
}

func runResources(t *testing.T, observations map[string]any) (ResourcesOutput, capapi.Result) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"project_id":   "synthetic-project",
		"observations": observations,
	})
	if err != nil {
		t.Fatalf("marshal synthetic input: %v", err)
	}
	result, err := NewResourcesHandler().Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-synthetic",
		Input:       payload,
		Attempt:     1,
		MaxAttempts: 1,
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output, ok := result.Output.(ResourcesOutput)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	return output, result
}

func marshalResourcesOutput(t *testing.T, output ResourcesOutput) string {
	t.Helper()
	raw, err := json.Marshal(output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	return string(raw)
}

func requireNoSensitiveTokens(t *testing.T, text string, forbidden ...string) {
	t.Helper()
	lowered := strings.ToLower(text)
	for _, token := range forbidden {
		if token == "" {
			continue
		}
		if strings.Contains(lowered, strings.ToLower(token)) {
			t.Errorf("output leaked forbidden raw token %q", token)
		}
	}
}

func sourceByKey(t *testing.T, output ResourcesOutput, key string) SourceEvidence {
	t.Helper()
	for _, source := range output.Sources {
		if source.Source == key {
			return source
		}
	}
	t.Fatalf("source %q not found", key)
	return SourceEvidence{}
}

func degradationBySection(output ResourcesOutput, section string) (Degradation, bool) {
	for _, item := range output.Degradations {
		if item.Section == section {
			return item, true
		}
	}
	return Degradation{}, false
}

func requireIntPointer(t *testing.T, name string, got *int, want int) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("%s = %v, want %d", name, got, want)
	}
}

func requireInt64Pointer(t *testing.T, name string, got *int64, want int64) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("%s = %v, want %d", name, got, want)
	}
}

var hygonSensitiveTokens = []string{
	"192.0.2", "198.51.100", "127.0.0.1", "2001:db8", "fe80:", "::1",
	"02:00:00", "ff:ff:ff", "00:00:00:00:00",
	"/dev/sda", "/dev/sdb", "/dev/mapper", "vg0", "lv_root", "lv_var", "lv_data",
	"sda1", "sda2", "sr0", "sdb", "eth0", "eth1", "bond0", "br0", "veth0",
	"tun0", "dummy0", "foo0", "@if17", "valid_lft", "users:((", "fd=",
	"synthetic secure shell", "synthetic failed unit", "synthetic scheduler",
	"demo-agent",
}

var kunpengSensitiveTokens = []string{
	"192.0.2", "198.51.100", "127.0.0.1", "2001:db8", "fe80:", "::1",
	"02:00:00", "ff:ff:ff", "00:00:00:00:00",
	"/dev/nvme", "/dev/mapper", "nvme0n1", "vg0", "lv_root", "lv_swap",
	"enp125", "bond0", "br-data", "veth9", "@if2", "tun1", "dummy1",
	"valid_lft", "users:((", "fd=", "synthetic remote login",
	"synthetic failed workload", "synthetic workload agent", "demo-pkg",
	"/boot/efi", "[swap]",
}

func TestOSResourcesHygonX8664Synthetic(t *testing.T) {
	output, result := runResources(t, hygonSnapshot())
	if output.Status != resourceStatusOK || output.Static.Status != resourceStatusOK || output.Dynamic.Status != resourceStatusOK {
		t.Fatalf("status overall=%s static=%s(%s) dynamic=%s(%s) degradations=%+v",
			output.Status, output.Static.Status, output.Static.Reason, output.Dynamic.Status, output.Dynamic.Reason, output.Degradations)
	}
	if len(output.Objects) != 1 || output.Objects[0].ObjectType != "os" || output.Objects[0].ModuleID != "os" || output.Objects[0].Status != resourceStatusOK {
		t.Fatalf("objects = %+v", output.Objects)
	}
	if !reflect.DeepEqual(output.Objects[0].Static, output.Static) || !reflect.DeepEqual(output.Objects[0].Dynamic, output.Dynamic) {
		t.Fatalf("object static/dynamic does not match top-level output")
	}
	if output.Relations == nil || len(output.Relations) != 0 {
		t.Fatalf("relations = %#v", output.Relations)
	}
	if len(output.Evidence) != len(resourceSources) || len(output.Sources) != len(resourceSources) {
		t.Fatalf("evidence=%d sources=%d", len(output.Evidence), len(output.Sources))
	}
	if len(output.Degradations) != 0 {
		t.Fatalf("degradations = %+v", output.Degradations)
	}
	if !strings.HasPrefix(result.Summary, "os resources status=ok") || !strings.Contains(result.Summary, "sources_ok=13/14") {
		t.Fatalf("summary = %q", result.Summary)
	}
	if result.Artifacts == nil || len(result.Artifacts) != 0 {
		t.Fatalf("artifacts = %#v", result.Artifacts)
	}

	platform := output.Static.Platform
	if platform.Status != resourceStatusOK || platform.Data == nil || platform.Data.Distribution == nil {
		t.Fatalf("platform = %+v", platform)
	}
	if platform.Data.Distribution.ID != "bclinux" || platform.Data.Distribution.Name != "BigCloud Enterprise Linux" ||
		platform.Data.Distribution.Version != "21.10" || platform.Data.Distribution.Codename != "synthetic" {
		t.Fatalf("distribution = %+v", platform.Data.Distribution)
	}
	if platform.Data.Architecture != "x86_64" || platform.Data.ArchitectureFamily != "x86" || platform.Data.ArchitectureSource != "uname+lscpu" {
		t.Fatalf("platform data = %+v", platform.Data)
	}

	cpu := output.Static.CPU
	if cpu.Status != resourceStatusOK || cpu.Data == nil {
		t.Fatalf("cpu = %+v", cpu)
	}
	if cpu.Data.Architecture != "x86_64" || cpu.Data.ArchitectureFamily != "x86" {
		t.Fatalf("cpu arch = %+v", cpu.Data)
	}
	if cpu.Data.Vendor != "Hygon" || cpu.Data.Model != "Hygon C86 7380 32-core Processor" {
		t.Fatalf("cpu vendor/model = %q/%q", cpu.Data.Vendor, cpu.Data.Model)
	}
	requireIntPointer(t, "logical_cpus", cpu.Data.LogicalCPUs, 64)
	requireIntPointer(t, "sockets", cpu.Data.Sockets, 1)
	requireIntPointer(t, "cores_per_socket", cpu.Data.CoresPerSocket, 32)
	requireIntPointer(t, "threads_per_core", cpu.Data.ThreadsPerCore, 2)
	requireIntPointer(t, "total_cores", cpu.Data.TotalCores, 32)
	requireIntPointer(t, "numa_nodes", cpu.Data.NUMANodes, 2)
	if cpu.Data.X86 == nil || cpu.Data.ARM64 != nil {
		t.Fatalf("x86-specific fields = %+v arm64=%+v", cpu.Data.X86, cpu.Data.ARM64)
	}
	if cpu.Data.X86.Family != "24" || cpu.Data.X86.Model != "1" || cpu.Data.X86.Stepping != "1" ||
		cpu.Data.X86.Virtualization != "AMD-V" || cpu.Data.X86.Microcode != "0x10000" {
		t.Fatalf("x86 fields = %+v", cpu.Data.X86)
	}
	if len(cpu.Data.MissingFields) != 0 {
		t.Fatalf("missing fields = %v", cpu.Data.MissingFields)
	}

	memory := output.Static.Memory
	if memory.Status != resourceStatusOK || memory.Data == nil {
		t.Fatalf("memory = %+v", memory)
	}
	requireInt64Pointer(t, "total_bytes", memory.Data.TotalBytes, 65536000*1024)
	requireInt64Pointer(t, "swap_total_bytes", memory.Data.SwapTotalBytes, 8388608*1024)

	storage := output.Static.Storage
	if storage.Status != resourceStatusOK || storage.Data == nil {
		t.Fatalf("storage = %+v", storage)
	}
	lsblkSection := storage.Data.LSBLK
	if lsblkSection.Status != resourceStatusOK || lsblkSection.Data == nil {
		t.Fatalf("lsblk = %+v", lsblkSection)
	}
	lsblk := lsblkSection.Data
	if lsblk.Total != 7 || lsblk.Disks != 2 || lsblk.Partitions != 2 || lsblk.LVMDevices != 1 ||
		lsblk.CryptDevices != 0 || lsblk.LoopDevices != 1 || lsblk.OtherDevices != 1 {
		t.Fatalf("lsblk counts = %+v", lsblk)
	}
	if lsblk.ByType["disk"] != 2 || lsblk.ByType["part"] != 2 || lsblk.ByType["lvm"] != 1 ||
		lsblk.ByType["loop"] != 1 || lsblk.ByType["rom"] != 1 {
		t.Fatalf("lsblk by_type = %+v", lsblk.ByType)
	}
	if lsblk.WithFilesystem != 4 || lsblk.Mounted != 3 {
		t.Fatalf("lsblk fs/mount = %+v", lsblk)
	}
	if lsblk.FilesystemTypes["ext4"] != 1 || lsblk.FilesystemTypes["lvm2_member"] != 1 ||
		lsblk.FilesystemTypes["xfs"] != 1 || lsblk.FilesystemTypes["squashfs"] != 1 {
		t.Fatalf("lsblk filesystem_types = %+v", lsblk.FilesystemTypes)
	}
	lvmSection := storage.Data.LVM
	if lvmSection.Status != resourceStatusOK || lvmSection.Data == nil {
		t.Fatalf("lvm = %+v", lvmSection)
	}
	if lvmSection.Data.PV != 2 || lvmSection.Data.VG != 1 || lvmSection.Data.LV != 3 || lvmSection.Data.PVWithoutVG != 1 {
		t.Fatalf("lvm data = %+v", lvmSection.Data)
	}
	dfSection := storage.Data.DF
	if dfSection.Status != resourceStatusOK || dfSection.Data == nil {
		t.Fatalf("df = %+v", dfSection)
	}
	if dfSection.Data.Total != 3 || dfSection.Data.Mounted != 3 || dfSection.Data.ByType["ext4"] != 1 ||
		dfSection.Data.ByType["xfs"] != 1 || dfSection.Data.ByType["tmpfs"] != 1 {
		t.Fatalf("df data = %+v", dfSection.Data)
	}

	network := output.Static.Network
	if network.Status != resourceStatusOK || network.Data == nil {
		t.Fatalf("network = %+v", network)
	}
	interfaces := network.Data.Interfaces
	if interfaces.Status != resourceStatusOK || interfaces.Data == nil {
		t.Fatalf("interfaces = %+v", interfaces)
	}
	nif := interfaces.Data
	if nif.Total != 9 || nif.Unclassified != 1 {
		t.Fatalf("interfaces total/unclassified = %+v", nif)
	}
	wantClasses := map[string]int{"loopback": 1, "ethernet": 2, "bond": 1, "bridge": 1, "veth": 1, "tun": 1, "dummy": 1, "unknown": 1}
	for class, want := range wantClasses {
		if nif.ByClass[class] != want {
			t.Fatalf("interface class %s = %d, want %d (all=%+v)", class, nif.ByClass[class], want, nif.ByClass)
		}
	}
	if nif.LinkLayers["ether"] != 7 || nif.LinkLayers["loopback"] != 1 || nif.LinkLayers["none"] != 1 {
		t.Fatalf("link layers = %+v", nif.LinkLayers)
	}
	addrs := nif.Addresses
	if addrs.Total != 9 || addrs.IPv4 != 7 || addrs.IPv6 != 2 {
		t.Fatalf("address counts = %+v", addrs)
	}
	if addrs.ByScope["global"] != 7 || addrs.ByScope["host"] != 2 {
		t.Fatalf("address scopes = %+v", addrs.ByScope)
	}
	if addrs.InterfacesWithIPv4 != 7 || addrs.InterfacesWithIPv6 != 2 || addrs.InterfacesWithoutAddr != 2 {
		t.Fatalf("interface address coverage = %+v", addrs)
	}
	routes := network.Data.Routes
	if routes.Status != resourceStatusOK || routes.Data == nil {
		t.Fatalf("routes = %+v", routes)
	}
	if routes.Data.Total != 6 || routes.Data.IPv4 != 3 || routes.Data.IPv6 != 3 || routes.Data.UnspecifiedFamily != 0 ||
		routes.Data.Defaults != 2 || routes.Data.DefaultIPv4 != 1 || routes.Data.DefaultIPv6 != 1 || routes.Data.DefaultUnspecified != 0 {
		t.Fatalf("route data = %+v", routes.Data)
	}

	modules := output.Static.KernelModules
	if modules.Status != resourceStatusOK || modules.Data == nil {
		t.Fatalf("kernel modules = %+v", modules)
	}
	if modules.Data.Total != 4 || len(modules.Data.Names) != 4 || modules.Data.Names[0] != "bonding" ||
		modules.Data.Names[1] != "dm_mod" || modules.Data.Names[2] != "dummy" || modules.Data.Names[3] != "tun" {
		t.Fatalf("module data = %+v", modules.Data)
	}

	kernel := output.Dynamic.Kernel
	if kernel.Status != resourceStatusOK || kernel.Data == nil || kernel.Data.Release != "5.10.0-synth.x86_64" {
		t.Fatalf("kernel = %+v", kernel)
	}
	packages := output.Dynamic.Packages
	if packages.Status != resourceStatusOK || packages.Data == nil {
		t.Fatalf("packages = %+v", packages)
	}
	if packages.Data.RPM.Status != resourceStatusOK || packages.Data.RPM.Data == nil || packages.Data.RPM.Data.Total != 8 {
		t.Fatalf("rpm = %+v", packages.Data.RPM)
	}
	if packages.Data.DPKG.Status != resourceStatusUnknown || packages.Data.DPKG.Reason != "missing_observation" || packages.Data.DPKG.Data != nil {
		t.Fatalf("dpkg = %+v", packages.Data.DPKG)
	}
	if packages.Data.KeyVersions["openssl"] != "3.0.7-synthetic" || packages.Data.KeyVersions["kernel"] != "5.10.0-synthetic" ||
		packages.Data.KeyVersions["python3"] != "3.9-synthetic" {
		t.Fatalf("key versions = %+v", packages.Data.KeyVersions)
	}
	if _, exists := packages.Data.KeyVersions["demo-agent"]; exists {
		t.Fatalf("non-key package should not be retained: %+v", packages.Data.KeyVersions)
	}
	if source := sourceByKey(t, output, "dpkg"); source.Status != resourceStatusUnknown || source.Reason != "missing_observation" {
		t.Fatalf("dpkg source = %+v", source)
	}

	services := output.Dynamic.Services
	if services.Status != resourceStatusOK || services.Data == nil {
		t.Fatalf("services = %+v", services)
	}
	if services.Data.Total != 5 || services.Data.Active != 3 || services.Data.Failed != 1 ||
		services.Data.ByActiveState["active"] != 3 || services.Data.ByActiveState["failed"] != 1 || services.Data.ByActiveState["inactive"] != 1 {
		t.Fatalf("service data = %+v", services.Data)
	}
	if len(services.Data.FailedUnits) != 1 || services.Data.FailedUnits[0] != "demo-failed.service" || services.Data.FailedUnitsTruncated {
		t.Fatalf("failed units = %+v", services.Data.FailedUnits)
	}

	listeners := output.Dynamic.Listeners
	if listeners.Status != resourceStatusOK || listeners.Data == nil {
		t.Fatalf("listeners = %+v", listeners)
	}
	if listeners.Data.Total != 4 || listeners.Data.DistinctPorts != 4 {
		t.Fatalf("listener counts = %+v", listeners.Data)
	}
	if listeners.Data.ByNetID["tcp"] != 2 || listeners.Data.ByNetID["tcp6"] != 1 || listeners.Data.ByNetID["udp"] != 1 {
		t.Fatalf("listener netids = %+v", listeners.Data.ByNetID)
	}
	if !reflect.DeepEqual(listeners.Data.Ports, []int{22, 123, 443, 8080}) {
		t.Fatalf("ports = %v", listeners.Data.Ports)
	}
	processes := listeners.Data.Processes
	if processes.Status != resourceStatusOK || processes.Data == nil {
		t.Fatalf("listener processes = %+v", processes)
	}
	if processes.Data.Distinct != 4 || processes.Data.RowsWithProcess != 4 || processes.Data.RowsWithoutProcess != 0 {
		t.Fatalf("process data = %+v", processes.Data)
	}
	if !reflect.DeepEqual(processes.Data.Names, []string{"chronyd", "demo-api", "edge-proxy", "sshd"}) {
		t.Fatalf("process names = %v", processes.Data.Names)
	}

	for _, source := range output.Sources {
		if !source.ReadOnly {
			t.Fatalf("source %s is not marked read_only", source.Source)
		}
		if source.Status != resourceStatusUnknown && source.Bytes <= 0 {
			t.Fatalf("source %s bytes = %d", source.Source, source.Bytes)
		}
	}
	if source := sourceByKey(t, output, "lscpu"); source.Status != resourceStatusOK || source.Reason != "" {
		t.Fatalf("lscpu source = %+v", source)
	}
	if output.IgnoredObservations != 0 {
		t.Fatalf("ignored observations = %d", output.IgnoredObservations)
	}

	serialized := marshalResourcesOutput(t, output)
	requireNoSensitiveTokens(t, serialized, hygonSensitiveTokens...)
	requireNoSensitiveTokens(t, result.Summary, hygonSensitiveTokens...)
}

func TestOSResourcesKunpengAarch64Synthetic(t *testing.T) {
	output, result := runResources(t, kunpengSnapshot())
	if output.Status != resourceStatusOK || output.Static.Status != resourceStatusOK || output.Dynamic.Status != resourceStatusOK {
		t.Fatalf("status overall=%s static=%s(%s) dynamic=%s(%s) degradations=%+v",
			output.Status, output.Static.Status, output.Static.Reason, output.Dynamic.Status, output.Dynamic.Reason, output.Degradations)
	}
	if len(output.Degradations) != 0 {
		t.Fatalf("degradations = %+v", output.Degradations)
	}
	if !strings.Contains(result.Summary, "sources_ok=13/14") {
		t.Fatalf("summary = %q", result.Summary)
	}

	platform := output.Static.Platform
	if platform.Status != resourceStatusOK || platform.Data == nil || platform.Data.Distribution == nil {
		t.Fatalf("platform = %+v", platform)
	}
	if platform.Data.Distribution.ID != "bclinux" || platform.Data.Distribution.Version != "21.10" ||
		platform.Data.Distribution.Codename != "synthetic-arm" {
		t.Fatalf("distribution = %+v", platform.Data.Distribution)
	}
	if platform.Data.Architecture != "aarch64" || platform.Data.ArchitectureFamily != "arm64" || platform.Data.ArchitectureSource != "uname+lscpu" {
		t.Fatalf("platform data = %+v", platform.Data)
	}

	cpu := output.Static.CPU
	if cpu.Status != resourceStatusOK || cpu.Data == nil {
		t.Fatalf("cpu = %+v", cpu)
	}
	if cpu.Data.Architecture != "aarch64" || cpu.Data.ArchitectureFamily != "arm64" {
		t.Fatalf("cpu arch = %+v", cpu.Data)
	}
	if cpu.Data.Vendor != "HiSilicon" || cpu.Data.Model != "Kunpeng-920" {
		t.Fatalf("cpu vendor/model = %q/%q", cpu.Data.Vendor, cpu.Data.Model)
	}
	requireIntPointer(t, "logical_cpus", cpu.Data.LogicalCPUs, 96)
	requireIntPointer(t, "sockets", cpu.Data.Sockets, 2)
	requireIntPointer(t, "cores_per_socket", cpu.Data.CoresPerSocket, 48)
	requireIntPointer(t, "threads_per_core", cpu.Data.ThreadsPerCore, 1)
	requireIntPointer(t, "total_cores", cpu.Data.TotalCores, 96)
	requireIntPointer(t, "numa_nodes", cpu.Data.NUMANodes, 4)
	if cpu.Data.ARM64 == nil || cpu.Data.X86 != nil {
		t.Fatalf("arm64-specific fields = %+v x86=%+v", cpu.Data.ARM64, cpu.Data.X86)
	}
	if cpu.Data.ARM64.Implementer != "0x48" || cpu.Data.ARM64.Part != "0xd01" || cpu.Data.ARM64.Variant != "0x1" ||
		cpu.Data.ARM64.Revision != "0" || cpu.Data.ARM64.CPUArchitecture != "8" {
		t.Fatalf("arm64 fields = %+v", cpu.Data.ARM64)
	}

	memory := output.Static.Memory
	if memory.Status != resourceStatusOK || memory.Data == nil {
		t.Fatalf("memory = %+v", memory)
	}
	requireInt64Pointer(t, "total_bytes", memory.Data.TotalBytes, 131072000*1024)
	if memory.Data.SwapTotalBytes != nil {
		t.Fatalf("absent SwapTotal must not be defaulted: %d", *memory.Data.SwapTotalBytes)
	}

	storage := output.Static.Storage
	if storage.Status != resourceStatusOK || storage.Data == nil {
		t.Fatalf("storage = %+v", storage)
	}
	lsblk := storage.Data.LSBLK
	if lsblk.Status != resourceStatusOK || lsblk.Data == nil {
		t.Fatalf("lsblk = %+v", lsblk)
	}
	if lsblk.Data.Total != 5 || lsblk.Data.Disks != 1 || lsblk.Data.Partitions != 2 || lsblk.Data.LVMDevices != 2 ||
		lsblk.Data.CryptDevices != 0 || lsblk.Data.LoopDevices != 0 || lsblk.Data.OtherDevices != 0 {
		t.Fatalf("lsblk counts = %+v", lsblk.Data)
	}
	if lsblk.Data.WithFilesystem != 4 || lsblk.Data.Mounted != 3 ||
		lsblk.Data.FilesystemTypes["vfat"] != 1 || lsblk.Data.FilesystemTypes["lvm2_member"] != 1 ||
		lsblk.Data.FilesystemTypes["ext4"] != 1 || lsblk.Data.FilesystemTypes["swap"] != 1 {
		t.Fatalf("lsblk fs/mount = %+v", lsblk.Data)
	}
	lvm := storage.Data.LVM
	if lvm.Status != resourceStatusOK || lvm.Data == nil || lvm.Data.PV != 1 || lvm.Data.VG != 1 ||
		lvm.Data.LV != 2 || lvm.Data.PVWithoutVG != 0 {
		t.Fatalf("lvm = %+v", lvm)
	}
	df := storage.Data.DF
	if df.Status != resourceStatusOK || df.Data == nil || df.Data.Total != 2 || df.Data.Mounted != 2 ||
		df.Data.ByType["vfat"] != 1 || df.Data.ByType["ext4"] != 1 {
		t.Fatalf("df = %+v", df)
	}

	network := output.Static.Network
	if network.Status != resourceStatusOK || network.Data == nil {
		t.Fatalf("network = %+v", network)
	}
	interfaces := network.Data.Interfaces
	if interfaces.Status != resourceStatusOK || interfaces.Data == nil {
		t.Fatalf("interfaces = %+v", interfaces)
	}
	nif := interfaces.Data
	if nif.Total != 8 || nif.Unclassified != 0 {
		t.Fatalf("interfaces total/unclassified = %+v", nif)
	}
	wantClasses := map[string]int{"loopback": 1, "ethernet": 2, "bond": 1, "bridge": 1, "veth": 1, "tun": 1, "dummy": 1}
	for class, want := range wantClasses {
		if nif.ByClass[class] != want {
			t.Fatalf("interface class %s = %d, want %d (all=%+v)", class, nif.ByClass[class], want, nif.ByClass)
		}
	}
	if nif.LinkLayers["ether"] != 4 || nif.LinkLayers["loopback"] != 1 {
		t.Fatalf("link layers = %+v", nif.LinkLayers)
	}
	addrs := nif.Addresses
	if addrs.Total != 9 || addrs.IPv4 != 7 || addrs.IPv6 != 2 ||
		addrs.ByScope["global"] != 7 || addrs.ByScope["host"] != 2 ||
		addrs.InterfacesWithIPv4 != 7 || addrs.InterfacesWithIPv6 != 2 || addrs.InterfacesWithoutAddr != 1 {
		t.Fatalf("address summary = %+v", addrs)
	}
	routes := network.Data.Routes
	if routes.Status != resourceStatusOK || routes.Data == nil || routes.Data.Total != 4 ||
		routes.Data.IPv4 != 2 || routes.Data.IPv6 != 2 || routes.Data.Defaults != 2 ||
		routes.Data.DefaultIPv4 != 1 || routes.Data.DefaultIPv6 != 1 || routes.Data.DefaultUnspecified != 0 {
		t.Fatalf("routes = %+v", routes)
	}

	modules := output.Static.KernelModules
	if modules.Status != resourceStatusOK || modules.Data == nil || modules.Data.Total != 3 ||
		!reflect.DeepEqual(modules.Data.Names, []string{"bonding", "kvm", "veth"}) {
		t.Fatalf("kernel modules = %+v", modules)
	}
	kernel := output.Dynamic.Kernel
	if kernel.Status != resourceStatusOK || kernel.Data == nil || kernel.Data.Release != "5.10.0-synth.aarch64" {
		t.Fatalf("kernel = %+v", kernel)
	}

	packages := output.Dynamic.Packages
	if packages.Status != resourceStatusOK || packages.Data == nil {
		t.Fatalf("packages = %+v", packages)
	}
	if packages.Data.RPM.Status != resourceStatusUnknown || packages.Data.RPM.Reason != "missing_observation" || packages.Data.RPM.Data != nil {
		t.Fatalf("rpm = %+v", packages.Data.RPM)
	}
	if packages.Data.DPKG.Status != resourceStatusOK || packages.Data.DPKG.Data == nil || packages.Data.DPKG.Data.Total != 7 {
		t.Fatalf("dpkg = %+v", packages.Data.DPKG)
	}
	if packages.Data.KeyVersions["openssh-server"] != "1:8.8p1-1.synthetic" ||
		packages.Data.KeyVersions["libc6"] != "2.34-0ubuntu3.synthetic" ||
		packages.Data.KeyVersions["openssl"] != "3.0.7-1.synthetic" {
		t.Fatalf("key versions = %+v", packages.Data.KeyVersions)
	}
	if _, exists := packages.Data.KeyVersions["demo-pkg"]; exists {
		t.Fatalf("non-key package should not be retained: %+v", packages.Data.KeyVersions)
	}

	services := output.Dynamic.Services
	if services.Status != resourceStatusOK || services.Data == nil || services.Data.Total != 4 ||
		services.Data.Active != 2 || services.Data.Failed != 1 ||
		!reflect.DeepEqual(services.Data.FailedUnits, []string{"k8s-failed.service"}) {
		t.Fatalf("services = %+v", services)
	}
	listeners := output.Dynamic.Listeners
	if listeners.Status != resourceStatusOK || listeners.Data == nil || listeners.Data.Total != 3 ||
		listeners.Data.DistinctPorts != 3 || !reflect.DeepEqual(listeners.Data.Ports, []int{22, 5353, 6443}) {
		t.Fatalf("listeners = %+v", listeners)
	}
	if listeners.Data.ByNetID["tcp"] != 1 || listeners.Data.ByNetID["tcp6"] != 1 || listeners.Data.ByNetID["udp6"] != 1 {
		t.Fatalf("listener netids = %+v", listeners.Data.ByNetID)
	}
	processes := listeners.Data.Processes
	if processes.Status != resourceStatusOK || processes.Data == nil || processes.Data.Distinct != 3 ||
		!reflect.DeepEqual(processes.Data.Names, []string{"kube-demo", "mdns-demo", "sshd"}) {
		t.Fatalf("listener processes = %+v", processes)
	}

	serialized := marshalResourcesOutput(t, output)
	requireNoSensitiveTokens(t, serialized, kunpengSensitiveTokens...)
	requireNoSensitiveTokens(t, result.Summary, kunpengSensitiveTokens...)
}

func TestOSResourcesX8664AndAarch64AreExplicitlyDifferent(t *testing.T) {
	x86, _ := runResources(t, hygonSnapshot())
	arm, _ := runResources(t, kunpengSnapshot())
	if x86.Static.CPU.Data == nil || arm.Static.CPU.Data == nil {
		t.Fatalf("missing CPU data")
	}
	if x86.Static.CPU.Data.Architecture == arm.Static.CPU.Data.Architecture ||
		x86.Static.CPU.Data.ArchitectureFamily == arm.Static.CPU.Data.ArchitectureFamily {
		t.Fatalf("architecture not distinct: x86=%+v arm=%+v", x86.Static.CPU.Data, arm.Static.CPU.Data)
	}
	if x86.Static.CPU.Data.X86 == nil || x86.Static.CPU.Data.ARM64 != nil {
		t.Fatalf("x86 should expose only x86-specific fields")
	}
	if arm.Static.CPU.Data.ARM64 == nil || arm.Static.CPU.Data.X86 != nil {
		t.Fatalf("aarch64 should expose only arm64-specific fields")
	}
	x86JSON := marshalResourcesOutput(t, x86)
	armJSON := marshalResourcesOutput(t, arm)
	if strings.Contains(x86JSON, "\"arm64\":{") || strings.Contains(armJSON, "\"x86\":{") {
		t.Fatalf("architecture-specific field namespaces leaked across architectures")
	}
}

func TestOSResourcesMissingObservationsAreExplicitAndIsolated(t *testing.T) {
	snapshot := hygonSnapshot()
	delete(snapshot, "lscpu")
	output, _ := runResources(t, snapshot)
	if output.Status != resourceStatusPartial || output.Static.Status != resourceStatusPartial || output.Dynamic.Status != resourceStatusOK {
		t.Fatalf("status overall=%s static=%s dynamic=%s", output.Status, output.Static.Status, output.Dynamic.Status)
	}
	if output.Static.CPU.Status != resourceStatusPartial || output.Static.CPU.Reason != "lscpu_unknown" {
		t.Fatalf("cpu section = %+v", output.Static.CPU)
	}
	if output.Static.CPU.Data == nil || output.Static.CPU.Data.Architecture != "x86_64" ||
		output.Static.CPU.Data.Model != "" || output.Static.CPU.Data.Sockets != nil ||
		output.Static.CPU.Data.LogicalCPUs != nil {
		t.Fatalf("cpu data must keep only observed fallback fields: %+v", output.Static.CPU.Data)
	}
	source := sourceByKey(t, output, "lscpu")
	if source.Status != resourceStatusUnknown || source.Reason != "missing_observation" {
		t.Fatalf("lscpu source = %+v", source)
	}
	degradation, ok := degradationBySection(output, "static.cpu")
	if !ok || degradation.Status != resourceStatusPartial || degradation.Reason != "lscpu_unknown" {
		t.Fatalf("cpu degradation = %+v ok=%v", degradation, ok)
	}
	if output.Static.Memory.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK ||
		output.Dynamic.Listeners.Status != resourceStatusOK || output.Static.Platform.Status != resourceStatusOK {
		t.Fatalf("missing lscpu must not break independent sections")
	}
}

func TestOSResourcesForbiddenSourceIsExplicitAndRedacted(t *testing.T) {
	snapshot := hygonSnapshot()
	snapshot["lscpu"] = map[string]any{"status": "forbidden", "text": "lscpu: permission denied TOPSECRET-FORBIDDEN"}
	output, _ := runResources(t, snapshot)
	if output.Status != resourceStatusPartial {
		t.Fatalf("overall status = %s", output.Status)
	}
	if output.Static.CPU.Status != resourceStatusForbidden || output.Static.CPU.Reason != "permission_denied" {
		t.Fatalf("cpu section = %+v", output.Static.CPU)
	}
	if output.Static.CPU.Data == nil || output.Static.CPU.Data.Architecture != "x86_64" || output.Static.CPU.Data.Model != "" {
		t.Fatalf("cpu data = %+v", output.Static.CPU.Data)
	}
	source := sourceByKey(t, output, "lscpu")
	if source.Status != resourceStatusForbidden || source.Reason != "permission_denied" {
		t.Fatalf("lscpu source = %+v", source)
	}
	degradation, ok := degradationBySection(output, "static.cpu")
	if !ok || degradation.Status != resourceStatusForbidden {
		t.Fatalf("cpu degradation = %+v ok=%v", degradation, ok)
	}
	if output.Dynamic.Kernel.Status != resourceStatusOK || output.Static.Memory.Status != resourceStatusOK ||
		output.Static.Storage.Status != resourceStatusOK || output.Dynamic.Listeners.Status != resourceStatusOK {
		t.Fatalf("forbidden lscpu must not break independent sections")
	}
	serialized := marshalResourcesOutput(t, output)
	requireNoSensitiveTokens(t, serialized, "TOPSECRET", "permission denied")
}

func TestOSResourcesUnsupportedSourceAndArchitectureAreExplicit(t *testing.T) {
	snapshot := hygonSnapshot()
	snapshot["df"] = map[string]any{"status": "unsupported", "text": "df: command not found TOPSECRET-DF"}
	output, _ := runResources(t, snapshot)
	if output.Status != resourceStatusPartial || output.Static.Storage.Status != resourceStatusPartial {
		t.Fatalf("status overall=%s storage=%s", output.Status, output.Static.Storage.Status)
	}
	dfSection := output.Static.Storage.Data.DF
	if dfSection.Status != resourceStatusUnsupported || dfSection.Reason != "command_unavailable" || dfSection.Data != nil {
		t.Fatalf("df section = %+v", dfSection)
	}
	if output.Static.Storage.Data.LSBLK.Status != resourceStatusOK || output.Static.Storage.Data.LVM.Status != resourceStatusOK {
		t.Fatalf("other storage sources must remain ok")
	}
	if output.Static.Network.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
		t.Fatalf("unsupported df must not break other sections")
	}
	requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET", "command not found")

	snapshot = hygonSnapshot()
	snapshot["uname"] = "Linux 5.10.0-synth riscv64"
	snapshot["lscpu"] = strings.Replace(hygonLscpu, "Architecture:                    x86_64", "Architecture:                    riscv64", 1)
	output, _ = runResources(t, snapshot)
	if output.Status != resourceStatusPartial {
		t.Fatalf("overall status = %s", output.Status)
	}
	if source := sourceByKey(t, output, "uname"); source.Status != resourceStatusUnsupported || source.Reason != "unsupported_architecture" {
		t.Fatalf("uname source = %+v", source)
	}
	if source := sourceByKey(t, output, "lscpu"); source.Status != resourceStatusUnsupported || source.Reason != "unsupported_architecture" {
		t.Fatalf("lscpu source = %+v", source)
	}
	if output.Static.Platform.Status != resourceStatusPartial || output.Static.Platform.Data == nil ||
		output.Static.Platform.Data.Architecture != "" || output.Static.Platform.Data.ArchitectureFamily != "" {
		t.Fatalf("platform = %+v data=%+v", output.Static.Platform, output.Static.Platform.Data)
	}
	if output.Static.CPU.Status != resourceStatusUnsupported || output.Static.CPU.Reason != "unsupported_architecture" {
		t.Fatalf("cpu section = %+v", output.Static.CPU)
	}
	if output.Static.CPU.Data == nil || output.Static.CPU.Data.Architecture != "" || output.Static.CPU.Data.X86 != nil || output.Static.CPU.Data.ARM64 != nil {
		t.Fatalf("cpu data must not invent a supported architecture: %+v", output.Static.CPU.Data)
	}
	if output.Dynamic.Kernel.Status != resourceStatusUnsupported || output.Dynamic.Kernel.Data == nil ||
		output.Dynamic.Kernel.Data.Release != "5.10.0-synth" {
		t.Fatalf("kernel section = %+v", output.Dynamic.Kernel)
	}
	if output.Static.Memory.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
		t.Fatalf("unsupported arch must not break independent sections")
	}
}

func TestOSResourcesMalformedSourcesAreExplicitAndIsolated(t *testing.T) {
	t.Run("lvm", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["lvm"] = "{\"report\": TOPSECRET-LVM-RAW"
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial || output.Static.Storage.Status != resourceStatusPartial {
			t.Fatalf("status overall=%s storage=%s", output.Status, output.Static.Storage.Status)
		}
		lvm := output.Static.Storage.Data.LVM
		if lvm.Status != resourceStatusMalformed || lvm.Reason != "malformed_output" || lvm.Data != nil {
			t.Fatalf("lvm section = %+v", lvm)
		}
		if output.Static.Storage.Data.LSBLK.Status != resourceStatusOK || output.Static.Storage.Data.DF.Status != resourceStatusOK {
			t.Fatalf("other storage sources must remain ok")
		}
		if output.Static.Network.Status != resourceStatusOK || output.Dynamic.Listeners.Status != resourceStatusOK {
			t.Fatalf("malformed lvm must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET", "report")
	})

	t.Run("meminfo", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["meminfo"] = "MemTotal: not-a-number kB TOPSECRET-MEM"
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		memory := output.Static.Memory
		if memory.Status != resourceStatusMalformed || memory.Reason != "malformed_output" || memory.Data != nil {
			t.Fatalf("memory section = %+v", memory)
		}
		if output.Static.CPU.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
			t.Fatalf("malformed meminfo must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET", "not-a-number")
	})

	t.Run("systemctl", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["systemctl"] = hygonSystemctl + "\nnot-a-service-line TOPSECRET-SYSTEMCTL\n"
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		services := output.Dynamic.Services
		if services.Status != resourceStatusMalformed || services.Reason != "malformed_output" {
			t.Fatalf("services section = %+v", services)
		}
		if services.Data == nil || services.Data.Total != 5 || services.Data.Active != 3 || services.Data.Failed != 1 {
			t.Fatalf("valid service rows should still be summarized: %+v", services.Data)
		}
		if output.Static.Storage.Status != resourceStatusOK || output.Dynamic.Listeners.Status != resourceStatusOK {
			t.Fatalf("malformed systemctl must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET", "not-a-service-line")
	})

	t.Run("invalid_observation_value", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["ss"] = 12345
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		listeners := output.Dynamic.Listeners
		if listeners.Status != resourceStatusMalformed || listeners.Reason != "invalid_observation" || listeners.Data != nil {
			t.Fatalf("listeners section = %+v", listeners)
		}
		if output.Static.CPU.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
			t.Fatalf("invalid ss observation must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "12345")
	})

	t.Run("invalid_status", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["df"] = map[string]any{"status": "successful", "text": hygonDf}
		output, _ := runResources(t, snapshot)
		if output.Static.Storage.Data.DF.Status != resourceStatusMalformed || output.Static.Storage.Data.DF.Reason != "invalid_status" {
			t.Fatalf("df section = %+v", output.Static.Storage.Data.DF)
		}
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
	})

	t.Run("top_level_invalid_json", func(t *testing.T) {
		_, err := NewResourcesHandler().Handle(context.Background(), capapi.Request{Input: []byte("{not-json TOPSECRET-INPUT")})
		if err == nil {
			t.Fatalf("expected invalid input error")
		}
		if strings.Contains(err.Error(), "TOPSECRET") || strings.Contains(err.Error(), "{not-json") {
			t.Fatalf("error echoed raw input: %v", err)
		}
	})
}

func TestOSResourcesTruncatedAndOversizedSourcesAreExplicitAndBounded(t *testing.T) {
	t.Run("truncated_flag_keeps_valid_prefix", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["lsblk"] = map[string]any{"text": hygonLsblk, "truncated": true}
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial || output.Static.Storage.Status != resourceStatusPartial {
			t.Fatalf("status overall=%s storage=%s", output.Status, output.Static.Storage.Status)
		}
		lsblk := output.Static.Storage.Data.LSBLK
		if lsblk.Status != resourceStatusPartial || lsblk.Reason != "truncated" || lsblk.Data == nil || lsblk.Data.Total != 7 {
			t.Fatalf("lsblk section = %+v data=%+v", lsblk, lsblk.Data)
		}
		source := sourceByKey(t, output, "lsblk")
		if source.Status != resourceStatusPartial || source.Reason != "truncated" {
			t.Fatalf("lsblk source = %+v", source)
		}
		if output.Static.Storage.Data.LVM.Status != resourceStatusOK || output.Static.Storage.Data.DF.Status != resourceStatusOK {
			t.Fatalf("truncated lsblk must not break sibling sources")
		}
	})

	t.Run("oversized_text_is_capped_and_partial", func(t *testing.T) {
		snapshot := hygonSnapshot()
		huge := "MemTotal:       1024 kB\n" + strings.Repeat("MemFree:        1 kB\n", maxObservationBytes)
		snapshot["meminfo"] = huge
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		memory := output.Static.Memory
		if memory.Status != resourceStatusPartial || memory.Reason != "truncated" || memory.Data == nil {
			t.Fatalf("memory section = %+v", memory)
		}
		requireInt64Pointer(t, "total_bytes", memory.Data.TotalBytes, 1024*1024)
		source := sourceByKey(t, output, "meminfo")
		if source.Bytes != maxObservationBytes || source.Reason != "truncated" {
			t.Fatalf("meminfo source bytes=%d reason=%s", source.Bytes, source.Reason)
		}
		if output.Static.CPU.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
			t.Fatalf("oversized meminfo must not break other sections")
		}
		serialized := marshalResourcesOutput(t, output)
		if len(serialized) > 64*1024 {
			t.Fatalf("output is not bounded: %d bytes", len(serialized))
		}
	})

	t.Run("oversized_malformed_text_becomes_partial_without_data", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["df"] = strings.Repeat("TOPSECRET-OVERSIZED ", maxObservationBytes)
		output, _ := runResources(t, snapshot)
		dfSection := output.Static.Storage.Data.DF
		if dfSection.Status != resourceStatusPartial || dfSection.Reason != "truncated" || dfSection.Data != nil {
			t.Fatalf("df section = %+v", dfSection)
		}
		source := sourceByKey(t, output, "df")
		if source.Bytes != maxObservationBytes {
			t.Fatalf("df source bytes = %d", source.Bytes)
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET")
	})

	t.Run("nonzero_exit_keeps_valid_text_as_partial", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["route"] = map[string]any{"text": hygonRoute, "exit_code": 2}
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial || output.Static.Network.Status != resourceStatusPartial {
			t.Fatalf("status overall=%s network=%s", output.Status, output.Static.Network.Status)
		}
		routes := output.Static.Network.Data.Routes
		if routes.Status != resourceStatusPartial || routes.Reason != "nonzero_exit" || routes.Data == nil || routes.Data.Total != 6 {
			t.Fatalf("routes section = %+v data=%+v", routes, routes.Data)
		}
		source := sourceByKey(t, output, "route")
		if source.Status != resourceStatusPartial || source.Reason != "nonzero_exit" {
			t.Fatalf("route source = %+v", source)
		}
		if output.Static.Network.Data.Interfaces.Status != resourceStatusOK {
			t.Fatalf("nonzero route exit must not break interfaces")
		}
	})

	t.Run("explicit_partial_status_from_collector", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["df"] = map[string]any{"status": "partial", "text": hygonDf}
		output, _ := runResources(t, snapshot)
		dfSection := output.Static.Storage.Data.DF
		if dfSection.Status != resourceStatusPartial || dfSection.Reason != "source_incomplete" ||
			dfSection.Data == nil || dfSection.Data.Total != 3 {
			t.Fatalf("df section = %+v", dfSection)
		}
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
	})
}

func TestOSResourcesUnknownStatusAndCPUConsistencyDegradations(t *testing.T) {
	t.Run("unknown_status_ignores_text", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["lsmod"] = map[string]any{"status": "unknown", "text": "dm_mod 1 0 TOPSECRET-MODULE"}
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial || output.Static.KernelModules.Status != resourceStatusUnknown ||
			output.Static.KernelModules.Reason != "source_unavailable" || output.Static.KernelModules.Data != nil {
			t.Fatalf("kernel modules = %+v overall=%s", output.Static.KernelModules, output.Status)
		}
		if output.Dynamic.Services.Status != resourceStatusOK || output.Static.Storage.Status != resourceStatusOK {
			t.Fatalf("unknown lsmod must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET")
	})

	t.Run("topology_mismatch_is_partial_not_corrected", func(t *testing.T) {
		snapshot := hygonSnapshot()
		replaced := strings.Replace(hygonLscpu, "CPU(s):                          64", "CPU(s):                          48", 1)
		if replaced == hygonLscpu {
			t.Fatalf("fixture replacement failed")
		}
		snapshot["lscpu"] = replaced
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial || output.Static.CPU.Status != resourceStatusPartial ||
			output.Static.CPU.Reason != "topology_mismatch" {
			t.Fatalf("cpu = %+v overall=%s", output.Static.CPU, output.Status)
		}
		requireIntPointer(t, "logical_cpus", output.Static.CPU.Data.LogicalCPUs, 48)
		requireIntPointer(t, "sockets", output.Static.CPU.Data.Sockets, 1)
		requireIntPointer(t, "cores_per_socket", output.Static.CPU.Data.CoresPerSocket, 32)
		requireIntPointer(t, "threads_per_core", output.Static.CPU.Data.ThreadsPerCore, 2)
		if output.Static.Platform.Status != resourceStatusOK || output.Static.Memory.Status != resourceStatusOK {
			t.Fatalf("topology mismatch must not break other sections")
		}
	})

	t.Run("missing_cpu_field_is_not_defaulted", func(t *testing.T) {
		snapshot := hygonSnapshot()
		replaced := strings.Replace(hygonLscpu, "Socket(s):                       1\n", "", 1)
		if replaced == hygonLscpu {
			t.Fatalf("fixture replacement failed")
		}
		snapshot["lscpu"] = replaced
		output, _ := runResources(t, snapshot)
		cpu := output.Static.CPU
		if cpu.Status != resourceStatusPartial || cpu.Reason != "missing_fields" || cpu.Data == nil {
			t.Fatalf("cpu = %+v", cpu)
		}
		if cpu.Data.Sockets != nil || cpu.Data.TotalCores != nil {
			t.Fatalf("missing socket count must not be defaulted: %+v", cpu.Data)
		}
		requireIntPointer(t, "logical_cpus", cpu.Data.LogicalCPUs, 64)
		requireIntPointer(t, "cores_per_socket", cpu.Data.CoresPerSocket, 32)
		requireIntPointer(t, "threads_per_core", cpu.Data.ThreadsPerCore, 2)
		if !reflect.DeepEqual(cpu.Data.MissingFields, []string{"sockets"}) {
			t.Fatalf("missing_fields = %v", cpu.Data.MissingFields)
		}
	})

	t.Run("architecture_conflict_is_explicit", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["uname"] = "Linux 5.10.0-synth.aarch64 aarch64"
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		platform := output.Static.Platform
		if platform.Status != resourceStatusPartial || platform.Reason != "architecture_conflict" || platform.Data == nil ||
			platform.Data.Architecture != "" || platform.Data.ArchitectureFamily != "" || platform.Data.Distribution == nil {
			t.Fatalf("platform = %+v data=%+v", platform, platform.Data)
		}
		cpu := output.Static.CPU
		if cpu.Status != resourceStatusPartial || cpu.Reason != "architecture_conflict" || cpu.Data == nil ||
			cpu.Data.Architecture != "" || cpu.Data.ArchitectureFamily != "" || cpu.Data.X86 != nil || cpu.Data.ARM64 != nil {
			t.Fatalf("cpu = %+v data=%+v", cpu, cpu.Data)
		}
		if output.Static.Memory.Status != resourceStatusOK || output.Dynamic.Listeners.Status != resourceStatusOK {
			t.Fatalf("architecture conflict must not break other sections")
		}
	})
}

func TestOSResourcesListenerProcessPermissionDegradesExplicitly(t *testing.T) {
	snapshot := hygonSnapshot()
	snapshot["ss"] = "tcp LISTEN 0 128 0.0.0.0:22 0.0.0.0:*\ntcp LISTEN 0 128 0.0.0.0:8080 0.0.0.0:*\n"
	output, _ := runResources(t, snapshot)
	if output.Status != resourceStatusPartial || output.Dynamic.Status != resourceStatusPartial {
		t.Fatalf("status overall=%s dynamic=%s", output.Status, output.Dynamic.Status)
	}
	listeners := output.Dynamic.Listeners
	if listeners.Status != resourceStatusPartial || listeners.Reason != "process_info_unavailable" || listeners.Data == nil {
		t.Fatalf("listeners section = %+v", listeners)
	}
	if listeners.Data.Total != 2 || listeners.Data.DistinctPorts != 2 || !reflect.DeepEqual(listeners.Data.Ports, []int{22, 8080}) {
		t.Fatalf("listeners data = %+v", listeners.Data)
	}
	processes := listeners.Data.Processes
	if processes.Status != resourceStatusUnknown || processes.Reason != "process_info_unavailable" || processes.Data != nil {
		t.Fatalf("processes section = %+v", processes)
	}
	if output.Static.Storage.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
		t.Fatalf("missing process info must not break other sections")
	}
	degradation, ok := degradationBySection(output, "dynamic.listeners")
	if !ok || degradation.Status != resourceStatusPartial || degradation.Reason != "process_info_unavailable" {
		t.Fatalf("listener degradation = %+v ok=%v", degradation, ok)
	}
}

func TestOSResourcesAllMissingReturnsStructuredUnknown(t *testing.T) {
	handler := NewResourcesHandler()
	result, err := handler.Handle(context.Background(), capapi.Request{Input: []byte(`{}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output, ok := result.Output.(ResourcesOutput)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if output.Status != resourceStatusUnknown || output.Static.Status != resourceStatusUnknown || output.Dynamic.Status != resourceStatusUnknown {
		t.Fatalf("status overall=%s static=%s dynamic=%s", output.Status, output.Static.Status, output.Dynamic.Status)
	}
	if len(output.Objects) != 1 || output.Objects[0].Status != resourceStatusUnknown {
		t.Fatalf("objects = %+v", output.Objects)
	}
	if len(output.Relations) != 0 || len(output.Evidence) != len(resourceSources) || len(output.Sources) != len(resourceSources) {
		t.Fatalf("unexpected relations/evidence shape")
	}
	for _, source := range output.Sources {
		if source.Status != resourceStatusUnknown || source.Reason != "missing_observation" || source.Bytes != 0 || !source.ReadOnly {
			t.Fatalf("source = %+v", source)
		}
	}
	if len(output.Degradations) != 10 {
		t.Fatalf("degradations = %d: %+v", len(output.Degradations), output.Degradations)
	}
	for _, degradation := range output.Degradations {
		if degradation.Status != resourceStatusUnknown {
			t.Fatalf("degradation = %+v", degradation)
		}
	}
	if output.Static.Memory.Data != nil || output.Static.CPU.Data != nil || output.Static.Platform.Data != nil ||
		output.Dynamic.Kernel.Data != nil || output.Dynamic.Services.Data != nil || output.Dynamic.Listeners.Data != nil {
		t.Fatalf("missing sources must not fabricate section data")
	}
	if output.Static.Storage.Data == nil || output.Static.Storage.Data.LSBLK.Status != resourceStatusUnknown ||
		output.Static.Storage.Data.LVM.Status != resourceStatusUnknown || output.Static.Storage.Data.DF.Status != resourceStatusUnknown {
		t.Fatalf("storage subsections must stay explicit unknown: %+v", output.Static.Storage.Data)
	}
	if output.Static.Network.Data == nil || output.Static.Network.Data.Interfaces.Status != resourceStatusUnknown ||
		output.Static.Network.Data.Routes.Status != resourceStatusUnknown {
		t.Fatalf("network subsections must stay explicit unknown: %+v", output.Static.Network.Data)
	}
	if output.Dynamic.Packages.Data == nil || output.Dynamic.Packages.Data.RPM.Status != resourceStatusUnknown ||
		output.Dynamic.Packages.Data.DPKG.Status != resourceStatusUnknown {
		t.Fatalf("package subsections must stay explicit unknown: %+v", output.Dynamic.Packages.Data)
	}
}

func TestOSResourcesUnknownObservationsIgnoredAndNotEchoed(t *testing.T) {
	snapshot := hygonSnapshot()
	snapshot["hostname"] = "TOPSECRET-HOSTNAME"
	snapshot["environment"] = "TOKEN=TOPSECRET-ENV"
	snapshot["serial"] = "TOPSECRET-SERIAL"
	snapshot["sudoers"] = "TOPSECRET-PRIVATE-FILE"
	output, _ := runResources(t, snapshot)
	if output.Status != resourceStatusOK {
		t.Fatalf("unknown keys must not degrade whitelisted sources: status=%s degradations=%+v", output.Status, output.Degradations)
	}
	if output.IgnoredObservations != 4 {
		t.Fatalf("ignored observations = %d", output.IgnoredObservations)
	}
	serialized := marshalResourcesOutput(t, output)
	requireNoSensitiveTokens(t, serialized, "TOPSECRET", "hostname", "environment", "serial", "sudoers")
	if len(output.Sources) != len(resourceSources) || len(output.Evidence) != len(resourceSources) {
		t.Fatalf("unknown keys must not add evidence")
	}
}

func TestOSResourcesAliasesAndDuplicateObservations(t *testing.T) {
	t.Run("aliases_are_accepted", func(t *testing.T) {
		snapshot := kunpengSnapshot()
		value := snapshot["os_release"]
		delete(snapshot, "os_release")
		snapshot["os-release"] = value
		ipValue := snapshot["ip"]
		delete(snapshot, "ip")
		snapshot["ip_addr"] = ipValue
		routeValue := snapshot["route"]
		delete(snapshot, "route")
		snapshot["routes"] = routeValue
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusOK {
			t.Fatalf("status = %s degradations=%+v", output.Status, output.Degradations)
		}
		if output.Static.Platform.Data == nil || output.Static.Platform.Data.Distribution == nil ||
			output.Static.Platform.Data.Distribution.ID != "bclinux" {
			t.Fatalf("platform = %+v", output.Static.Platform)
		}
		if output.Static.Network.Data.Interfaces.Status != resourceStatusOK || output.Static.Network.Data.Routes.Status != resourceStatusOK {
			t.Fatalf("network aliases were not applied: %+v", output.Static.Network.Data)
		}
	})

	t.Run("duplicate_aliases_malformed_source", func(t *testing.T) {
		snapshot := hygonSnapshot()
		snapshot["os-release"] = "ID=\"TOPSECRET-OSREL\""
		output, _ := runResources(t, snapshot)
		if output.Status != resourceStatusPartial {
			t.Fatalf("overall status = %s", output.Status)
		}
		platform := output.Static.Platform
		if platform.Status != resourceStatusPartial || platform.Data == nil || platform.Data.Distribution != nil ||
			platform.Data.Architecture != "x86_64" {
			t.Fatalf("platform = %+v data=%+v", platform, platform.Data)
		}
		source := sourceByKey(t, output, "os_release")
		if source.Status != resourceStatusMalformed || source.Reason != "duplicate_observation" {
			t.Fatalf("os_release source = %+v", source)
		}
		if output.Static.CPU.Status != resourceStatusOK || output.Dynamic.Services.Status != resourceStatusOK {
			t.Fatalf("duplicate os_release must not break other sections")
		}
		requireNoSensitiveTokens(t, marshalResourcesOutput(t, output), "TOPSECRET")
	})
}

type recordingRegistry struct {
	ids      []string
	handlers map[string]capapi.Handler
}

func (r *recordingRegistry) Register(capabilityID string, handler capapi.Handler) error {
	r.ids = append(r.ids, capabilityID)
	if r.handlers == nil {
		r.handlers = map[string]capapi.Handler{}
	}
	r.handlers[capabilityID] = handler
	return nil
}

func TestOSResourcesRegisterKeepsInventoryAndAddsResources(t *testing.T) {
	registry := &recordingRegistry{}
	if err := Register(capapi.Deps{Modules: dirResolver{dir: ".."}, Storage: &fakeStore{}}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 2 || registry.ids[0] != CapabilityInventory || registry.ids[1] != CapabilityResources {
		t.Fatalf("registered capabilities = %v", registry.ids)
	}
	if registry.handlers[CapabilityInventory] == nil || registry.handlers[CapabilityResources] == nil {
		t.Fatalf("missing handlers: %+v", registry.handlers)
	}
	if _, ok := registry.handlers[CapabilityResources].(*ResourcesHandler); !ok {
		t.Fatalf("resources handler type = %T", registry.handlers[CapabilityResources])
	}
	result, err := registry.handlers[CapabilityResources].Handle(context.Background(), capapi.Request{})
	if err != nil {
		t.Fatalf("resources Handle: %v", err)
	}
	output, ok := result.Output.(ResourcesOutput)
	if !ok || output.Status != resourceStatusUnknown {
		t.Fatalf("empty resources output = %#v (%T)", result.Output, result.Output)
	}
}
