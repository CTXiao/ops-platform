package backend

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestStorageRegisterRegistersReadOnlyInventoryCapability(t *testing.T) {
	registry := &captureStorageRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if !reflect.DeepEqual(registry.ids, []string{CapabilityInventory}) {
		t.Fatalf("registered ids = %v, want [%s]", registry.ids, CapabilityInventory)
	}
	if registry.handlers[CapabilityInventory] == nil {
		t.Fatalf("handler for %s not registered", CapabilityInventory)
	}
}

func TestStorageRegisteredDefaultDegradesToUnsupported(t *testing.T) {
	registry := &captureStorageRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	result, err := registry.handlers[CapabilityInventory].Handle(context.Background(), capapi.Request{Input: input})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Status != StatusUnsupported {
		t.Fatalf("status = %q, want unsupported", inventory.Status)
	}
	if len(inventory.Objects) != 0 || len(inventory.Relations) != 0 {
		t.Fatalf("default unsupported runner must not fabricate objects: %+v", inventory.Objects)
	}
	for _, query := range inventory.Queries {
		if query.Status != StatusUnsupported || query.Reason != "live_adapter_not_sampled" {
			t.Fatalf("query %s = %s/%s, want unsupported/live_adapter_not_sampled", query.Query, query.Status, query.Reason)
		}
	}
}

