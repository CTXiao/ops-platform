package backend

const syntheticObservedAt = "2026-01-02T03:04:05Z"
const syntheticTarget = "198.51.100.99"

type vendorFixture struct {
	name              string
	vendor            string
	dialect           string
	wantModel         string
	wantFamily        string
	wantSoftware      string
	wantPatch         string
	wantRole          string
	wantPatchSet      bool
	wantInterfaces    int
	wantAggregates    int
	wantChassis       int
	wantBoards        int
	wantVLANs         int
	wantRoutes        int
	wantNeighbors     int
	wantAlarmObjects  int
	wantResources     int
	wantPhysicalIface int
	wantLogicalIface  int
	observed          map[string]string
}

func testInput(fixture vendorFixture) Input {
	return Input{
		ProjectID:    "project-synthetic-0001",
		CredentialID: "cred-synthetic-0001",
		Target:       syntheticTarget,
		ObservedAt:   syntheticObservedAt,
		Source:       "synthetic",
		Observed:     fixture.observed,
	}
}

func snapshotOf(fixture vendorFixture) map[string]string {
	copied := make(map[string]string, len(fixture.observed))
	for key, value := range fixture.observed {
		copied[key] = value
	}
	return copied
}

func vendorFixtures() []vendorFixture {
	return []vendorFixture{huaweiFixture(), h3cFixture(), zteFixture(), ruijieFixture(), dptechFixture()}
}

func huaweiFixture() vendorFixture {
	return vendorFixture{
		name: "huawei", vendor: "huawei", dialect: "display",
		wantModel: "CE6865E-48S8CQ", wantFamily: "CloudEngine", wantSoftware: "8.220",
		wantPatch: "SPC800", wantPatchSet: true, wantRole: "unknown",
		wantInterfaces: 6, wantAggregates: 2, wantChassis: 1, wantBoards: 3,
		wantVLANs: 1, wantRoutes: 4, wantNeighbors: 2, wantAlarmObjects: 3, wantResources: 2,
		wantPhysicalIface: 3, wantLogicalIface: 3,
		observed: map[string]string{
			"display version":                  huaweiVersionOutput,
			"display device":                   huaweiDeviceOutput,
			"display interface brief":          huaweiInterfaceOutput,
			"display eth-trunk":                huaweiAggregateOutput,
			"display lldp neighbor brief":      huaweiLLDPOutput,
			"display ip routing-table summary": huaweiRouteOutput,
			"display alarm active":             huaweiAlarmOutput,
			"display cpu-usage":                huaweiCPUOutput,
			"display memory-usage":             huaweiMemoryOutput,
		},
	}
}

func h3cFixture() vendorFixture {
	return vendorFixture{
		name: "h3c", vendor: "h3c", dialect: "display",
		wantModel: "S6850-56HF-G", wantFamily: "unknown", wantSoftware: "7.1.070",
		wantPatch: "8307P57", wantPatchSet: true, wantRole: "unknown",
		wantInterfaces: 3, wantAggregates: 1, wantChassis: 1, wantBoards: 2,
		wantVLANs: 0, wantRoutes: 4, wantNeighbors: 2, wantAlarmObjects: 2, wantResources: 2,
		wantPhysicalIface: 2, wantLogicalIface: 1,
		observed: map[string]string{
			"display version":                        h3cVersionOutput,
			"display device":                         h3cDeviceOutput,
			"display interface brief":                h3cInterfaceOutput,
			"display link-aggregation summary":       h3cAggregateOutput,
			"display lldp neighbor-information list": h3cLLDPOutput,
			"display ip routing-table statistics":    h3cRouteOutput,
			"display alarm":                          h3cAlarmOutput,
			"display cpu-usage":                      h3cCPUOutput,
			"display memory":                         h3cMemoryOutput,
		},
	}
}

func zteFixture() vendorFixture {
	return vendorFixture{
		name: "zte", vendor: "zte", dialect: "show",
		wantModel: "ZXR10 5952D(V2)", wantFamily: "unknown", wantSoftware: "V3.07.03.03B8",
		wantPatchSet: false, wantRole: "unknown",
		wantInterfaces: 3, wantAggregates: 1, wantChassis: 1, wantBoards: 3,
		wantVLANs: 0, wantRoutes: 4, wantNeighbors: 2, wantAlarmObjects: 2, wantResources: 2,
		wantPhysicalIface: 2, wantLogicalIface: 1,
		observed: map[string]string{
			"show version":                  zteVersionOutput,
			"show system":                   zteDeviceOutput,
			"show slot":                     zteBoardOutput,
			"show interface brief":          zteInterfaceOutput,
			"show link-aggregation summary": zteAggregateOutput,
			"show lldp neighbors":           zteLLDPOutput,
			"show ip route summary":         zteRouteOutput,
			"show alarm":                    zteAlarmOutput,
			"show cpu":                      zteCPUOutput,
			"show memory":                   zteMemoryOutput,
		},
	}
}

