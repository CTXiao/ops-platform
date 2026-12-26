package kubectl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const syntheticKubeconfig = `C:\synthetic\fixtures\cluster.yaml`

type stubResponse struct {
	output string
	err    error
}

type stubInventoryRunner struct {
	calls     [][]string
	responses map[string]stubResponse
	run       func(context.Context, []string) ([]byte, error)
}

func (s *stubInventoryRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	copyArgs := append([]string(nil), args...)
	s.calls = append(s.calls, copyArgs)
	if s.run != nil {
		return s.run(ctx, args)
	}
	rawPath := ""
	for _, arg := range args {
		if strings.HasPrefix(arg, "--raw=") {
			rawPath = strings.TrimPrefix(arg, "--raw=")
		}
	}
	base := rawPath
	if index := strings.IndexByte(base, '?'); index >= 0 {
		base = base[:index]
	}
	response, ok := s.responses[base]
	if !ok {
		return nil, fmt.Errorf("synthetic runner: unexpected path %s", base)
	}
	if response.err != nil {
		return nil, response.err
	}
	return []byte(response.output), nil
}

func inputJSON(t *testing.T, input InventoryInput) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	return raw
}

// newTestInventoryHandler is the explicit trusted direct-test constructor:
// the kubeconfig path comes from the test harness rather than request input.
// Production Register uses the strict NewInventoryHandler path instead.
func newTestInventoryHandler(runner Runner) *InventoryHandler {
	handler := newTrustedInventoryHandler(runner, syntheticKubeconfig, "synthetic-ctx")
	handler.Now = func() time.Time { return time.Date(2026, 12, 26, 1, 2, 3, 0, time.UTC) }
	return handler
}

type staticCredentialResolver struct {
	material capapi.CredentialMaterial
	err      error
	calls    []string
}

func (r *staticCredentialResolver) Resolve(_ context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	r.calls = append(r.calls, credentialID)
	if r.err != nil {
		return capapi.CredentialMaterial{}, r.err
	}
	return r.material, nil
}

func normalResponses() map[string]stubResponse {
	return map[string]stubResponse{
		"/version": {output: `{"major":"1","minor":"25","gitVersion":"v1.25.6","platform":"linux/amd64","secretMarker":"RAW-MARKER-version"}`},
		"/api/v1/nodes": {output: `{"metadata":{"continue":"","resourceVersion":"RAW-MARKER-rv"},"items":[
			{"metadata":{"name":"node-cp-01","uid":"uid-node-001","labels":{"node-role.kubernetes.io/control-plane":"","kubernetes.io/hostname":"RAW-MARKER-host"},"annotations":{"token":"RAW-MARKER-node-token"}},"spec":{},"status":{"addresses":[{"type":"InternalIP","address":"192.0.2.10"}],"conditions":[{"type":"MemoryPressure","status":"False","message":"RAW-MARKER-condition-message"},{"type":"Ready","status":"True"}],"nodeInfo":{"architecture":"amd64","kubeletVersion":"v1.25.6","containerRuntimeVersion":"containerd://1.6.28","operatingSystem":"linux","bootID":"RAW-MARKER-boot"}}},
			{"metadata":{"name":"node-worker-01","labels":{"node-role.kubernetes.io/worker":""}},"spec":{"unschedulable":false},"status":{"conditions":[{"type":"Ready","status":"True"}],"nodeInfo":{"architecture":"arm64","kubeletVersion":"v1.23.4","containerRuntimeVersion":"docker://20.10.17","operatingSystem":"linux"}}},
			{"metadata":{"name":"node-worker-02","labels":{"node-role.kubernetes.io/worker":""}},"spec":{"unschedulable":true},"status":{"conditions":[{"type":"Ready","status":"False"}],"nodeInfo":{"architecture":"amd64","kubeletVersion":"v1.25.6","containerRuntimeVersion":"containerd://1.6.28","operatingSystem":"linux"}}}
		]}`},
		"/api/v1/namespaces": {output: `{"items":[{"metadata":{"name":"default","uid":"uid-ns-default"},"status":{"phase":"Active"}},{"metadata":{"name":"prod"},"status":{"phase":"Active"}},{"metadata":{"name":"storage"},"status":{"phase":"Active"}}]}`},
		"/apis/apps/v1/deployments": {output: `{"items":[
			{"metadata":{"name":"api","namespace":"prod","annotations":{"token":"RAW-MARKER-deploy-token"}},"spec":{"replicas":3},"status":{"readyReplicas":2,"availableReplicas":2,"updatedReplicas":3}},
			{"metadata":{"name":"web","namespace":"prod"},"spec":{"replicas":1},"status":{"readyReplicas":1,"availableReplicas":1,"updatedReplicas":1}}
		]}`},
		"/apis/apps/v1/statefulsets": {output: `{"items":[{"metadata":{"name":"db","namespace":"prod","uid":"uid-sts-db"},"spec":{"replicas":2},"status":{"readyReplicas":2,"availableReplicas":2,"currentReplicas":2,"updatedReplicas":2}}]}`},
		"/apis/apps/v1/daemonsets":   {output: `{"items":[{"metadata":{"name":"agent","namespace":"prod"},"status":{"desiredNumberScheduled":3,"numberReady":2,"numberAvailable":2,"updatedNumberScheduled":2,"numberMisscheduled":1}}]}`},
		"/api/v1/pods": {output: `{"items":[
			{"metadata":{"name":"api-0","namespace":"prod","uid":"uid-pod-api","annotations":{"secret":"RAW-MARKER-pod-annotation"},"ownerReferences":[{"kind":"ReplicaSet","name":"api-rs","controller":true,"uid":"uid-rs"}]},"spec":{"nodeName":"node-worker-01","containers":[{"name":"sidecar","image":"repo/proxy:0.9","env":[{"name":"DB_PASSWORD","value":"RAW-MARKER-env-password"}]},{"name":"app","image":"repo/api:1.2.3"}]},"status":{"phase":"Running","podIP":"10.9.8.7","hostIP":"192.0.2.10","containerStatuses":[{"name":"app","image":"repo/api@sha256:RAW-MARKER-imageid","ready":true,"restartCount":2,"containerID":"RAW-MARKER-cid"},{"name":"sidecar","ready":false,"restartCount":0}]}},
			{"metadata":{"name":"db-0","namespace":"prod","ownerReferences":[{"kind":"StatefulSet","name":"db","controller":true}]},"spec":{"nodeName":"node-worker-02","containers":[{"name":"postgres","image":"repo/db:15"}]},"status":{"phase":"Running","containerStatuses":[{"name":"postgres","ready":true,"restartCount":0}]}},
			{"metadata":{"name":"agent-abc","namespace":"prod","ownerReferences":[{"kind":"DaemonSet","name":"agent","controller":true}]},"spec":{"nodeName":"node-cp-01","containers":[{"name":"agent","image":"repo/agent:2.0"}]},"status":{"phase":"Pending"}}
		]}`},
		"/api/v1/services": {output: `{"items":[
			{"metadata":{"name":"api-svc","namespace":"prod","uid":"uid-svc-api"},"spec":{"clusterIP":"10.96.0.20","externalIPs":["192.0.2.30"],"type":"ClusterIP","ports":[{"name":"https","port":443,"targetPort":8443,"protocol":"TCP","nodePort":30001},{"name":"http","port":80,"targetPort":"http"}]}},
			{"metadata":{"name":"node-svc","namespace":"prod"},"spec":{"type":"NodePort","ports":[{"port":30080,"targetPort":8080,"protocol":"TCP"}]}},
			{"metadata":{"name":"lb-svc","namespace":"prod"},"spec":{"type":"LoadBalancer","ports":[{"port":443,"targetPort":443,"protocol":"TCP"}]}}
		]}`},
		"/api/v1/persistentvolumes": {output: `{"items":[
			{"metadata":{"name":"pv-001","uid":"uid-pv-001","annotations":{"secret":"RAW-MARKER-pv-annotation"}},"spec":{"capacity":{"storage":"10Gi"},"accessModes":["ReadWriteOnce"],"persistentVolumeReclaimPolicy":"Retain","storageClassName":"fast","claimRef":{"namespace":"prod","name":"api-data","uid":"uid-pvc"}},"status":{"phase":"Bound"}},
			{"metadata":{"name":"pv-002"},"spec":{"capacity":{"storage":"20Gi"},"accessModes":["ReadWriteMany","ReadOnlyMany"],"persistentVolumeReclaimPolicy":"Delete","storageClassName":"standard"},"status":{"phase":"Available"}}
		]}`},
		"/api/v1/persistentvolumeclaims": {output: `{"items":[
			{"metadata":{"name":"api-data","namespace":"prod"},"spec":{"accessModes":["ReadWriteOnce"],"storageClassName":"fast","volumeName":"pv-001","resources":{"requests":{"storage":"10Gi"}}},"status":{"phase":"Bound","capacity":{"storage":"10Gi"}}},
			{"metadata":{"name":"cache-data","namespace":"prod"},"spec":{"storageClassName":"standard","resources":{"requests":{"storage":"5Gi"}}},"status":{"phase":"Pending"}}
		]}`},
		"/apis/storage.k8s.io/v1/storageclasses": {output: `{"items":[
			{"metadata":{"name":"fast","annotations":{"secret":"RAW-MARKER-sc-annotation"}},"provisioner":"csi.synthetic.example/ssd","reclaimPolicy":"Delete","volumeBindingMode":"WaitForFirstConsumer","allowVolumeExpansion":true,"parameters":{"secret":"RAW-MARKER-sc-param"}},
			{"metadata":{"name":"standard"},"provisioner":"csi.synthetic.example/hdd","reclaimPolicy":"Retain","volumeBindingMode":"Immediate","allowVolumeExpansion":false}
		]}`},
	}
}