func TestStorageInventorySuccessNormalizesAllComponents(t *testing.T) {
	runner := newSuccessStorageRunner()
	handler := NewInventoryHandler(runner)
	handler.Now = storageFixedNow
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	var progress []int
	var messages []string
	result, err := handler.Handle(context.Background(), capapi.Request{
		Input: input,
		Progress: func(percent int, message string) {
			progress = append(progress, percent)
			messages = append(messages, message)
		},
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if !reflect.DeepEqual(runner.calls, ReadOnlyQueries()) {
		t.Fatalf("runner calls = %v, want whitelist %v", runner.calls, ReadOnlyQueries())
	}
	for _, call := range runner.calls {
		if !IsReadOnlyQuery(call) {
			t.Fatalf("runner called non-whitelisted query %q", call)
		}
	}
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; queries=%+v", inventory.Status, inventory.Queries)
	}
	if inventory.Capability != CapabilityInventory {
		t.Fatalf("capability = %q", inventory.Capability)
	}
	if inventory.Summary.Objects != 13 || len(inventory.Objects) != 13 {
		t.Fatalf("objects = %d (summary %d), want 13", len(inventory.Objects), inventory.Summary.Objects)
	}
	if inventory.Summary.Relations != 7 || len(inventory.Relations) != 7 {
		t.Fatalf("relations = %d (summary %d), want 7", len(inventory.Relations), inventory.Summary.Relations)
	}
	if len(inventory.Evidence) != 6 || inventory.Summary.QueriesOK != 6 || inventory.Summary.QueriesDegraded != 0 {
		t.Fatalf("evidence/queries = %d/%d/%d", len(inventory.Evidence), inventory.Summary.QueriesOK, inventory.Summary.QueriesDegraded)
	}
	for _, evidence := range inventory.Evidence {
		if !strings.HasPrefix(evidence.Digest, "sha256:") {
			t.Fatalf("evidence %s missing digest", evidence.ID)
		}
	}
	if len(progress) == 0 || progress[len(progress)-1] != 100 {
		t.Fatalf("progress = %v, want final 100", progress)
	}
	for index := 1; index < len(progress); index++ {
		if progress[index] < progress[index-1] {
			t.Fatalf("progress not monotonic: %v", progress)
		}
	}
	if !strings.Contains(result.Summary, "status=ok objects=13 relations=7 evidence=6") {
		t.Fatalf("summary = %q", result.Summary)
	}
	assertNoCanaries(t, inventoryJSON(t, inventory), storageCanaries)
	assertNoCanaries(t, result.Summary, storageCanaries)
	assertNoCanaries(t, strings.Join(messages, "|"), storageCanaries)

	clusters := objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)
	if len(clusters) != 1 {
		t.Fatalf("clusters = %d", len(clusters))
	}
	cluster := clusters[0]
	clusterStatic, ok := cluster.Static.(ClusterStatic)
	if !ok || clusterStatic.Component != "gluster" || clusterStatic.PlatformVersion != "10.1" || clusterStatic.ReleaseVersion != "glusterfs-10.1-synth" {
		t.Fatalf("cluster static = %#v", cluster.Static)
	}
	clusterDynamic, ok := cluster.Dynamic.(ClusterDynamic)
	if !ok || clusterDynamic.Quorum != "quorate" || clusterDynamic.Health != "healthy" {
		t.Fatalf("cluster dynamic = %#v", cluster.Dynamic)
	}
	if clusterDynamic.Peers == nil || *clusterDynamic.Peers != (PeerSummary{Total: 2, Connected: 2}) {
		t.Fatalf("cluster peers = %#v", clusterDynamic.Peers)
	}

	peers := objectsOfType(inventory.Objects, ObjectTypeGlusterPeer)
	if len(peers) != 2 {
		t.Fatalf("peers = %d", len(peers))
	}
	for _, peer := range peers {
		if dynamic, ok := peer.Dynamic.(PeerDynamic); !ok || dynamic.State != "connected" {
			t.Fatalf("peer dynamic = %#v", peer.Dynamic)
		}
		if static, ok := peer.Static.(PeerStatic); !ok || static.Component != "gluster" {
			t.Fatalf("peer static = %#v", peer.Static)
		}
	}

	volumes := objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)
	if len(volumes) != 1 {
		t.Fatalf("volumes = %d", len(volumes))
	}
	volume := volumes[0]
	volumeStatic, ok := volume.Static.(VolumeStatic)
	if !ok || volumeStatic.VolumeType != "replicate" || volumeStatic.ReplicaCount == nil || *volumeStatic.ReplicaCount != 2 {
		t.Fatalf("volume static = %#v", volume.Static)
	}
	if volumeStatic.BrickCount == nil || *volumeStatic.BrickCount != 2 || volumeStatic.Component != "gluster" {
		t.Fatalf("volume static = %#v", volume.Static)
	}
	volumeDynamic, ok := volume.Dynamic.(VolumeDynamic)
	if !ok || volumeDynamic.State != "started" || volumeDynamic.Health != "healthy" {
		t.Fatalf("volume dynamic = %#v", volume.Dynamic)
	}
	if volumeDynamic.Bricks == nil || *volumeDynamic.Bricks != (BrickSummary{Total: 2, Up: 2}) {
		t.Fatalf("volume bricks = %#v", volumeDynamic.Bricks)
	}
	bricks := objectsOfType(inventory.Objects, ObjectTypeGlusterBrick)
	if len(bricks) != 2 {
		t.Fatalf("bricks = %d", len(bricks))
	}
	for _, brick := range bricks {
		if dynamic, ok := brick.Dynamic.(BrickDynamic); !ok || dynamic.State != "up" {
			t.Fatalf("brick dynamic = %#v", brick.Dynamic)
		}
	}

	exports := objectsOfType(inventory.Objects, ObjectTypeGaneshaExport)
	if len(exports) != 2 {
		t.Fatalf("exports = %d", len(exports))
	}
	mixedFound, disabledFound := false, false
	for _, export := range exports {
		static, ok := export.Static.(ExportStatic)
		if !ok || static.Component != "ganesha" {
			t.Fatalf("export static = %#v", export.Static)
		}
		dynamic, ok := export.Dynamic.(ShareDynamic)
		if !ok || !dynamic.Present {
			t.Fatalf("export dynamic = %#v", export.Dynamic)
		}
		if static.AccessMode == "mixed" && reflect.DeepEqual(static.Protocols, []string{"nfsv3", "nfsv4"}) {
			mixedFound = true
		}
		if static.AccessMode == "read_only" && dynamic.State == "disabled" && reflect.DeepEqual(static.Protocols, []string{"nfsv3"}) {
			disabledFound = true
		}
	}
	if !mixedFound || !disabledFound {
		t.Fatalf("exports not normalized: %+v", exports)
	}

	shares := objectsOfType(inventory.Objects, ObjectTypeSambaShare)
	if len(shares) != 2 {
		t.Fatalf("shares = %d", len(shares))
	}
	filesystemFound, printFound := false, false
	for _, share := range shares {
		static, ok := share.Static.(SambaShareStatic)
		if !ok || static.Component != "samba" {
			t.Fatalf("share static = %#v", share.Static)
		}
		if static.ShareKind == "filesystem" && static.Protocol == "smb" && static.AccessMode == "read_write" {
			filesystemFound = true
		}
		if static.ShareKind == "print" && static.Protocol == "smb" && static.AccessMode == "read_only" {
			printFound = true
		}
	}
	if !filesystemFound || !printFound {
		t.Fatalf("shares not normalized: %+v", shares)
	}

	ctdbClusters := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)
	if len(ctdbClusters) != 1 {
		t.Fatalf("ctdb clusters = %d", len(ctdbClusters))
	}
	ctdbDynamic, ok := ctdbClusters[0].Dynamic.(CTDBClusterDynamic)
	if !ok || ctdbDynamic.Quorum != "quorate" || ctdbDynamic.Health != "healthy" {
		t.Fatalf("ctdb cluster dynamic = %#v", ctdbClusters[0].Dynamic)
	}
	if ctdbDynamic.Nodes == nil || *ctdbDynamic.Nodes != (CTDBNodeSummary{Total: 2, OK: 2}) {
		t.Fatalf("ctdb nodes summary = %#v", ctdbDynamic.Nodes)
	}
	ctdbNodes := objectsOfType(inventory.Objects, ObjectTypeCTDBNode)
	if len(ctdbNodes) != 2 {
		t.Fatalf("ctdb nodes = %d", len(ctdbNodes))
	}
	roles := map[string]bool{}
	for _, node := range ctdbNodes {
		dynamic, ok := node.Dynamic.(CTDBNodeDynamic)
		if !ok || dynamic.State != "ok" {
			t.Fatalf("ctdb node dynamic = %#v", node.Dynamic)
		}
		roles[dynamic.Role] = true
	}
	if !roles["leader"] || !roles["follower"] {
		t.Fatalf("ctdb roles = %v", roles)
	}
}