func ruijieFixture() vendorFixture {
	return vendorFixture{
		name: "ruijie", vendor: "ruijie", dialect: "show",
		wantModel: "N18010-X", wantFamily: "unknown", wantSoftware: "11.3(1)B6P98S16",
		wantPatchSet: false, wantRole: "switch",
		wantInterfaces: 3, wantAggregates: 1, wantChassis: 1, wantBoards: 3,
		wantVLANs: 0, wantRoutes: 4, wantNeighbors: 2, wantAlarmObjects: 3, wantResources: 2,
		wantPhysicalIface: 2, wantLogicalIface: 1,
		observed: map[string]string{
			"show version":               ruijieVersionOutput,
			"show module":                ruijieModuleOutput,
			"show interfaces status":     ruijieInterfaceOutput,
			"show aggregatePort summary": ruijieAggregateOutput,
			"show lldp neighbors":        ruijieLLDPOutput,
			"show ip route summary":      ruijieRouteOutput,
			"show alarm":                 ruijieAlarmOutput,
			"show cpu":                   ruijieCPUOutput,
			"show memory":                ruijieMemoryOutput,
		},
	}
}

func dptechFixture() vendorFixture {
	return vendorFixture{
		name: "dptech", vendor: "dptech", dialect: "show",
		wantModel: "FW1000-TS-GC", wantFamily: "FW1000", wantSoftware: "H10C7.1.35R11",
		wantPatch: "B311C", wantPatchSet: true, wantRole: "firewall",
		wantInterfaces: 3, wantAggregates: 1, wantChassis: 1, wantBoards: 2,
		wantVLANs: 0, wantRoutes: 4, wantNeighbors: 2, wantAlarmObjects: 2, wantResources: 2,
		wantPhysicalIface: 2, wantLogicalIface: 1,
		observed: map[string]string{
			"show version":                  dptechVersionOutput,
			"show system":                   dptechDeviceOutput,
			"show module":                   dptechModuleOutput,
			"show interface brief":          dptechInterfaceOutput,
			"show link-aggregation summary": dptechAggregateOutput,
			"show lldp neighbor brief":      dptechLLDPOutput,
			"show ip route summary":         dptechRouteOutput,
			"show alarm":                    dptechAlarmOutput,
			"show cpu":                      dptechCPUOutput,
			"show memory":                   dptechMemoryOutput,
		},
	}
}

const huaweiVersionOutput = `Huawei Versatile Routing Platform Software
VRP (R) software, Version 8.220 (CE6865E V200R005C10SPC800)
Copyright (C) 2012-2026 Huawei Technologies Co., Ltd.
Product Family: CloudEngine
HUAWEI CE6865E-48S8CQ Routing Switch uptime is 3 weeks, 2 days, 4 hours
Sysname: SYNTH-HOST-ALPHA
Management IP: 192.0.2.10
Serial Number: SYNTH-SERIAL-HUAWEI-0001
Patch Version: SPC800
`

const huaweiDeviceOutput = `Chassis 0: Present
Slot  Sub  Type                    Online    Power    Register    Status    Role
0     -    CE6865E-48S8CQ         Present   PowerOn  Registered  Normal    Master
1     -    CE6865E-48S8CQ         Present   PowerOn  Registered  Normal    Standby
2     -    CE6865E-48S8CQ         Absent    PowerOff Unregistered  -         -
`

const huaweiInterfaceOutput = `Interface                   PHY   Protocol InUti OutUti   inErrors  outErrors
GigabitEthernet0/0/1        up    up       1%     2%           0          0
GigabitEthernet0/0/2        down  down     0%     0%           0          0
10GE1/0/1                   up    up       5%     6%           0          0
Eth-Trunk1                  up    up       3%     4%           0          0
LoopBack0                   up    up       0%     0%           0          0
MEth0/0/0                   up    up       0%     0%           0          0
Vlanif100                   up    up       0%     0%           0          0
`

const huaweiAggregateOutput = `Eth-Trunk1's state information is:
WorkingMode: STATIC
Member     PortType   Status
GigabitEthernet0/0/1  1GE  Selected
GigabitEthernet0/0/2  1GE  Selected
Eth-Trunk2's state information is:
WorkingMode: LACP
Member     PortType   Status
`