func normalInput() InventoryInput {
	return InventoryInput{ProjectID: "project-1", Context: "synthetic-ctx", ClusterID: "c1"}
}

func runNormal(t *testing.T, mutate func(map[string]stubResponse)) (*stubInventoryRunner, capapi.Result, error) {
	t.Helper()
	responses := normalResponses()
	if mutate != nil {
		mutate(responses)
	}
	runner := &stubInventoryRunner{responses: responses}
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, normalInput())})
	return runner, result, err
}

func resultOf(t *testing.T, result capapi.Result) InventoryResult {
	t.Helper()
	inv, ok := result.Output.(InventoryResult)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	return inv
}

func findNode(t *testing.T, nodes []NodeStatic, name string) NodeStatic {
	t.Helper()
	for _, node := range nodes {
		if node.Name == name {
			return node
		}
	}
	t.Fatalf("node %q not found", name)
	return NodeStatic{}
}

func findPodSpec(t *testing.T, pods []PodStatic, name string) PodStatic {
	t.Helper()
	for _, pod := range pods {
		if pod.Name == name {
			return pod
		}
	}
	t.Fatalf("pod spec %q not found", name)
	return PodStatic{}
}

func findPodDynamic(t *testing.T, pods []PodDynamic, name string) PodDynamic {
	t.Helper()
	for _, pod := range pods {
		if pod.Name == name {
			return pod
		}
	}
	t.Fatalf("dynamic pod %q not found", name)
	return PodDynamic{}
}

func findNodeDynamic(t *testing.T, nodes []NodeDynamic, name string) NodeDynamic {
	t.Helper()
	for _, node := range nodes {
		if node.Name == name {
			return node
		}
	}
	t.Fatalf("dynamic node %q not found", name)
	return NodeDynamic{}
}

func findService(t *testing.T, services []ServiceInventory, name string) ServiceInventory {
	t.Helper()
	for _, service := range services {
		if service.Name == name {
			return service
		}
	}
	t.Fatalf("service %q not found", name)
	return ServiceInventory{}
}

func hasRelation(inv InventoryResult, sourceType, targetType, semantics, targetContains string) bool {
	for _, relation := range inv.Relations {
		if relation.SourceType == sourceType && relation.TargetType == targetType && relation.Semantics == semantics && strings.Contains(relation.TargetID, targetContains) {
			return true
		}
	}
	return false
}