func TestStorageInventoryDegradesExplicitly(t *testing.T) {
	type testCase struct {
		name        string
		mutate      func(*fakeStorageRunner)
		wantStatus  string
		wantQueries map[string][2]string
		check       func(t *testing.T, inventory Inventory)
	}
	cases := []testCase{
		{
			name: "all queries forbidden yields forbidden and no objects",
			mutate: func(r *fakeStorageRunner) {
				for _, query := range ReadOnlyQueries() {
					r.results[query] = Observation{Query: query, Status: StatusForbidden, Reason: "permission_denied"}
				}
			},
			wantStatus: StatusForbidden,
			check: func(t *testing.T, inventory Inventory) {
				if len(inventory.Objects) != 0 || len(inventory.Relations) != 0 {
					t.Fatalf("forbidden inventory fabricated objects: %+v", inventory.Objects)
				}
				for _, query := range inventory.Queries {
					if query.Status != StatusForbidden || query.Reason != "permission_denied" {
						t.Fatalf("query %s = %s/%s", query.Query, query.Status, query.Reason)
					}
				}
			},
		},
		{
			name: "peer offline degrades cluster health but keeps explicit peer state",
			mutate: func(r *fakeStorageRunner) {
				payload := strings.Replace(storagePeerPayload(), `"uuid": "synth-peer-uuid-b", "state": "connected"`, `"uuid": "synth-peer-uuid-b", "state": "disconnected"`, 1)
				r.results[QueryGlusterPeerList] = okStorageObs(QueryGlusterPeerList, payload)
			},
			wantStatus:  StatusOK,
			wantQueries: map[string][2]string{QueryGlusterPeerList: {StatusOK, ""}},
			check: func(t *testing.T, inventory Inventory) {
				cluster := objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)[0]
				dynamic := cluster.Dynamic.(ClusterDynamic)
				if dynamic.Quorum != "quorate" || dynamic.Health != "degraded" {
					t.Fatalf("cluster dynamic = %#v", dynamic)
				}
				if dynamic.Peers == nil || *dynamic.Peers != (PeerSummary{Total: 2, Connected: 1, Disconnected: 1}) {
					t.Fatalf("peer summary = %#v", dynamic.Peers)
				}
				disconnected := 0
				for _, peer := range objectsOfType(inventory.Objects, ObjectTypeGlusterPeer) {
					if dynamic, ok := peer.Dynamic.(PeerDynamic); ok && dynamic.State == "disconnected" {
						disconnected++
					}
				}
				if disconnected != 1 {
					t.Fatalf("disconnected peers = %d", disconnected)
				}
			},
		},
		{
			name: "quorum lost degrades cluster and never reports healthy",
			mutate: func(r *fakeStorageRunner) {
				payload := strings.Replace(storagePeerPayload(), `"quorum": "quorate"`, `"quorum": "lost"`, 1)
				r.results[QueryGlusterPeerList] = okStorageObs(QueryGlusterPeerList, payload)
			},
			wantStatus: StatusOK,
			check: func(t *testing.T, inventory Inventory) {
				dynamic := objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)[0].Dynamic.(ClusterDynamic)
				if dynamic.Quorum != "not_quorate" || dynamic.Health != "degraded" {
					t.Fatalf("cluster dynamic = %#v", dynamic)
				}
			},
		},
		{
			name: "peer status forbidden keeps volumes without inventing cluster relation",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryGlusterPeerList] = Observation{Query: QueryGlusterPeerList, Status: StatusForbidden, Reason: "permission_denied"}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGlusterPeerList: {StatusForbidden, "permission_denied"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)) != 0 {
					t.Fatalf("cluster must not be guessed when peer status is forbidden")
				}
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)) != 1 {
					t.Fatalf("volumes should still normalize from observed volume list")
				}
				if len(inventory.Relations) != 4 {
					t.Fatalf("relations = %d, want 4 without cluster-volume relation", len(inventory.Relations))
				}
			},
		},
		{
			name: "peer runner deadline maps to unavailable timeout and partial",
			mutate: func(r *fakeStorageRunner) {
				r.errs = map[string]error{QueryGlusterPeerList: context.DeadlineExceeded}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGlusterPeerList: {StatusUnavailable, "timeout"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)) != 0 {
					t.Fatalf("cluster must not be fabricated after timeout")
				}
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)) != 1 {
					t.Fatalf("volume list should still normalize")
				}
			},
		},
		{
			name: "ctdb status forbidden uses nodestatus but leaves role quorum health unknown",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryCTDBStatus] = Observation{Query: QueryCTDBStatus, Status: StatusForbidden, Reason: "permission_denied"}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryCTDBStatus: {StatusForbidden, "permission_denied"}, QueryCTDBNodestatus: {StatusOK, ""}},
			check: func(t *testing.T, inventory Inventory) {
				clusters := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)
				if len(clusters) != 1 {
					t.Fatalf("ctdb cluster from nodestatus = %d", len(clusters))
				}
				static := clusters[0].Static.(CTDBClusterStatic)
				if static.PlatformVersion != "unknown" || static.ReleaseVersion != "unknown" {
					t.Fatalf("ctdb static = %#v", static)
				}
				dynamic := clusters[0].Dynamic.(CTDBClusterDynamic)
				if dynamic.Quorum != "unknown" || dynamic.Health != "unknown" {
					t.Fatalf("ctdb dynamic must stay unknown without status: %#v", dynamic)
				}
				for _, node := range objectsOfType(inventory.Objects, ObjectTypeCTDBNode) {
					if dynamic, ok := node.Dynamic.(CTDBNodeDynamic); !ok || dynamic.Role != "unknown" || dynamic.State != "ok" {
						t.Fatalf("ctdb node dynamic = %#v", node.Dynamic)
					}
				}
			},
		},
		{
			name: "ctdb quorum lost degrades ctdb cluster",
			mutate: func(r *fakeStorageRunner) {
				payload := strings.Replace(storageCTDBStatusPayload(), `"quorate": true`, `"quorate": false`, 1)
				r.results[QueryCTDBStatus] = okStorageObs(QueryCTDBStatus, payload)
			},
			wantStatus: StatusOK,
			check: func(t *testing.T, inventory Inventory) {
				dynamic := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)[0].Dynamic.(CTDBClusterDynamic)
				if dynamic.Quorum != "not_quorate" || dynamic.Health != "degraded" {
					t.Fatalf("ctdb dynamic = %#v", dynamic)
				}
			},
		},
		{
			name: "ctdb unhealthy node degrades ctdb cluster",
			mutate: func(r *fakeStorageRunner) {
				statusPayload := strings.Replace(storageCTDBStatusPayload(), `"uuid": "synth-ctdb-node-b", "pnn": 1, "role": "follower", "state": "ok"`, `"uuid": "synth-ctdb-node-b", "pnn": 1, "role": "follower", "state": "unhealthy"`, 1)
				nodePayload := strings.Replace(storageCTDBNodestatusPayload(), `{"pnn": 1, "state": "ok"}`, `{"pnn": 1, "state": "unhealthy"}`, 1)
				r.results[QueryCTDBStatus] = okStorageObs(QueryCTDBStatus, statusPayload)
				r.results[QueryCTDBNodestatus] = okStorageObs(QueryCTDBNodestatus, nodePayload)
			},
			wantStatus: StatusOK,
			check: func(t *testing.T, inventory Inventory) {
				dynamic := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)[0].Dynamic.(CTDBClusterDynamic)
				if dynamic.Health != "degraded" || dynamic.Nodes == nil || *dynamic.Nodes != (CTDBNodeSummary{Total: 2, OK: 1, Unhealthy: 1}) {
					t.Fatalf("ctdb dynamic = %#v", dynamic)
				}
				unhealthy := 0
				for _, node := range objectsOfType(inventory.Objects, ObjectTypeCTDBNode) {
					if d, ok := node.Dynamic.(CTDBNodeDynamic); ok && d.State == "unhealthy" {
						unhealthy++
					}
				}
				if unhealthy != 1 {
					t.Fatalf("unhealthy nodes = %d", unhealthy)
				}
			},
		},
		{
			name: "ganesha forbidden yields partial with other objects preserved",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryGaneshaExportList] = Observation{Query: QueryGaneshaExportList, Status: StatusForbidden, Reason: "permission_denied"}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGaneshaExportList: {StatusForbidden, "permission_denied"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeGaneshaExport)) != 0 {
					t.Fatalf("forbidden ganesha must not fabricate exports")
				}
				if len(inventory.Objects) != 11 || len(inventory.Relations) != 7 {
					t.Fatalf("objects/relations = %d/%d, want 11/7", len(inventory.Objects), len(inventory.Relations))
				}
			},
		},
		{
			name: "samba deadline yields unavailable timeout and partial",
			mutate: func(r *fakeStorageRunner) {
				r.errs = map[string]error{QuerySambaShareList: context.DeadlineExceeded}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QuerySambaShareList: {StatusUnavailable, "timeout"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeSambaShare)) != 0 {
					t.Fatalf("timeout samba must not fabricate shares")
				}
			},
		},
		{
			name: "malformed volume payload degrades to unknown without volume objects",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryGlusterVolumeList] = okStorageObs(QueryGlusterVolumeList, `{"volumes":`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGlusterVolumeList: {StatusUnknown, "malformed_payload"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)) != 0 || len(objectsOfType(inventory.Objects, ObjectTypeGlusterBrick)) != 0 {
					t.Fatalf("malformed payload must not fabricate volume/brick objects")
				}
				if len(inventory.Objects) != 10 || len(inventory.Relations) != 4 {
					t.Fatalf("objects/relations = %d/%d, want 10/4", len(inventory.Objects), len(inventory.Relations))
				}
			},
		},
		{
			name: "missing peer fields leave cluster unknown and skip peers without identity",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryGlusterPeerList] = okStorageObs(QueryGlusterPeerList, `{"cluster_id": "synth-cluster-x", "peers": [{"state": "connected"}]}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGlusterPeerList: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				clusters := objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)
				if len(clusters) != 1 {
					t.Fatalf("cluster objects = %d", len(clusters))
				}
				static := clusters[0].Static.(ClusterStatic)
				if static.PlatformVersion != "unknown" || static.ReleaseVersion != "unknown" {
					t.Fatalf("cluster static = %#v", static)
				}
				dynamic := clusters[0].Dynamic.(ClusterDynamic)
				if dynamic.Quorum != "unknown" || dynamic.Health != "unknown" {
					t.Fatalf("cluster dynamic = %#v", dynamic)
				}
				if dynamic.Peers == nil || *dynamic.Peers != (PeerSummary{Total: 1, Unknown: 1}) {
					t.Fatalf("peer summary = %#v", dynamic.Peers)
				}
				if len(objectsOfType(inventory.Objects, ObjectTypeGlusterPeer)) != 0 {
					t.Fatalf("peer without uuid must not be invented from index")
				}
			},
		},
		{
			name: "missing volume fields yield explicit unknown values",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryGlusterVolumeList] = okStorageObs(QueryGlusterVolumeList, `{"version": "10.1", "release": "glusterfs-10.1-synth", "volumes": [{"uuid": "synth-volume-missing"}]}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryGlusterVolumeList: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				volumes := objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)
				if len(volumes) != 1 {
					t.Fatalf("volumes = %d", len(volumes))
				}
				static := volumes[0].Static.(VolumeStatic)
				if static.VolumeType != "unknown" || static.ReplicaCount != nil || static.DisperseCount != nil || static.RedundancyCount != nil || static.BrickCount != nil {
					t.Fatalf("volume static = %#v", static)
				}
				dynamic := volumes[0].Dynamic.(VolumeDynamic)
				if dynamic.State != "unknown" || dynamic.Health != "unknown" || dynamic.Bricks != nil {
					t.Fatalf("volume dynamic = %#v", dynamic)
				}
			},
		},
		{
			name: "brick down degrades volume health",
			mutate: func(r *fakeStorageRunner) {
				payload := strings.Replace(storageVolumePayload(), `"ip": "192.0.2.12", "status": "up"`, `"ip": "192.0.2.12", "status": "down"`, 1)
				r.results[QueryGlusterVolumeList] = okStorageObs(QueryGlusterVolumeList, payload)
			},
			wantStatus: StatusOK,
			check: func(t *testing.T, inventory Inventory) {
				dynamic := objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)[0].Dynamic.(VolumeDynamic)
				if dynamic.Health != "degraded" || dynamic.Bricks == nil || *dynamic.Bricks != (BrickSummary{Total: 2, Up: 1, Down: 1}) {
					t.Fatalf("volume dynamic = %#v", dynamic)
				}
			},
		},
		{
			name: "runner mismatched query source degrades as source_mismatch",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryCTDBStatus] = Observation{Query: QueryGlusterPeerList, Status: StatusOK, Payload: json.RawMessage(storageCTDBStatusPayload()), ObservedAt: syntheticObservedAt}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryCTDBStatus: {StatusUnknown, "source_mismatch"}},
			check: func(t *testing.T, inventory Inventory) {
				clusters := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)
				if len(clusters) != 1 {
					t.Fatalf("ctdb cluster = %d", len(clusters))
				}
				dynamic := clusters[0].Dynamic.(CTDBClusterDynamic)
				if dynamic.Quorum != "unknown" || dynamic.Health != "unknown" {
					t.Fatalf("ctdb dynamic = %#v", dynamic)
				}
			},
		},
		{
			name: "runner unknown status maps to unknown invalid_status",
			mutate: func(r *fakeStorageRunner) {
				r.results[QuerySambaShareList] = Observation{Query: QuerySambaShareList, Status: "weird", Payload: json.RawMessage(storageSambaPayload()), ObservedAt: syntheticObservedAt}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QuerySambaShareList: {StatusUnknown, "invalid_status"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(objectsOfType(inventory.Objects, ObjectTypeSambaShare)) != 0 {
					t.Fatalf("invalid status payload must not be parsed")
				}
			},
		},
		{
			name: "ctdb nodestatus cluster mismatch is rejected as source_mismatch",
			mutate: func(r *fakeStorageRunner) {
				r.results[QueryCTDBNodestatus] = okStorageObs(QueryCTDBNodestatus, `{"cluster_id": "other-cluster", "nodes": [{"pnn": 0, "state": "ok"}]}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryCTDBNodestatus: {StatusUnknown, "source_mismatch"}},
			check: func(t *testing.T, inventory Inventory) {
				clusters := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)
				if len(clusters) != 1 {
					t.Fatalf("ctdb clusters = %d", len(clusters))
				}
				dynamic := clusters[0].Dynamic.(CTDBClusterDynamic)
				if dynamic.Health != "healthy" || dynamic.Nodes == nil || dynamic.Nodes.Total != 2 {
					t.Fatalf("ctdb dynamic = %#v", dynamic)
				}
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			runner := newSuccessStorageRunner()
			testCase.mutate(runner)
			inventory, result, err := runStorageInventory(t, runner)
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if inventory.Status != testCase.wantStatus {
				t.Fatalf("status = %q, want %q; queries=%+v", inventory.Status, testCase.wantStatus, inventory.Queries)
			}
			for query, want := range testCase.wantQueries {
				assertQuery(t, inventory, query, want[0], want[1])
			}
			if testCase.check != nil {
				testCase.check(t, inventory)
			}
			assertNoCanaries(t, inventoryJSON(t, inventory), storageCanaries)
			assertNoCanaries(t, result.Summary, storageCanaries)
		})
	}
}

func TestStorageInventoryReadOnlyWhitelistGuard(t *testing.T) {
	wantQueries := []string{
		"gluster.peer.list", "gluster.volume.list", "ctdb.status", "ctdb.nodestatus",
		"ganesha.export.list", "samba.share.list",
	}
	if got := ReadOnlyQueries(); !reflect.DeepEqual(got, wantQueries) {
		t.Fatalf("ReadOnlyQueries = %v, want %v", got, wantQueries)
	}
	for _, query := range wantQueries {
		if !IsReadOnlyQuery(query) {
			t.Fatalf("whitelisted read-only query %q rejected", query)
		}
	}
	forbidden := []string{
		"gluster.volume.create", "gluster.volume.delete", "gluster.volume.start", "gluster.volume.stop",
		"gluster.volume.rebalance", "gluster.volume.replace_brick", "gluster.volume.add_brick",
		"gluster.volume.heal", "gluster.peer.probe", "gluster.peer.detach", "gluster.pool.add",
		"gluster.pool.remove", "ctdb.stop", "ctdb.reload", "ctdb.disable", "ctdb.enable",
		"ganesha.export.write", "ganesha.export.remove", "samba.share.set", "samba.smbd.restart",
		"write_config", "exec_shell", "",
	}
	runner := UnsupportedRunner{}
	for _, query := range forbidden {
		if IsReadOnlyQuery(query) {
			t.Fatalf("non-read-only query %q accepted by whitelist", query)
		}
		if _, err := runner.Run(context.Background(), query); !errors.Is(err, ErrReadOnlyViolation) {
			t.Fatalf("runner on %q error = %v, want ErrReadOnlyViolation", query, err)
		}
	}
	for _, query := range wantQueries {
		obs, err := runner.Run(context.Background(), query)
		if err != nil {
			t.Fatalf("whitelisted runner query %q: %v", query, err)
		}
		if obs.Status != StatusUnsupported {
			t.Fatalf("default unsupported runner status = %q", obs.Status)
		}
	}
}

func TestStorageInventorySnapshotModeValidationAndGuard(t *testing.T) {
	runner := newSuccessStorageRunner()
	handler := NewInventoryHandler(runner)
	handler.Now = storageFixedNow
	input, _ := json.Marshal(InventoryInput{
		ProjectID:    syntheticProjectID,
		Observations: []Observation{okStorageObs(QueryGlusterPeerList, storagePeerPayload())},
	})
	result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
	if err != nil {
		t.Fatalf("Handle snapshot: %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("snapshot mode must not call runner, calls=%v", runner.calls)
	}
	inventory := result.Output.(Inventory)
	if inventory.Status != StatusPartial {
		t.Fatalf("snapshot subset status = %q, want partial", inventory.Status)
	}
	assertQuery(t, inventory, QueryGlusterPeerList, StatusOK, "")
	for _, query := range []string{QueryGlusterVolumeList, QueryCTDBStatus, QueryCTDBNodestatus, QueryGaneshaExportList, QuerySambaShareList} {
		assertQuery(t, inventory, query, StatusUnavailable, "not_observed")
	}
	if len(objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)) != 1 || len(objectsOfType(inventory.Objects, ObjectTypeGlusterPeer)) != 2 {
		t.Fatalf("snapshot peer normalization missing: %+v", inventory.Objects)
	}

	guardCases := []struct {
		name      string
		input     string
		wantError string
		sentinel  error
	}{
		{
			name:      "disallowed write observation rejected",
			input:     `{"project_id":"proj-synth-096","observations":[{"query":"gluster.volume.create","status":"ok","payload":{"volumes":[]}}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "heal observation rejected",
			input:     `{"project_id":"proj-synth-096","observations":[{"query":"gluster.volume.heal","status":"ok"}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "unknown observation rejected",
			input:     `{"project_id":"proj-synth-096","observations":[{"query":"unknown.query","status":"ok"}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "duplicate observation rejected",
			input:     `{"project_id":"proj-synth-096","observations":[{"query":"ctdb.status","status":"ok"},{"query":"ctdb.status","status":"ok"}]}`,
			wantError: "duplicate observation query",
		},
		{
			name:      "missing project id rejected",
			input:     `{"observations":[]}`,
			wantError: "project_id is required",
		},
		{
			name:      "invalid input does not echo canary secret",
			input:     `{"project_id":"proj-synth-096","secret":"canary-secret-input"`,
			wantError: "invalid input",
		},
	}
	for _, testCase := range guardCases {
		t.Run(testCase.name, func(t *testing.T) {
			runner := newSuccessStorageRunner()
			handler := NewInventoryHandler(runner)
			handler.Now = storageFixedNow
			result, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(testCase.input)})
			if err == nil {
				t.Fatalf("expected error, got result %+v", result)
			}
			if !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("error = %q, want contains %q", err.Error(), testCase.wantError)
			}
			if strings.Contains(err.Error(), "canary-secret") {
				t.Fatalf("error leaked canary: %q", err.Error())
			}
			if testCase.sentinel != nil && !errors.Is(err, testCase.sentinel) {
				t.Fatalf("error = %v, want errors.Is(%v)", err, testCase.sentinel)
			}
			if len(runner.calls) != 0 {
				t.Fatalf("rejected input executed runner calls: %v", runner.calls)
			}
		})
	}
}

func TestStorageInventoryRunnerGuardViolationFailsClosed(t *testing.T) {
	runner := &fakeStorageRunner{
		errs: map[string]error{QueryGlusterPeerList: ErrReadOnlyViolation},
	}
	inventory, _, err := runStorageInventory(t, runner)
	if !errors.Is(err, ErrReadOnlyViolation) {
		t.Fatalf("error = %v, want ErrReadOnlyViolation", err)
	}
	if len(inventory.Objects) != 0 {
		t.Fatalf("fail-closed path returned objects: %+v", inventory.Objects)
	}
	if len(runner.calls) != 1 || runner.calls[0] != QueryGlusterPeerList {
		t.Fatalf("calls = %v, want stop at first guarded query", runner.calls)
	}
}

func TestStorageInventoryPayloadAndEntityLimits(t *testing.T) {
	t.Run("oversized payload degrades to payload_too_large", func(t *testing.T) {
		handler := NewInventoryHandler(newSuccessStorageRunner())
		handler.Now = storageFixedNow
		handler.MaxPayloadBytes = 16
		input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
		result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inventory := result.Output.(Inventory)
		if inventory.Status != StatusUnknown {
			t.Fatalf("status = %q, want unknown", inventory.Status)
		}
		for _, query := range inventory.Queries {
			if query.Status != StatusUnknown || query.Reason != "payload_too_large" {
				t.Fatalf("query %s = %s/%s, want unknown/payload_too_large", query.Query, query.Status, query.Reason)
			}
		}
		if len(inventory.Objects) != 0 {
			t.Fatalf("oversized payload produced objects: %d", len(inventory.Objects))
		}
	})
	t.Run("entity limit truncates explicitly and never reports healthy", func(t *testing.T) {
		handler := NewInventoryHandler(newSuccessStorageRunner())
		handler.Now = storageFixedNow
		handler.MaxEntities = 1
		input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
		result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inventory := result.Output.(Inventory)
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		for _, query := range []string{QueryGlusterPeerList, QueryGlusterVolumeList, QueryCTDBStatus, QueryCTDBNodestatus} {
			assertQuery(t, inventory, query, StatusPartial, "limit_exceeded")
		}
		if got := len(objectsOfType(inventory.Objects, ObjectTypeGlusterPeer)); got != 1 {
			t.Fatalf("peers = %d, want truncated to 1", got)
		}
		cluster := objectsOfType(inventory.Objects, ObjectTypeGlusterCluster)[0]
		dynamic := cluster.Dynamic.(ClusterDynamic)
		if dynamic.Health == "healthy" {
			t.Fatalf("truncated peer observation must not report healthy: %#v", dynamic)
		}
		if dynamic.Peers == nil || *dynamic.Peers != (PeerSummary{Total: 2, Connected: 1, Unknown: 1}) {
			t.Fatalf("peer summary = %#v", dynamic.Peers)
		}
		volume := objectsOfType(inventory.Objects, ObjectTypeGlusterVolume)[0]
		volumeDynamic := volume.Dynamic.(VolumeDynamic)
		if volumeDynamic.Health == "healthy" {
			t.Fatalf("truncated brick observation must not report healthy: %#v", volumeDynamic)
		}
		if got := len(objectsOfType(inventory.Objects, ObjectTypeGlusterBrick)); got != 1 {
			t.Fatalf("bricks = %d, want truncated to 1", got)
		}
		if got := len(objectsOfType(inventory.Objects, ObjectTypeCTDBNode)); got != 1 {
			t.Fatalf("ctdb nodes = %d, want truncated to 1", got)
		}
		ctdbDynamic := objectsOfType(inventory.Objects, ObjectTypeCTDBCluster)[0].Dynamic.(CTDBClusterDynamic)
		if ctdbDynamic.Health == "healthy" || ctdbDynamic.Nodes == nil || ctdbDynamic.Nodes.Total != 2 {
			t.Fatalf("ctdb truncated dynamic = %#v", ctdbDynamic)
		}
		assertNoCanaries(t, inventoryJSON(t, inventory), storageCanaries)
	})
}

func TestStorageInventoryMissingProjectAndInvalidInput(t *testing.T) {
	handler := NewInventoryHandler(newSuccessStorageRunner())
	handler.Now = storageFixedNow
	if _, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"   "}`)}); err == nil || !strings.Contains(err.Error(), "project_id is required") {
		t.Fatalf("missing project error = %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"proj-synth-096","password":"canary-secret-input"`)}); err == nil || !strings.Contains(err.Error(), "invalid input") {
		t.Fatalf("invalid input error = %v", err)
	} else if strings.Contains(err.Error(), "canary-secret") {
		t.Fatalf("invalid input error leaked canary: %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{}); err == nil {
		t.Fatalf("empty input must fail")
	}
	var nilHandler *InventoryHandler
	if _, err := nilHandler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"p"}`)}); err == nil {
		t.Fatalf("nil handler must fail")
	}
}

func TestStorageInventoryCancelledContextFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runner := newSuccessStorageRunner()
	runner.errs = map[string]error{QueryGlusterPeerList: context.Canceled}
	handler := NewInventoryHandler(runner)
	handler.Now = storageFixedNow
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	if _, err := handler.Handle(ctx, capapi.Request{Input: input}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled error = %v, want context.Canceled", err)
	}
}

func TestStorageInventoryTimeoutReasonFromRunnerStatus(t *testing.T) {
	runner := newSuccessStorageRunner()
	runner.results[QueryGaneshaExportList] = Observation{Query: QueryGaneshaExportList, Status: "timeout", ObservedAt: syntheticObservedAt}
	inventory, _, err := runStorageInventory(t, runner)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial", inventory.Status)
	}
	assertQuery(t, inventory, QueryGaneshaExportList, StatusUnavailable, "timeout")
	if len(objectsOfType(inventory.Objects, ObjectTypeGaneshaExport)) != 0 {
		t.Fatalf("timeout must not produce exports")
	}
}