const huaweiLLDPOutput = `Local Interface    Exptime(s)  Neighbor Interface    Neighbor Device
GE0/0/1            120         GE0/0/9               SYNTH-NEIGHBOR-A
GigabitEthernet0/0/2 118       10GE0/0/3             SYNTH-NEIGHBOR-B
`

const huaweiRouteOutput = `Routing Table Summary
Destinations : 12
Routes : 15
Protocol     Routes
Direct       4
Static       2
OSPF         6
BGP          3
`

const huaweiAlarmOutput = `Alarm ID   Severity   Description
1          Critical   SYNTH-ALARM-link-down host SYNTH-HOST-ALPHA ip 192.0.2.10
2          Major      SYNTH-ALARM-fan-fault
3          Minor      SYNTH-ALARM-temperature
4          Major      SYNTH-ALARM-power
`

const huaweiCPUOutput = `CPU Usage Stat. Cycle: 10 (Second)
CPU Usage            : 12% Max: 80%
`

const huaweiMemoryOutput = `Memory utilization statistics at 2026-01-02 03:04:05
System Total Memory Is: 4096 MB
Total Memory Used Is: 1024 MB
Memory Using Percentage Is: 25%
`

const h3cVersionOutput = `H3C Comware Software, Version 7.1.070, Release 8307P57
Copyright (c) 2004-2026 New H3C Technologies Co., Ltd.
H3C S6850-56HF-G Routing Switch uptime is 0 weeks, 1 day, 2 hours
Sysname: SYNTH-HOST-BRAVO
Management IP: 192.0.2.11
Serial Number: SYNTH-SERIAL-H3C-0001
`

const h3cDeviceOutput = `Chassis 1: Present
Slot  Sub  Type                    Online    Power    Register    Status    Role
1     -    S6850-56HF-G            Present   PowerOn  Registered  Normal    Master
2     -    S6850-56HF-G            Present   PowerOn  Registered  Normal    Standby
`

const h3cInterfaceOutput = `Interface            Link Protocol Primary IP      Description
GE1/0/1              UP   UP       192.0.2.11      SYNTH-uplink 198.51.100.23
GE1/0/2              DOWN DOWN     192.0.2.12      SYNTH-spare
Bridge-Aggregation1  UP   UP
LoopBack0            UP   UP
`

const h3cAggregateOutput = `Aggregation Interface   Type     Member Ports
Bridge-Aggregation1     Static   GE1/0/1, GE1/0/2
`

const h3cLLDPOutput = `System Name        Local Interface  Chassis ID      Port ID
SYNTH-NEIGHBOR-A   GE1/0/1          0200-0000-0001  GE1/0/9
SYNTH-NEIGHBOR-B   GE1/0/2          0200-0000-0002  GE1/0/10
`

const h3cRouteOutput = `Protocol   Routes   Active
DIRECT     4        4
STATIC     2        2
OSPF       8        8
BGP        5        4
`

const h3cAlarmOutput = `Alarm ID   Level      Description
1          Critical   SYNTH-ALARM-link-down
2          Major      SYNTH-ALARM-fan-fault
`

const h3cCPUOutput = `CPU usage in the most recent 5-second interval: 9%
`

const h3cMemoryOutput = `Memory statistics:
Total memory: 2048 MB, used: 512 MB, free: 1536 MB
Memory utilization: 25%
`

const zteVersionOutput = `ZXR10 5952D(V2) Software, Version V3.07.03.03B8
Copyright (c) 2012-2026 ZTE Corporation
ZXR10 5952D(V2) Routing Switch uptime is 12 days, 4 hours
Sysname: SYNTH-HOST-CHARLIE
Management IP: 192.0.2.12
Serial Number: SYNTH-SERIAL-ZTE-0001
`

const zteDeviceOutput = `System Description: ZXR10 5952D(V2) Routing Switch
Shelf 0: Present
Uptime: 12 days
`

const zteBoardOutput = `Slot  Type                 Status
0     SFM-5952D           Present
1     LIC-48GE             Present
2     PWR-AC               Present
`

const zteInterfaceOutput = `Interface            Status   Protocol   Speed    Duplex
gei-0/1/0/1          up       up         1000M    full
gei-0/1/0/2          down     down       1000M    full
smartgroup1          up       up         1000M    full
loopback1            up       up         --       --
`

const zteAggregateOutput = `Smartgroup   Mode    Members
smartgroup1  static  gei-0/1/0/1, gei-0/1/0/2
`

const zteLLDPOutput = `Local Interface    Neighbor Interface    Neighbor Device
gei-0/1/0/1        gei-0/2/0/1           SYNTH-NEIGHBOR-A
gei-0/1/0/2        gei-0/2/0/2           SYNTH-NEIGHBOR-B
`