func TestK8sInventoryNormalizesSyntheticReadOnlyResources(t *testing.T) {
	runner, result, err := runNormal(t, nil)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusOK || inv.Reason != "" {
		t.Fatalf("status = %q reason = %q", inv.Status, inv.Reason)
	}
	if inv.CollectedAt != "2026-12-26T01:02:03Z" {
		t.Fatalf("collected_at = %q", inv.CollectedAt)
	}
	if inv.Static.Cluster.ID != "k8s_cluster:c1" || inv.Static.Cluster.ClusterID != "c1" || inv.Static.Cluster.GitVersion != "v1.25.6" || inv.Static.Cluster.Platform != "linux/amd64" {
		t.Fatalf("cluster = %+v", inv.Static.Cluster)
	}
	if inv.Limits.PageLimit != defaultPageLimit || inv.Limits.MaxPages != defaultMaxPages || inv.Limits.MaxBytes != defaultMaxBytes || inv.Limits.TimeoutMS != defaultTimeoutMS {
		t.Fatalf("limits = %+v", inv.Limits)
	}

	cp := findNode(t, inv.Static.Nodes, "node-cp-01")
	if strings.Join(cp.Roles, ",") != "control-plane" || cp.Architecture != "amd64" || cp.KubeletVersion != "v1.25.6" || cp.ContainerRuntime != "containerd://1.6.28" || cp.OperatingSystem != "linux" {
		t.Fatalf("control-plane node = %+v", cp)
	}
	worker := findNode(t, inv.Static.Nodes, "node-worker-01")
	if strings.Join(worker.Roles, ",") != "worker" || worker.Architecture != "arm64" || worker.KubeletVersion != "v1.23.4" || worker.ContainerRuntime != "docker://20.10.17" {
		t.Fatalf("worker node = %+v", worker)
	}
	if len(inv.Static.Nodes) != 3 {
		t.Fatalf("nodes = %d", len(inv.Static.Nodes))
	}
	cpDynamic := findNodeDynamic(t, inv.Dynamic.Nodes, "node-cp-01")
	if cpDynamic.Ready != "True" || !cpDynamic.Schedulable || len(cpDynamic.Conditions) != 2 || cpDynamic.Conditions[0].Type != "MemoryPressure" {
		t.Fatalf("cp dynamic = %+v", cpDynamic)
	}
	workerDown := findNodeDynamic(t, inv.Dynamic.Nodes, "node-worker-02")
	if workerDown.Ready != "False" || workerDown.Schedulable {
		t.Fatalf("worker-02 dynamic = %+v", workerDown)
	}

	if len(inv.Dynamic.Namespaces) != 3 || len(inv.Dynamic.Deployments) != 2 || len(inv.Dynamic.StatefulSets) != 1 || len(inv.Dynamic.DaemonSets) != 1 {
		t.Fatalf("object counts namespaces=%d deployments=%d statefulsets=%d daemonsets=%d", len(inv.Dynamic.Namespaces), len(inv.Dynamic.Deployments), len(inv.Dynamic.StatefulSets), len(inv.Dynamic.DaemonSets))
	}
	deploy := inv.Dynamic.Deployments[0]
	if deploy.Name != "api" || deploy.Kind != "Deployment" || deploy.Desired != 3 || deploy.Ready != 2 || deploy.Available != 2 || deploy.Updated != 3 {
		t.Fatalf("deployment = %+v", deploy)
	}
	sts := inv.Dynamic.StatefulSets[0]
	if sts.Name != "db" || sts.Desired != 2 || sts.Ready != 2 || sts.Available != 2 || sts.Updated != 2 {
		t.Fatalf("statefulset = %+v", sts)
	}
	ds := inv.Dynamic.DaemonSets[0]
	if ds.Name != "agent" || ds.Desired != 3 || ds.Ready != 2 || ds.Available != 2 || ds.Updated != 2 || ds.Misscheduled != 1 {
		t.Fatalf("daemonset = %+v", ds)
	}

	if len(inv.Static.PodSpecs) != 3 || len(inv.Dynamic.Pods) != 3 {
		t.Fatalf("pod counts static=%d dynamic=%d", len(inv.Static.PodSpecs), len(inv.Dynamic.Pods))
	}
	apiSpec := findPodSpec(t, inv.Static.PodSpecs, "api-0")
	if apiSpec.Name != "api-0" || apiSpec.Namespace != "prod" || apiSpec.NodeName != "node-worker-01" || apiSpec.OwnerKind != "ReplicaSet" || apiSpec.OwnerName != "api-rs" {
		t.Fatalf("api pod spec = %+v", apiSpec)
	}
	if len(apiSpec.Containers) != 2 || apiSpec.Containers[0].Name != "app" || apiSpec.Containers[0].Image != "repo/api:1.2.3" || apiSpec.Containers[1].Image != "repo/proxy:0.9" {
		t.Fatalf("api containers = %+v", apiSpec.Containers)
	}
	apiPod := findPodDynamic(t, inv.Dynamic.Pods, "api-0")
	if apiPod.Name != "api-0" || apiPod.Phase != "Running" || apiPod.ReadyContainers != 1 || apiPod.TotalContainers != 2 || apiPod.TotalRestarts != 2 {
		t.Fatalf("api pod dynamic = %+v", apiPod)
	}
	if len(apiPod.Containers) != 2 || apiPod.Containers[0].Name != "app" || !apiPod.Containers[0].Ready || apiPod.Containers[0].Restarts != 2 || !apiPod.Containers[0].StatusKnown || apiPod.Containers[1].Ready {
		t.Fatalf("api container status = %+v", apiPod.Containers)
	}
	agentPod := findPodDynamic(t, inv.Dynamic.Pods, "agent-abc")
	if agentPod.Name != "agent-abc" || agentPod.Phase != "Pending" || agentPod.TotalRestarts != 0 || len(agentPod.Containers) != 1 || agentPod.Containers[0].StatusKnown {
		t.Fatalf("pending pod dynamic = %+v", agentPod)
	}

	if len(inv.Dynamic.Services) != 3 {
		t.Fatalf("services = %d", len(inv.Dynamic.Services))
	}
	svc := inv.Dynamic.Services[0]
	if svc.Name != "api-svc" || svc.Type != "ClusterIP" || len(svc.Ports) != 2 {
		t.Fatalf("api service = %+v", svc)
	}
	if svc.Ports[0].Name != "http" || svc.Ports[0].Port != 80 || svc.Ports[0].TargetPort != "http" || svc.Ports[0].Protocol != "TCP" {
		t.Fatalf("service port[0] = %+v", svc.Ports[0])
	}
	if svc.Ports[1].Port != 443 || svc.Ports[1].TargetPort != "8443" {
		t.Fatalf("service port[1] = %+v", svc.Ports[1])
	}
	nodeSvc := findService(t, inv.Dynamic.Services, "node-svc")
	lbSvc := findService(t, inv.Dynamic.Services, "lb-svc")
	if nodeSvc.Type != "NodePort" || nodeSvc.Ports[0].TargetPort != "8080" || lbSvc.Type != "LoadBalancer" {
		t.Fatalf("other services = %+v", inv.Dynamic.Services)
	}

	if len(inv.Dynamic.PersistentVolumes) != 2 || len(inv.Dynamic.PersistentVolumeClaims) != 2 || len(inv.Static.StorageClasses) != 2 {
		t.Fatalf("storage counts pv=%d pvc=%d sc=%d", len(inv.Dynamic.PersistentVolumes), len(inv.Dynamic.PersistentVolumeClaims), len(inv.Static.StorageClasses))
	}
	pv := inv.Dynamic.PersistentVolumes[0]
	if pv.Name != "pv-001" || pv.Phase != "Bound" || pv.Capacity != "10Gi" || pv.ReclaimPolicy != "Retain" || pv.StorageClass != "fast" || pv.ClaimNamespace != "prod" || pv.ClaimName != "api-data" {
		t.Fatalf("pv-001 = %+v", pv)
	}
	if strings.Join(inv.Dynamic.PersistentVolumes[1].AccessModes, ",") != "ReadOnlyMany,ReadWriteMany" {
		t.Fatalf("pv-002 access modes = %+v", inv.Dynamic.PersistentVolumes[1].AccessModes)
	}
	pvc := inv.Dynamic.PersistentVolumeClaims[0]
	if pvc.Name != "api-data" || pvc.Phase != "Bound" || pvc.VolumeName != "pv-001" || pvc.StorageClass != "fast" || pvc.RequestedStorage != "10Gi" || pvc.Capacity != "10Gi" {
		t.Fatalf("pvc api-data = %+v", pvc)
	}
	pending := inv.Dynamic.PersistentVolumeClaims[1]
	if pending.Name != "cache-data" || pending.Phase != "Pending" || pending.Capacity != "unknown" || pending.RequestedStorage != "5Gi" {
		t.Fatalf("pvc cache-data = %+v", pending)
	}
	fast := inv.Static.StorageClasses[0]
	if fast.Name != "fast" || fast.Provisioner != "csi.synthetic.example/ssd" || fast.ReclaimPolicy != "Delete" || fast.VolumeBindingMode != "WaitForFirstConsumer" || !fast.AllowVolumeExpansion {
		t.Fatalf("storage class fast = %+v", fast)
	}

	if inv.Summary.Nodes != 3 || inv.Summary.NodesReady != 2 || inv.Summary.NodesNotReady != 1 || inv.Summary.NodesUnknown != 0 {
		t.Fatalf("node summary = %+v", inv.Summary)
	}
	if inv.Summary.Pods != 3 || inv.Summary.PodRestarts != 2 || inv.Summary.PodPhases["Running"] != 2 || inv.Summary.PodPhases["Pending"] != 1 {
		t.Fatalf("pod summary = %+v", inv.Summary)
	}
	if inv.Summary.Services != 3 || inv.Summary.ServiceTypes["ClusterIP"] != 1 || inv.Summary.ServiceTypes["NodePort"] != 1 || inv.Summary.ServiceTypes["LoadBalancer"] != 1 {
		t.Fatalf("service summary = %+v", inv.Summary)
	}
	if inv.Summary.PersistentVolumes != 2 || inv.Summary.PersistentVolumesBound != 1 || inv.Summary.PersistentVolumeClaims != 2 || inv.Summary.PVCBound != 1 || inv.Summary.StorageClasses != 2 {
		t.Fatalf("storage summary = %+v", inv.Summary)
	}
	if inv.Summary.WorkloadDesired != 9 || inv.Summary.WorkloadReady != 7 {
		t.Fatalf("workload summary = %+v", inv.Summary)
	}

	if !hasRelation(inv, "k8s_cluster", "k8s_node", "contains", "node-cp-01") || !hasRelation(inv, "k8s_namespace", "k8s_pod", "contains", "api-0") {
		t.Fatalf("missing contains relations: %+v", inv.Relations)
	}
	if !hasRelation(inv, "k8s_node", "k8s_pod", "runs", "db-0") {
		t.Fatalf("missing node runs relation: %+v", inv.Relations)
	}
	if !hasRelation(inv, "k8s_statefulset", "k8s_pod", "owns", "db-0") || !hasRelation(inv, "k8s_daemonset", "k8s_pod", "owns", "agent-abc") {
		t.Fatalf("missing owner relations: %+v", inv.Relations)
	}
	for _, relation := range inv.Relations {
		if relation.SourceType == "k8s_deployment" && relation.TargetType == "k8s_pod" && relation.Semantics == "owns" {
			t.Fatalf("ReplicaSet-owned pod must not be attributed to a Deployment: %+v", relation)
		}
	}
	if !hasRelation(inv, "k8s_persistentvolumeclaim", "k8s_persistentvolume", "binds", "pv-001") {
		t.Fatalf("missing pvc-pv bind relation: %+v", inv.Relations)
	}
	if !hasRelation(inv, "k8s_persistentvolumeclaim", "k8s_storageclass", "uses_storage_class", "fast") || !hasRelation(inv, "k8s_persistentvolume", "k8s_storageclass", "uses_storage_class", "standard") {
		t.Fatalf("missing storage class relations: %+v", inv.Relations)
	}

	if len(inv.Evidence) != 11 {
		t.Fatalf("evidence = %d", len(inv.Evidence))
	}
	for _, evidence := range inv.Evidence {
		if evidence.Capability != CapabilityInventory || evidence.Source != "kubectl-get" || evidence.ObservedAt != "2026-12-26T01:02:03Z" || evidence.Outcome != "ok" {
			t.Fatalf("evidence = %+v", evidence)
		}
	}

	seenPath := map[string]bool{}
	for _, call := range runner.calls {
		if err := validateInventoryArgs(call); err != nil {
			t.Fatalf("recorded call is not read-only whitelist: %v", call)
		}
		seenPath[strings.SplitN(call[len(call)-1], "?", 2)[0]] = true
	}
	if len(runner.calls) != 11 || !seenPath["--raw=/version"] || !seenPath["--raw=/apis/apps/v1/deployments"] {
		t.Fatalf("calls = %d paths = %+v", len(runner.calls), seenPath)
	}

	raw, err := json.Marshal(inv)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	text := string(raw) + " " + result.Summary
	for _, forbidden := range []string{"RAW-MARKER", "192.0.2.", "10.9.8.7", "10.96.0.20", "uid-node-001", "uid-pod-api", "uid-pv-001", "uid-storage", "DB_PASSWORD", "kubeconfig", "synthetic-ctx", "resourceVersion", "annotations", "clusterIP", "podIP", "secret-token", "sc-param"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("normalized output leaked raw marker %q", forbidden)
		}
	}
}

func TestK8sInventoryCommandWhitelistRejectsWriteAndForbiddenReads(t *testing.T) {
	base := BaseArgs(syntheticKubeconfig, "synthetic-ctx")
	for _, path := range []string{"/version", "/api/v1/nodes", "/api/v1/namespaces", "/api/v1/pods", "/api/v1/services", "/api/v1/persistentvolumes", "/api/v1/persistentvolumeclaims", "/apis/apps/v1/deployments", "/apis/apps/v1/statefulsets", "/apis/apps/v1/daemonsets", "/apis/storage.k8s.io/v1/storageclasses", "/api/v1/nodes?limit=200&continue=opaque-token"} {
		args := append(append([]string(nil), base...), "get", "--raw="+path)
		if err := validateInventoryArgs(args); err != nil {
			t.Fatalf("allowed read rejected %q: %v", path, err)
		}
	}
	for _, args := range [][]string{
		append(append([]string(nil), base...), "apply", "-f", "manifest.yaml"),
		append(append([]string(nil), base...), "create", "configmap", "x"),
		append(append([]string(nil), base...), "delete", "pod", "x"),
		append(append([]string(nil), base...), "patch", "deployment", "x"),
		append(append([]string(nil), base...), "update", "deployment", "x"),
		append(append([]string(nil), base...), "delete", "pods", "--all"),
		append(append([]string(nil), base...), "scale", "deployment", "x", "--replicas=0"),
		append(append([]string(nil), base...), "rollout", "restart", "deployment/x"),
		append(append([]string(nil), base...), "exec", "pod/x", "--", "sh"),
		append(append([]string(nil), base...), "attach", "pod/x"),
		append(append([]string(nil), base...), "port-forward", "pod/x", "8080:80"),
		append(append([]string(nil), base...), "cordon", "node/x"),
		append(append([]string(nil), base...), "drain", "node/x"),
		append(append([]string(nil), base...), "evict", "pod/x"),
		append(append([]string(nil), base...), "logs", "pod/x"),
		append(append([]string(nil), base...), "watch", "pods"),
		append(append([]string(nil), base...), "get", "secrets"),
		append(append([]string(nil), base...), "get", "configmaps"),
		append(append([]string(nil), base...), "get", "pods", "-o", "yaml"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/namespaces/prod/secrets"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/namespaces/prod/configmaps"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/namespaces/prod/pods/x/log"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/namespaces/prod/pods/x/exec"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/nodes/x/proxy"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/namespaces?watch=true"),
		append(append([]string(nil), base...), "get", "--raw=/version?watch=1"),
		append(append([]string(nil), base...), "get", "--raw=/apis/apps/v1/deployments/../secrets"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods?limit=501"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods?resourceVersion=1"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods?limit=1&limit=2"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods?continue=a%0Ab"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods", "--token=synthetic-token"),
		append(append([]string(nil), base...), "--token=synthetic-token", "get", "--raw=/version"),
		append(append([]string(nil), base...), "--server=http://127.0.0.1:8080", "get", "--raw=/version"),
		append(append([]string(nil), base...), "get", "--raw=/api/v1/pods", "-o", "json"),
		[]string{"get", "--raw=/version"},
	} {
		if err := validateInventoryArgs(args); err == nil {
			t.Fatalf("forbidden kubectl invocation accepted: %v", args)
		}
	}

	for _, path := range []string{"", "relative", "/api/v1/pods/", "/api/v1//pods", "/api/v1/pods/p/log", "/api/v1/secrets", "/api/v1/configmaps/x", "/api/v1/pods?watch=1", "/api/v1/pods?limit=0", "/api/v1/pods?limit=-1", "/api/v1/pods?limit=abc", "/api/v1/pods?continue=", "/api/v1/pods?continue=" + strings.Repeat("a", maxContinueLength+1), "/api/v1/pods?continue=a&continue=b", "/api/v1/namespaces/prod/secrets", "/version?limit=1"} {
		if err := ValidateReadOnlyRawPath(path); err == nil {
			t.Fatalf("forbidden raw path accepted: %q", path)
		}
	}
}

func TestK8sInventoryBoundPathRequiresProjectAndResolver(t *testing.T) {
	validMaterial := func() capapi.CredentialMaterial {
		return capapi.CredentialMaterial{
			ID: "cred-1", TypeID: CredentialTypeKubeconfig,
			Fields: map[string]string{"kubeconfig_ref": `C:\synthetic\bound\cluster.yaml`},
		}
	}
	cases := []struct {
		name          string
		input         json.RawMessage
		resolver      capapi.CredentialResolver
		lookupEnv     func(string) (string, bool)
		wantCode      string
		resolverCalls int
	}{
		{name: "missing project_id", input: json.RawMessage(`{"credential_id":"cred-1"}`), resolver: &staticCredentialResolver{material: validMaterial()}, wantCode: "project_id_required"},
		{name: "invalid project_id", input: inputJSON(t, InventoryInput{ProjectID: "bad project", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: validMaterial()}, wantCode: "invalid_project_id"},
		{name: "missing credential_id", input: inputJSON(t, InventoryInput{ProjectID: "project-1"}), resolver: &staticCredentialResolver{material: validMaterial()}, wantCode: "credential_id_required"},
		{name: "missing resolver", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), wantCode: "credential_binding_required"},
		{name: "resolver error", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{err: errors.New("RAW-MARKER-resolver failure")}, wantCode: "credential_unavailable", resolverCalls: 1},
		{name: "resolver timeout", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{err: context.DeadlineExceeded}, wantCode: "timeout", resolverCalls: 1},
		{name: "wrong credential type", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: "os_mysql", Fields: map[string]string{"kubeconfig_ref": `C:\synthetic\bound\cluster.yaml`}}}, wantCode: "credential_type_unsupported", resolverCalls: 1},
		{name: "material without path", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{}}}, wantCode: "credential_invalid", resolverCalls: 1},
		{name: "material inline yaml", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{"kubeconfig_ref": "apiVersion: v1\nclusters: []\nRAW-MARKER"}}}, wantCode: "inline_credential_rejected", resolverCalls: 1},
		{name: "material unsupported uri", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{"kubeconfig_ref": "https://127.0.0.1:6443"}}}, wantCode: "kubeconfig_invalid", resolverCalls: 1},
		{name: "material bad env name", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{"kubeconfig_ref": "env://BAD-NAME"}}}, wantCode: "invalid_kubeconfig_env", resolverCalls: 1},
		{name: "material env missing", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{"kubeconfig_ref": "env://SYNTH_MISSING"}}}, lookupEnv: func(string) (string, bool) { return "", false }, wantCode: "kubeconfig_env_missing", resolverCalls: 1},
		{name: "path field cannot use env", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1"}), resolver: &staticCredentialResolver{material: capapi.CredentialMaterial{TypeID: CredentialTypeKubeconfig, Fields: map[string]string{"kubeconfig_path": "env://SYNTH_KC"}}}, wantCode: "credential_invalid", resolverCalls: 1},
		{name: "caller raw kubeconfig rejected", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1", Kubeconfig: `C:\synthetic\evil.yaml`}), resolver: &staticCredentialResolver{material: validMaterial()}, wantCode: "untrusted_credential_input"},
		{name: "caller raw kubeconfig_env rejected", input: inputJSON(t, InventoryInput{ProjectID: "project-1", CredentialID: "cred-1", KubeconfigEnv: "PATH"}), resolver: &staticCredentialResolver{material: validMaterial()}, wantCode: "untrusted_credential_input"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &stubInventoryRunner{responses: normalResponses()}
			handler := NewInventoryHandler(runner)
			if tc.lookupEnv != nil {
				handler.LookupEnv = tc.lookupEnv
			}
			result, err := handler.Handle(context.Background(), capapi.Request{Input: tc.input, Credentials: tc.resolver})
			var invErr *InventoryError
			if !errors.As(err, &invErr) || invErr.Code != tc.wantCode {
				t.Fatalf("err = %#v, want code %q", err, tc.wantCode)
			}
			if len(runner.calls) != 0 {
				t.Fatalf("runner must not be invoked for rejected binding: %v", runner.calls)
			}
			if staticResolver, ok := tc.resolver.(*staticCredentialResolver); ok && len(staticResolver.calls) != tc.resolverCalls {
				t.Fatalf("resolver calls = %d, want %d", len(staticResolver.calls), tc.resolverCalls)
			}
			inv := resultOf(t, result)
			if inv.Status != StatusError || inv.Reason != tc.wantCode {
				t.Fatalf("result status=%q reason=%q want %q", inv.Status, inv.Reason, tc.wantCode)
			}
			raw, _ := json.Marshal(inv)
			combined := err.Error() + " " + result.Summary + " " + string(raw)
			for _, marker := range []string{"RAW-MARKER", "apiVersion", `C:\synthetic\evil.yaml`, "127.0.0.1", "SYNTH_MISSING"} {
				if strings.Contains(combined, marker) {
					t.Fatalf("error/result leaked marker %q: %s", marker, combined)
				}
			}
		})
	}
}