const zteRouteOutput = `Routing table summary:
Direct: 4 routes
Static: 2 routes
OSPF: 6 routes
BGP: 3 routes
`

const zteAlarmOutput = `Seq  Severity  Description
1    Major     SYNTH-ALARM-fan-fault at 192.0.2.12
2    Minor     SYNTH-ALARM-temperature
`

const zteCPUOutput = `CPU utilization: 17%
`

const zteMemoryOutput = `Memory utilization: 41%
`

const ruijieVersionOutput = `System description      : Ruijie N18010-X Routing Switch
System start time       : 2026-01-01 00:00:00
System uptime           : 5 days, 3 hours
System hardware version : 1.00
System software version : RGOS 11.3(1)B6P98S16
Device role             : switch
Sysname: SYNTH-HOST-DELTA
Management IP: 192.0.2.13
Serial Number: SYNTH-SERIAL-RUIJIE-0001
`

const ruijieModuleOutput = `Slot  Module-Type                 SN                     MAC                Status
0     N18010-X Chassis            SYNTH-SN-RUIJIE-0001   02:00:00:00:00:11  OK
1     M18000-X Supervisor         SYNTH-SN-RUIJIE-0002   02:00:00:00:00:12  OK
2     M18000-X Line Card          SYNTH-SN-RUIJIE-0003   02:00:00:00:00:13  OK
3     M18000-X Line Card          SYNTH-SN-RUIJIE-0004   02:00:00:00:00:14  Faulty
`

const ruijieInterfaceOutput = `Interface                  Status    Protocol   Media
GigabitEthernet 0/1        up        up         Fiber
GigabitEthernet 0/2        down      down       Fiber
AggregatePort 1            up        up         Fiber
Loopback 0                 up        up         --
`

const ruijieAggregateOutput = `AggregatePort   Mode      Members
AggregatePort 1 static    GigabitEthernet 0/1, GigabitEthernet 0/2
`

const ruijieLLDPOutput = `Neighbor Device       Local Port              Neighbor Port       TTL
SYNTH-NEIGHBOR-A      GigabitEthernet0/1      GigabitEthernet0/9  120
SYNTH-NEIGHBOR-B      GigabitEthernet0/2      GigabitEthernet0/10 120
`

const ruijieRouteOutput = `Routing Table Summary
Direct routes: 4
Static routes: 2
OSPF routes: 8
BGP routes: 5
`

const ruijieAlarmOutput = `AlarmID  Severity  Description
1        Minor     SYNTH-ALARM-temperature
2        Warning   SYNTH-ALARM-optical
3        Major     SYNTH-ALARM-fan-fault
`

const ruijieCPUOutput = `CPU utilization for five seconds: 22%
`

const ruijieMemoryOutput = `Memory utilization: 35%
`

const dptechVersionOutput = `DPtech FW1000-TS-GC Firewall
Product Family: FW1000
Software Version: H10C7.1.35R11
Patch Version: B311C
Device Role: firewall
Copyright (c) 2010-2026 DPtech Corporation
Sysname: SYNTH-HOST-ECHO
Management IP: 192.0.2.14
Serial Number: SYNTH-SERIAL-DPTECH-0001
`

const dptechDeviceOutput = `System Information
Chassis 0: Present
Uptime: 3 days
`

const dptechModuleOutput = `Slot  Board-Type               Status
0     FW1000-TS-GC Main Board   Present
1     FW1000-TS-GC Interface     Present
`

const dptechInterfaceOutput = `Interface            Status   Protocol   Speed
GE0/0/1              up       up         1000M
GE0/0/2              down     down       1000M
AE1                  up       up         2000M
LoopBack0            up       up         --
`

const dptechAggregateOutput = `AE      Mode      Members
AE1     static    GE0/0/1,GE0/0/2
`

const dptechLLDPOutput = `Local Interface    Neighbor Device    Neighbor Interface
GE0/0/1            SYNTH-NEIGHBOR-A   GE0/0/5
GE0/0/2            SYNTH-NEIGHBOR-B   GE0/0/6
`

const dptechRouteOutput = `Protocol    Total    Active
direct      4        4
static      2        2
ospf        8        8
bgp         5        4
`

const dptechAlarmOutput = `ID   Level     Description
1    Warning   SYNTH-ALARM-session-high host SYNTH-HOST-ECHO
2    Critical  SYNTH-ALARM-link-down
`

const dptechCPUOutput = `CPU Usage: 18%
`

const dptechMemoryOutput = `Memory Usage: 46%
`