func TestK8sInventoryBoundResolverSucceedsAndUsesResolvedPath(t *testing.T) {
	boundPath := `C:\synthetic\bound\cluster.yaml`
	runner := &stubInventoryRunner{responses: normalResponses()}
	handler := NewInventoryHandler(runner)
	handler.Now = func() time.Time { return time.Date(2026, 12, 26, 1, 2, 3, 0, time.UTC) }
	lookupCalled := false
	handler.LookupEnv = func(string) (string, bool) {
		lookupCalled = true
		return "", false
	}
	resolver := &staticCredentialResolver{material: capapi.CredentialMaterial{
		ID: "cred-bound-1", TypeID: CredentialTypeKubeconfig,
		Fields: map[string]string{"kubeconfig_ref": boundPath, "context": "bound-ctx", "cluster_id": "bound-cluster"},
	}}
	input := InventoryInput{ProjectID: "project-1", CredentialID: "cred-bound-1", Context: "caller-ctx", ClusterID: "caller-cluster"}
	result, err := handler.Handle(context.Background(), capapi.Request{Input: inputJSON(t, input), Credentials: resolver})
	if err != nil {
		t.Fatalf("bound Handle: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusOK || inv.Static.Cluster.ClusterID != "bound-cluster" {
		t.Fatalf("status=%q cluster=%+v", inv.Status, inv.Static.Cluster)
	}
	if len(resolver.calls) != 1 || resolver.calls[0] != "cred-bound-1" {
		t.Fatalf("resolver calls = %+v", resolver.calls)
	}
	if lookupCalled {
		t.Fatalf("plain path material must not consult the process environment")
	}
	if len(runner.calls) != 11 {
		t.Fatalf("runner calls = %d", len(runner.calls))
	}
	for _, call := range runner.calls {
		if len(call) < 4 || call[0] != "--kubeconfig" || call[1] != boundPath || call[2] != "--context" || call[3] != "bound-ctx" {
			t.Fatalf("runner must use resolver-bound kubeconfig/context only: %v", call)
		}
		if err := validateInventoryArgs(call); err != nil {
			t.Fatalf("bound call not whitelisted: %v", call)
		}
	}
	raw, _ := json.Marshal(inv)
	if strings.Contains(string(raw)+result.Summary, boundPath) || strings.Contains(string(raw), "cred-bound-1") {
		t.Fatalf("output leaked credential reference/path")
	}
}

func TestK8sInventoryBoundResolverEnvironmentReference(t *testing.T) {
	envPath := `C:\synthetic\env\cluster.yaml`
	runner := &stubInventoryRunner{responses: normalResponses()}
	handler := NewInventoryHandler(runner)
	handler.LookupEnv = func(name string) (string, bool) {
		if name != "SYNTH_KC" {
			return "", false
		}
		return envPath, true
	}
	resolver := &staticCredentialResolver{material: capapi.CredentialMaterial{
		ID: "cred-env-1", TypeID: CredentialTypeKubeconfig,
		Fields: map[string]string{"kubeconfig_ref": "env://SYNTH_KC"},
	}}
	input := InventoryInput{ProjectID: "project-1", CredentialID: "cred-env-1", Context: "env-ctx", ClusterID: "env-cluster"}
	result, err := handler.Handle(context.Background(), capapi.Request{Input: inputJSON(t, input), Credentials: resolver})
	if err != nil {
		t.Fatalf("Handle bound env ref: %v", err)
	}
	if resultOf(t, result).Status != StatusOK {
		t.Fatalf("status = %q", resultOf(t, result).Status)
	}
	if len(resolver.calls) != 1 || resolver.calls[0] != "cred-env-1" {
		t.Fatalf("resolver calls = %+v", resolver.calls)
	}
	if len(runner.calls) == 0 || runner.calls[0][1] != envPath || runner.calls[0][3] != "env-ctx" {
		t.Fatalf("first call = %v", runner.calls)
	}
	for _, call := range runner.calls {
		joined := strings.Join(call, " ")
		for _, forbidden := range []string{"--server", "localhost", "127.0.0.1", "--token", "default-token", "serviceaccount", "env://SYNTH_KC"} {
			if strings.Contains(strings.ToLower(joined), forbidden) {
				t.Fatalf("call must only use resolved bound kubeconfig path: %s", joined)
			}
		}
	}
}

func TestK8sInventoryTrustedDirectModeStillValidatesInput(t *testing.T) {
	cases := []struct {
		name     string
		input    InventoryInput
		rawInput string
		wantCode string
	}{
		{name: "missing project_id", rawInput: `{"context":"synthetic-ctx"}`, wantCode: "project_id_required"},
		{name: "caller raw kubeconfig", input: InventoryInput{ProjectID: "project-1", Kubeconfig: "apiVersion: v1\nclusters: []\nRAW-MARKER"}, wantCode: "untrusted_credential_input"},
		{name: "caller raw kubeconfig_env", input: InventoryInput{ProjectID: "project-1", KubeconfigEnv: "SYNTH_KC"}, wantCode: "untrusted_credential_input"},
		{name: "bad context", input: InventoryInput{ProjectID: "project-1", Context: "bad context\n--token=RAW-MARKER"}, wantCode: "invalid_context"},
		{name: "bad cluster", input: InventoryInput{ProjectID: "project-1", ClusterID: "bad cluster"}, wantCode: "invalid_cluster_id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &stubInventoryRunner{responses: normalResponses()}
			raw := []byte(tc.rawInput)
			if len(raw) == 0 {
				raw = inputJSON(t, tc.input)
			}
			result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: raw})
			var invErr *InventoryError
			if !errors.As(err, &invErr) || invErr.Code != tc.wantCode {
				t.Fatalf("err = %#v, want %q", err, tc.wantCode)
			}
			if len(runner.calls) != 0 {
				t.Fatalf("runner must not be invoked: %v", runner.calls)
			}
			inv := resultOf(t, result)
			if inv.Status != StatusError || inv.Reason != tc.wantCode {
				t.Fatalf("stress=%q reason=%q", inv.Status, inv.Reason)
			}
			for _, marker := range []string{"RAW-MARKER", syntheticKubeconfig} {
				if strings.Contains(err.Error(), marker) {
					t.Fatalf("error leaked marker %q: %v", marker, err)
				}
			}
		})
	}
}

func TestK8sInventoryClampsLimitsAndRejectsNegativeLimits(t *testing.T) {
	runner := &stubInventoryRunner{responses: normalResponses()}
	handler := newTestInventoryHandler(runner)
	input := normalInput()
	input.PageLimit = 5000
	input.MaxPages = 500
	input.MaxBytes = hardMaxBytes * 10
	input.TimeoutMS = 999999
	result, err := handler.Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	limits := resultOf(t, result).Limits
	if limits.PageLimit != maxPageLimit || limits.MaxPages != maxMaxPages || limits.MaxBytes != hardMaxBytes || limits.TimeoutMS != hardTimeoutMS {
		t.Fatalf("clamped limits = %+v", limits)
	}
	listCalls := 0
	for _, call := range runner.calls {
		joined := strings.Join(call, " ")
		if strings.Contains(joined, "--raw=/version") {
			continue
		}
		listCalls++
		if !strings.Contains(joined, "limit=500") {
			t.Fatalf("page limit not applied: %v", call)
		}
	}
	if listCalls != 10 {
		t.Fatalf("list calls = %d", listCalls)
	}
	for _, field := range []string{"page", "pages", "bytes", "timeout"} {
		bad := normalInput()
		switch field {
		case "page":
			bad.PageLimit = -1
		case "pages":
			bad.MaxPages = -1
		case "bytes":
			bad.MaxBytes = -1
		case "timeout":
			bad.TimeoutMS = -1
		}
		_, err := newTestInventoryHandler(&stubInventoryRunner{responses: normalResponses()}).Handle(context.Background(), capapi.Request{Input: inputJSON(t, bad)})
		var invErr *InventoryError
		if !errors.As(err, &invErr) || invErr.Code != "invalid_limits" {
			t.Fatalf("negative %s accepted: %v", field, err)
		}
	}
}

func TestK8sInventoryUnauthorizedAndConnectionErrorsAreClassifiedWithoutLeaks(t *testing.T) {
	cases := []struct {
		name string
		run  func(context.Context, []string) ([]byte, error)
		code string
		leak []string
	}{
		{"unauthorized", func(context.Context, []string) ([]byte, error) {
			return nil, errors.New("error: You must be logged in to the server (Unauthorized): Bearer RAW-MARKER-token from 192.0.2.11")
		}, "unauthorized", []string{"RAW-MARKER", "192.0.2.11", "Bearer"}},
		{"connection refused", func(context.Context, []string) ([]byte, error) {
			return nil, errors.New("dial tcp 192.0.2.12:6443: connect: connection refused RAW-MARKER-refused")
		}, "unreachable", []string{"RAW-MARKER", "192.0.2.12"}},
		{"kubeconfig unreadable", func(context.Context, []string) ([]byte, error) {
			return nil, errors.New("error: stat C:\\synthetic\\private\\secret-config.yaml: no such file or directory RAW-MARKER-path")
		}, "kubeconfig_unreadable", []string{"RAW-MARKER", "secret-config.yaml", "C:\\\\synthetic"}},
		{"kubectl missing", func(context.Context, []string) ([]byte, error) {
			return nil, fmt.Errorf("exec: %q: executable file not found in $PATH", "kubectl")
		}, "kubectl_missing", []string{"$PATH", "exec:"}},
		{"tls error", func(context.Context, []string) ([]byte, error) {
			return nil, errors.New("Unable to connect: x509: certificate signed by unknown authority RAW-MARKER-cert")
		}, "tls_error", []string{"RAW-MARKER", "x509"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &stubInventoryRunner{run: tc.run}
			result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, normalInput())})
			var invErr *InventoryError
			if !errors.As(err, &invErr) || invErr.Code != tc.code {
				t.Fatalf("err = %v", err)
			}
			inv := resultOf(t, result)
			if inv.Status != StatusError || inv.Reason != tc.code {
				t.Fatalf("status=%q reason=%q", inv.Status, inv.Reason)
			}
			if inv.Missing[0].Resource != "version" || inv.Missing[0].Reason != tc.code {
				t.Fatalf("missing = %+v", inv.Missing)
			}
			raw, _ := json.Marshal(inv)
			combined := err.Error() + " " + result.Summary + " " + string(raw)
			for _, marker := range tc.leak {
				if strings.Contains(combined, marker) {
					t.Fatalf("leaked %q in %s", marker, combined)
				}
			}
			if len(runner.calls) != 1 {
				t.Fatalf("fatal failure should stop after first call, got %d", len(runner.calls))
			}
		})
	}
}

func TestK8sInventoryForbiddenResourceYieldsExplicitPartial(t *testing.T) {
	_, result, err := runNormal(t, func(responses map[string]stubResponse) {
		responses["/api/v1/nodes"] = stubResponse{err: errors.New(`error: nodes is forbidden: User "synthetic" cannot list resource "nodes" RAW-MARKER-forbidden`)}
	})
	if err != nil {
		t.Fatalf("partial collection must return a partial result, got error: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "forbidden" || result.Summary != "k8s inventory status=partial reason=forbidden" {
		t.Fatalf("status=%q reason=%q summary=%q", inv.Status, inv.Reason, result.Summary)
	}
	if len(inv.Static.Nodes) != 0 || len(inv.Dynamic.Nodes) != 0 || inv.Summary.Nodes != 0 {
		t.Fatalf("nodes must be absent: %+v", inv.Static.Nodes)
	}
	if len(inv.Dynamic.Pods) != 3 || len(inv.Dynamic.Services) != 3 {
		t.Fatalf("other resources must remain: pods=%d services=%d", len(inv.Dynamic.Pods), len(inv.Dynamic.Services))
	}
	found := false
	for _, missing := range inv.Missing {
		if missing.Resource == "nodes" && missing.Reason == "forbidden" {
			found = true
		}
	}
	if !found || len(inv.Missing) != 1 {
		t.Fatalf("missing = %+v", inv.Missing)
	}
	raw, _ := json.Marshal(inv)
	if strings.Contains(string(raw)+result.Summary, "RAW-MARKER") {
		t.Fatalf("partial result leaked raw error: %s", raw)
	}
}

func TestK8sInventoryAllForbiddenReturnsClassifiedError(t *testing.T) {
	runner := &stubInventoryRunner{run: func(context.Context, []string) ([]byte, error) {
		return nil, errors.New("error: forbidden RAW-MARKER-all")
	}}
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, normalInput())})
	var invErr *InventoryError
	if !errors.As(err, &invErr) || invErr.Code != "forbidden" {
		t.Fatalf("err = %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusError || inv.Reason != "forbidden" || len(inv.Missing) != 11 {
		t.Fatalf("status=%q reason=%q missing=%d", inv.Status, inv.Reason, len(inv.Missing))
	}
	if strings.Contains(err.Error()+result.Summary, "RAW-MARKER") {
		t.Fatalf("raw error leaked: %v", err)
	}
}

func TestK8sInventoryFollowsContinuePaginationWithinLimits(t *testing.T) {
	base := normalResponses()
	delete(base, "/api/v1/nodes")
	nodeA := `{"metadata":{"name":"node-a"},"spec":{},"status":{"conditions":[{"type":"Ready","status":"True"}],"nodeInfo":{"architecture":"amd64","kubeletVersion":"v1.25.6","containerRuntimeVersion":"containerd://1.6.28","operatingSystem":"linux"}}}`
	nodeB := `{"metadata":{"name":"node-b"},"spec":{},"status":{"conditions":[{"type":"Ready","status":"True"}],"nodeInfo":{"architecture":"amd64","kubeletVersion":"v1.25.6","containerRuntimeVersion":"containerd://1.6.28","operatingSystem":"linux"}}}`
	runner := &stubInventoryRunner{run: func(_ context.Context, args []string) ([]byte, error) {
		rawPath := args[len(args)-1]
		if strings.HasPrefix(rawPath, "--raw=/api/v1/nodes?") {
			if strings.Contains(rawPath, "continue=opaque-token-2") {
				return []byte(`{"metadata":{"continue":""},"items":[` + nodeB + `]}`), nil
			}
			if strings.Contains(rawPath, "continue=") {
				return nil, errors.New("unexpected continue token")
			}
			if !strings.Contains(rawPath, "limit=2") {
				return nil, errors.New("page limit missing")
			}
			return []byte(`{"metadata":{"continue":"opaque-token-2"},"items":[` + nodeA + `]}`), nil
		}
		basePath := rawPath
		if index := strings.IndexByte(basePath, '?'); index >= 0 {
			basePath = basePath[:index]
		}
		basePath = strings.TrimPrefix(basePath, "--raw=")
		response, ok := base[basePath]
		if !ok {
			return nil, fmt.Errorf("unexpected path %s", basePath)
		}
		return []byte(response.output), nil
	}}
	input := normalInput()
	input.PageLimit = 2
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusOK || inv.Summary.Nodes != 2 || inv.Truncated || len(inv.Missing) != 0 {
		t.Fatalf("status=%q nodes=%d truncated=%v missing=%+v", inv.Status, inv.Summary.Nodes, inv.Truncated, inv.Missing)
	}
	if findNode(t, inv.Static.Nodes, "node-a").KubeletVersion != "v1.25.6" || findNode(t, inv.Static.Nodes, "node-b").Name != "node-b" {
		t.Fatalf("nodes = %+v", inv.Static.Nodes)
	}
	nodeCalls := 0
	for _, call := range runner.calls {
		if strings.Contains(strings.Join(call, " "), "--raw=/api/v1/nodes?") {
			nodeCalls++
			if err := validateInventoryArgs(call); err != nil {
				t.Fatalf("pagination call not whitelisted: %v", call)
			}
		}
	}
	if nodeCalls != 2 {
		t.Fatalf("node calls = %d", nodeCalls)
	}
	for _, evidence := range inv.Evidence {
		if evidence.Resource == "nodes" && (evidence.Pages != 2 || evidence.Items != 2 || evidence.Outcome != "ok") {
			t.Fatalf("nodes evidence = %+v", evidence)
		}
	}
}

func TestK8sInventoryPaginationTruncationIsExplicitPartial(t *testing.T) {
	nodeA := `{"metadata":{"name":"node-a"},"spec":{},"status":{"conditions":[{"type":"Ready","status":"True"}],"nodeInfo":{"architecture":"amd64","kubeletVersion":"v1.25.6","containerRuntimeVersion":"containerd://1.6.28","operatingSystem":"linux"}}}`
	var calls [][]string
	runner := &stubInventoryRunner{run: func(_ context.Context, args []string) ([]byte, error) {
		calls = append(calls, append([]string(nil), args...))
		rawPath := args[len(args)-1]
		if strings.HasPrefix(rawPath, "--raw=/api/v1/nodes?") {
			return []byte(`{"metadata":{"continue":"opaque-token-next-RAW-MARKER-token"},"items":[` + nodeA + `]}`), nil
		}
		basePath := strings.TrimPrefix(rawPath, "--raw=")
		if index := strings.IndexByte(basePath, '?'); index >= 0 {
			basePath = basePath[:index]
		}
		response, ok := normalResponses()[basePath]
		if !ok {
			return nil, fmt.Errorf("unexpected path %s", basePath)
		}
		return []byte(response.output), nil
	}}
	input := normalInput()
	input.PageLimit = 1
	input.MaxPages = 2
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if err != nil {
		t.Fatalf("truncated pagination should be explicit partial, got error: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "pagination_truncated" || !inv.Truncated {
		t.Fatalf("status=%q reason=%q truncated=%v", inv.Status, inv.Reason, inv.Truncated)
	}
	if len(inv.Missing) != 1 || inv.Missing[0].Resource != "nodes" || inv.Missing[0].Reason != "pagination_truncated" || inv.Missing[0].Observed != 2 {
		t.Fatalf("missing = %+v", inv.Missing)
	}
	if len(inv.Static.Nodes) != 2 {
		t.Fatalf("nodes collected = %d", len(inv.Static.Nodes))
	}
	nodeCalls := 0
	for _, call := range calls {
		if strings.Contains(strings.Join(call, " "), "--raw=/api/v1/nodes?") {
			nodeCalls++
			if !strings.Contains(strings.Join(call, " "), "limit=1") {
				t.Fatalf("limit not applied: %v", call)
			}
			if err := validateInventoryArgs(call); err != nil {
				t.Fatalf("pagination call not whitelisted: %v", call)
			}
		}
	}
	if nodeCalls != 2 {
		t.Fatalf("node pages fetched = %d, want max_pages 2", nodeCalls)
	}
	raw, _ := json.Marshal(inv)
	if strings.Contains(string(raw), "RAW-MARKER") || strings.Contains(string(raw), "opaque-token") {
		t.Fatalf("continue token or raw response leaked: %s", raw)
	}
}

func TestK8sInventoryResponseSizeLimitIsExplicit(t *testing.T) {
	responses := normalResponses()
	budget := int64(len(responses["/version"].output) + len(responses["/api/v1/nodes"].output) + len(responses["/api/v1/namespaces"].output) + 1)
	var total int64
	runner := &stubInventoryRunner{run: func(_ context.Context, args []string) ([]byte, error) {
		rawPath := args[len(args)-1]
		basePath := strings.TrimPrefix(strings.SplitN(rawPath, "?", 2)[0], "--raw=")
		response, ok := responses[basePath]
		if !ok {
			return nil, fmt.Errorf("unexpected path %s", basePath)
		}
		if total+int64(len(response.output)) > budget {
			total += int64(len(response.output))
			return []byte(response.output), nil
		}
		total += int64(len(response.output))
		return []byte(response.output), nil
	}}
	// Limit only through the handler: the runner returns each synthetic page in full.
	input := normalInput()
	input.MaxBytes = budget
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if err != nil {
		t.Fatalf("size limit truncation should be explicit partial, got error: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "size_limit" || len(inv.Missing) == 0 {
		t.Fatalf("status=%q reason=%q missing=%+v", inv.Status, inv.Reason, inv.Missing)
	}
	if len(inv.Static.Nodes) != 3 || len(inv.Dynamic.Namespaces) != 3 {
		t.Fatalf("resources within budget must be kept: nodes=%d namespaces=%d", len(inv.Static.Nodes), len(inv.Dynamic.Namespaces))
	}
	if len(inv.Dynamic.Deployments) != 0 || len(inv.Dynamic.Pods) != 0 {
		t.Fatalf("oversized responses must not be parsed")
	}
	if inv.Limits.MaxBytes != budget {
		t.Fatalf("max_bytes echo = %d", inv.Limits.MaxBytes)
	}
	for _, missing := range inv.Missing {
		if missing.Reason != "size_limit" {
			t.Fatalf("missing = %+v", missing)
		}
	}

	// A budget smaller than every response produces an explicit error, never ok.
	tiny := normalInput()
	tiny.MaxBytes = 16
	result2, err := newTestInventoryHandler(&stubInventoryRunner{responses: normalResponses()}).Handle(context.Background(), capapi.Request{Input: inputJSON(t, tiny)})
	var invErr *InventoryError
	if !errors.As(err, &invErr) || invErr.Code != "size_limit" {
		t.Fatalf("tiny budget err = %v", err)
	}
	if resultOf(t, result2).Status != StatusError || resultOf(t, result2).Reason != "size_limit" {
		t.Fatalf("tiny status = %+v", resultOf(t, result2))
	}
}

func TestK8sInventoryTimeoutReturnsPartialWhenDataObserved(t *testing.T) {
	responses := normalResponses()
	runner := &stubInventoryRunner{run: func(ctx context.Context, args []string) ([]byte, error) {
		rawPath := args[len(args)-1]
		if strings.HasPrefix(rawPath, "--raw=/api/v1/nodes?") {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		basePath := strings.TrimPrefix(strings.SplitN(rawPath, "?", 2)[0], "--raw=")
		response, ok := responses[basePath]
		if !ok {
			return nil, fmt.Errorf("unexpected path %s", basePath)
		}
		return []byte(response.output), nil
	}}
	input := normalInput()
	input.TimeoutMS = 20
	start := time.Now()
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if time.Since(start) > 2*time.Second {
		t.Fatalf("timeout was not enforced promptly")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error must match DeadlineExceeded: %v", err)
	}
	var invErr *InventoryError
	if !errors.As(err, &invErr) || invErr.Code != "timeout" || invErr.Resource != "nodes" {
		t.Fatalf("classified error = %#v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "timeout" {
		t.Fatalf("status=%q reason=%q", inv.Status, inv.Reason)
	}
	if inv.Static.Cluster.GitVersion != "v1.25.6" || len(inv.Static.Nodes) != 0 || len(inv.Dynamic.Pods) != 0 {
		t.Fatalf("partial timeout data unexpected: %+v", inv)
	}
	if len(inv.Missing) == 0 || inv.Missing[0].Resource != "nodes" || inv.Missing[0].Reason != "timeout" {
		t.Fatalf("missing = %+v", inv.Missing)
	}
	if strings.Contains(err.Error()+result.Summary, "deadline exceeded") || strings.Contains(result.Summary, "nodes: ") {
		t.Fatalf("error leaked raw detail: %v %q", err, result.Summary)
	}
	for _, evidence := range inv.Evidence {
		if evidence.Resource == "nodes" && evidence.Outcome != "timeout" {
			t.Fatalf("nodes evidence = %+v", evidence)
		}
	}
}

func TestK8sInventoryTimeoutBeforeAnyObservationReturnsClassifiedError(t *testing.T) {
	runner := &stubInventoryRunner{run: func(ctx context.Context, _ []string) ([]byte, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	input := normalInput()
	input.TimeoutMS = 10
	result, err := newTestInventoryHandler(runner).Handle(context.Background(), capapi.Request{Input: inputJSON(t, input)})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error must match DeadlineExceeded: %v", err)
	}
	var invErr *InventoryError
	if !errors.As(err, &invErr) || invErr.Code != "timeout" {
		t.Fatalf("classified error = %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusError || inv.Reason != "timeout" {
		t.Fatalf("status=%q reason=%q", inv.Status, inv.Reason)
	}
	if len(runner.calls) != 1 {
		t.Fatalf("calls after timeout = %d", len(runner.calls))
	}
}

func TestK8sInventoryMalformedResponsesAreExplicitPartialOrError(t *testing.T) {
	_, result, err := runNormal(t, func(responses map[string]stubResponse) {
		responses["/api/v1/nodes"] = stubResponse{output: `{"items":[RAW-MARKER-malformed`}
		responses["/api/v1/services"] = stubResponse{output: `{"metadata":{"continue":""}}`}
	})
	if err != nil {
		t.Fatalf("malformed single resource should be explicit partial, got error: %v", err)
	}
	inv := resultOf(t, result)
	if inv.Status != StatusPartial || inv.Reason != "malformed" || len(inv.Missing) != 2 {
		t.Fatalf("status=%q reason=%q missing=%+v", inv.Status, inv.Reason, inv.Missing)
	}
	for _, missing := range inv.Missing {
		if missing.Reason != "malformed" {
			t.Fatalf("missing = %+v", missing)
		}
	}
	if len(inv.Static.Nodes) != 0 || len(inv.Dynamic.Services) != 0 || len(inv.Dynamic.Pods) != 3 {
		t.Fatalf("malformed resources must be absent while valid ones remain: nodes=%d services=%d pods=%d", len(inv.Static.Nodes), len(inv.Dynamic.Services), len(inv.Dynamic.Pods))
	}
	raw, _ := json.Marshal(inv)
	if strings.Contains(string(raw)+result.Summary, "RAW-MARKER") {
		t.Fatalf("malformed raw body leaked")
	}

	badItems := &stubInventoryRunner{responses: func() map[string]stubResponse {
		responses := normalResponses()
		responses["/api/v1/pods"] = stubResponse{output: `{"items":"not-an-array"}`}
		responses["/version"] = stubResponse{output: `{"gitVersion":""}`}
		return responses
	}()}
	result2, err := newTestInventoryHandler(badItems).Handle(context.Background(), capapi.Request{Input: inputJSON(t, normalInput())})
	if err != nil {
		t.Fatalf("partial malformed should not be fatal: %v", err)
	}
	inv2 := resultOf(t, result2)
	if inv2.Status != StatusPartial || inv2.Reason != "malformed" || len(inv2.Missing) != 2 || len(inv2.Dynamic.Pods) != 0 || inv2.Static.Cluster.GitVersion != "unknown" {
		t.Fatalf("status=%q reason=%q missing=%+v pods=%d version=%q", inv2.Status, inv2.Reason, inv2.Missing, len(inv2.Dynamic.Pods), inv2.Static.Cluster.GitVersion)
	}

	allBad := &stubInventoryRunner{run: func(context.Context, []string) ([]byte, error) { return []byte("not-json RAW-MARKER"), nil }}
	result3, err := newTestInventoryHandler(allBad).Handle(context.Background(), capapi.Request{Input: inputJSON(t, normalInput())})
	var invErr *InventoryError
	if !errors.As(err, &invErr) || invErr.Code != "malformed" {
		t.Fatalf("all malformed err = %v", err)
	}
	if resultOf(t, result3).Status != StatusError || resultOf(t, result3).Reason != "malformed" {
		t.Fatalf("all malformed result = %+v", resultOf(t, result3))
	}
}

type recordingInventoryRegistry struct {
	handlers map[string]capapi.Handler
}

func (r *recordingInventoryRegistry) Register(id string, handler capapi.Handler) error {
	if r.handlers == nil {
		r.handlers = map[string]capapi.Handler{}
	}
	r.handlers[id] = handler
	return nil
}

func TestK8sInventoryRegisterRegistersReadOnlyCapability(t *testing.T) {
	registry := &recordingInventoryRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.handlers) != 1 || registry.handlers[CapabilityInventory] == nil {
		t.Fatalf("handlers = %+v", registry.handlers)
	}
	if CapabilityInventory != "cluster.k8s.inventory" {
		t.Fatalf("capability id = %q", CapabilityInventory)
	}
	// The registered production handler must fail closed before touching the ExecRunner:
	// no project_id, no credential_id, no runtime credential resolver, or raw path input.
	registered := registry.handlers[CapabilityInventory]
	bindingCases := []struct {
		input    string
		wantCode string
	}{
		{`{"project_id":"project-1"}`, "credential_id_required"},
		{`{"project_id":"project-1","credential_id":"cred-1"}`, "credential_binding_required"},
		{`{"project_id":"project-1","kubeconfig":"C:\\synthetic\\evil.yaml"}`, "untrusted_credential_input"},
		{`{"credential_id":"cred-1"}`, "project_id_required"},
	}
	for _, tc := range bindingCases {
		_, err := registered.Handle(context.Background(), capapi.Request{Input: json.RawMessage(tc.input)})
		var invErr *InventoryError
		if !errors.As(err, &invErr) || invErr.Code != tc.wantCode {
			t.Fatalf("registered handler input %s: err=%#v want=%q", tc.input, err, tc.wantCode)
		}
	}
}
