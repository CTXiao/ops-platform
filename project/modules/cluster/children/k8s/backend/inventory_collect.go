package kubectl

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

// apiListEnvelope decodes only list metadata and raw items. Status objects,
// UIDs, resourceVersions, annotations and managedFields are never modeled.
type apiListEnvelope struct {
	Metadata struct {
		Continue string `json:"continue"`
	} `json:"metadata"`
	Items json.RawMessage `json:"items"`
}

type apiOwnerRef struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Controller *bool  `json:"controller"`
}

type apiObjectMeta struct {
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	Labels          map[string]string `json:"labels"`
	OwnerReferences []apiOwnerRef     `json:"ownerReferences"`
}

type apiNode struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		Unschedulable *bool `json:"unschedulable"`
	} `json:"spec"`
	Status struct {
		Conditions []struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		} `json:"conditions"`
		NodeInfo struct {
			Architecture     string `json:"architecture"`
			KubeletVersion   string `json:"kubeletVersion"`
			ContainerRuntime string `json:"containerRuntimeVersion"`
			OperatingSystem  string `json:"operatingSystem"`
		} `json:"nodeInfo"`
	} `json:"status"`
}

type apiNamespace struct {
	Metadata apiObjectMeta `json:"metadata"`
	Status   struct {
		Phase string `json:"phase"`
	} `json:"status"`
}

type apiDeployment struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		Replicas *int32 `json:"replicas"`
	} `json:"spec"`
	Status struct {
		ReadyReplicas     int32 `json:"readyReplicas"`
		AvailableReplicas int32 `json:"availableReplicas"`
		UpdatedReplicas   int32 `json:"updatedReplicas"`
	} `json:"status"`
}

type apiStatefulSet struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		Replicas *int32 `json:"replicas"`
	} `json:"spec"`
	Status struct {
		ReadyReplicas     int32 `json:"readyReplicas"`
		AvailableReplicas int32 `json:"availableReplicas"`
		CurrentReplicas   int32 `json:"currentReplicas"`
		UpdatedReplicas   int32 `json:"updatedReplicas"`
	} `json:"status"`
}

type apiDaemonSet struct {
	Metadata apiObjectMeta `json:"metadata"`
	Status   struct {
		DesiredNumberScheduled int32 `json:"desiredNumberScheduled"`
		NumberReady            int32 `json:"numberReady"`
		NumberAvailable        int32 `json:"numberAvailable"`
		UpdatedNumberScheduled int32 `json:"updatedNumberScheduled"`
		NumberMisscheduled     int32 `json:"numberMisscheduled"`
	} `json:"status"`
}

type apiPod struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		NodeName   string `json:"nodeName"`
		Containers []struct {
			Name  string `json:"name"`
			Image string `json:"image"`
		} `json:"containers"`
	} `json:"spec"`
	Status struct {
		Phase             string `json:"phase"`
		ContainerStatuses []struct {
			Name         string `json:"name"`
			Ready        bool   `json:"ready"`
			RestartCount int    `json:"restartCount"`
		} `json:"containerStatuses"`
	} `json:"status"`
}

type apiService struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		Type  string `json:"type"`
		Ports []struct {
			Name       string          `json:"name"`
			Port       int32           `json:"port"`
			TargetPort json.RawMessage `json:"targetPort"`
			Protocol   string          `json:"protocol"`
		} `json:"ports"`
	} `json:"spec"`
}

type apiPersistentVolume struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		Capacity                      map[string]string `json:"capacity"`
		AccessModes                   []string          `json:"accessModes"`
		PersistentVolumeReclaimPolicy string            `json:"persistentVolumeReclaimPolicy"`
		StorageClassName              string            `json:"storageClassName"`
		ClaimRef                      *struct {
			Namespace string `json:"namespace"`
			Name      string `json:"name"`
		} `json:"claimRef"`
	} `json:"spec"`
	Status struct {
		Phase string `json:"phase"`
	} `json:"status"`
}

type apiPersistentVolumeClaim struct {
	Metadata apiObjectMeta `json:"metadata"`
	Spec     struct {
		AccessModes      []string `json:"accessModes"`
		StorageClassName *string  `json:"storageClassName"`
		VolumeName       string   `json:"volumeName"`
		Resources        struct {
			Requests map[string]string `json:"requests"`
		} `json:"resources"`
	} `json:"spec"`
	Status struct {
		Phase    string            `json:"phase"`
		Capacity map[string]string `json:"capacity"`
	} `json:"status"`
}

type apiStorageClass struct {
	Metadata             apiObjectMeta `json:"metadata"`
	Provisioner          string        `json:"provisioner"`
	ReclaimPolicy        *string       `json:"reclaimPolicy"`
	VolumeBindingMode    *string       `json:"volumeBindingMode"`
	AllowVolumeExpansion *bool         `json:"allowVolumeExpansion"`
}

type stepOutcome struct {
	pages           int
	items           int
	failCode        string
	truncatedReason string
	cause           error
}

type inventoryStep struct {
	resource string
	run      func(*collector, *InventoryResult) stepOutcome
}

func inventorySteps() []inventoryStep {
	return []inventoryStep{
		{"version", collectVersion},
		{"nodes", collectNodes},
		{"namespaces", collectNamespaces},
		{"deployments", collectDeployments},
		{"statefulsets", collectStatefulSets},
		{"daemonsets", collectDaemonSets},
		{"pods", collectPods},
		{"services", collectServices},
		{"persistentvolumes", collectPersistentVolumes},
		{"persistentvolumeclaims", collectPersistentVolumeClaims},
		{"storageclasses", collectStorageClasses},
	}
}

func fetchList[T any](c *collector, basePath string) ([]T, stepOutcome) {
	items := make([]T, 0)
	out := stepOutcome{}
	cont := ""
	for page := 1; page <= c.limits.MaxPages; page++ {
		if code, cause := contextFailure(c.ctx); code != "" {
			out.failCode, out.cause = code, cause
			return items, out
		}
		rawPath := buildListPath(basePath, c.limits.PageLimit, cont)
		args := BaseArgs(c.kubeconfig, c.contextName)
		args = append(args, "get", "--raw="+rawPath)
		if err := validateInventoryArgs(args); err != nil {
			out.failCode = "command_rejected"
			return items, out
		}
		output, err := c.h.Runner.Run(c.ctx, args...)
		if err != nil {
			code := classifyRunnerError(err)
			out.failCode = code
			out.cause = causeForCode(code, c.ctx)
			return items, out
		}
		if int64(len(output)) > c.remaining() {
			out.failCode = "size_limit"
			return items, out
		}
		c.usedBytes += int64(len(output))
		var env apiListEnvelope
		if err := json.Unmarshal(output, &env); err != nil {
			out.failCode = "malformed"
			return items, out
		}
		if len(env.Items) == 0 || strings.TrimSpace(string(env.Items)) == "null" {
			out.failCode = "malformed"
			return items, out
		}
		var pageItems []T
		if err := json.Unmarshal(env.Items, &pageItems); err != nil {
			out.failCode = "malformed"
			return items, out
		}
		items = append(items, pageItems...)
		out.pages = page
		out.items = len(items)
		cont = env.Metadata.Continue
		if cont == "" {
			return items, out
		}
		if len(cont) > maxContinueLength || strings.ContainsAny(cont, "\r\n") {
			out.failCode = "malformed"
			return items, out
		}
		if page == c.limits.MaxPages {
			out.truncatedReason = "pagination_truncated"
			return items, out
		}
	}
	return items, out
}

func collectVersion(c *collector, inv *InventoryResult) stepOutcome {
	if code, cause := contextFailure(c.ctx); code != "" {
		return stepOutcome{failCode: code, cause: cause}
	}
	args := BaseArgs(c.kubeconfig, c.contextName)
	args = append(args, "get", "--raw=/version")
	if err := validateInventoryArgs(args); err != nil {
		return stepOutcome{failCode: "command_rejected"}
	}
	output, err := c.h.Runner.Run(c.ctx, args...)
	if err != nil {
		code := classifyRunnerError(err)
		return stepOutcome{failCode: code, cause: causeForCode(code, c.ctx)}
	}
	if int64(len(output)) > c.remaining() {
		return stepOutcome{failCode: "size_limit"}
	}
	c.usedBytes += int64(len(output))
	var version struct {
		GitVersion string `json:"gitVersion"`
		Platform   string `json:"platform"`
	}
	if err := json.Unmarshal(output, &version); err != nil || strings.TrimSpace(version.GitVersion) == "" {
		return stepOutcome{failCode: "malformed"}
	}
	inv.Static.Cluster.GitVersion = version.GitVersion
	if strings.TrimSpace(version.Platform) != "" {
		inv.Static.Cluster.Platform = version.Platform
	}
	return stepOutcome{pages: 1, items: 1}
}

func nonEmptyNames(names []string) bool {
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return false
		}
	}
	return true
}

func collectNodes(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiNode](c, "/api/v1/nodes")
	if len(items) > 0 {
		names := make([]string, 0, len(items))
		for _, item := range items {
			names = append(names, item.Metadata.Name)
		}
		if !nonEmptyNames(names) {
			out.failCode = "malformed"
			return out
		}
		applyNodes(inv, c.clusterID, items)
	}
	return out
}

func collectNamespaces(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiNamespace](c, "/api/v1/namespaces")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			phase := item.Status.Phase
			if strings.TrimSpace(phase) == "" {
				phase = "unknown"
			}
			inv.Dynamic.Namespaces = append(inv.Dynamic.Namespaces, NamespaceInventory{
				ID: namespacedObjectID("k8s_namespace", c.clusterID, "", item.Metadata.Name), ClusterID: c.clusterID, Name: item.Metadata.Name, Phase: phase,
			})
		}
	}
	return out
}

func collectDeployments(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiDeployment](c, "/apis/apps/v1/deployments")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			desired := int32(1)
			if item.Spec.Replicas != nil {
				desired = *item.Spec.Replicas
			}
			inv.Dynamic.Deployments = append(inv.Dynamic.Deployments, WorkloadReplicas{
				ID:        namespacedObjectID("k8s_deployment", c.clusterID, item.Metadata.Namespace, item.Metadata.Name),
				ClusterID: c.clusterID, Namespace: item.Metadata.Namespace, Name: item.Metadata.Name, Kind: "Deployment",
				Desired: desired, Ready: item.Status.ReadyReplicas, Available: item.Status.AvailableReplicas, Updated: item.Status.UpdatedReplicas,
			})
		}
	}
	return out
}

func collectStatefulSets(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiStatefulSet](c, "/apis/apps/v1/statefulsets")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			desired := int32(1)
			if item.Spec.Replicas != nil {
				desired = *item.Spec.Replicas
			}
			inv.Dynamic.StatefulSets = append(inv.Dynamic.StatefulSets, WorkloadReplicas{
				ID:        namespacedObjectID("k8s_statefulset", c.clusterID, item.Metadata.Namespace, item.Metadata.Name),
				ClusterID: c.clusterID, Namespace: item.Metadata.Namespace, Name: item.Metadata.Name, Kind: "StatefulSet",
				Desired: desired, Ready: item.Status.ReadyReplicas, Available: item.Status.AvailableReplicas, Updated: item.Status.UpdatedReplicas,
			})
		}
	}
	return out
}

func collectDaemonSets(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiDaemonSet](c, "/apis/apps/v1/daemonsets")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			inv.Dynamic.DaemonSets = append(inv.Dynamic.DaemonSets, DaemonSetReplicas{
				ID:        namespacedObjectID("k8s_daemonset", c.clusterID, item.Metadata.Namespace, item.Metadata.Name),
				ClusterID: c.clusterID, Namespace: item.Metadata.Namespace, Name: item.Metadata.Name,
				Desired: item.Status.DesiredNumberScheduled, Ready: item.Status.NumberReady, Available: item.Status.NumberAvailable,
				Updated: item.Status.UpdatedNumberScheduled, Misscheduled: item.Status.NumberMisscheduled,
			})
		}
	}
	return out
}

func collectPods(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiPod](c, "/api/v1/pods")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		applyPods(inv, c.clusterID, items)
	}
	return out
}

func collectServices(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiService](c, "/api/v1/services")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
			for _, port := range item.Spec.Ports {
				if !validTargetPort(port.TargetPort) {
					out.failCode = "malformed"
					return out
				}
			}
		}
		for _, item := range items {
			serviceType := strings.TrimSpace(item.Spec.Type)
			if serviceType == "" {
				serviceType = "ClusterIP"
			}
			ports := make([]ServicePort, 0, len(item.Spec.Ports))
			for _, port := range item.Spec.Ports {
				protocol := strings.TrimSpace(port.Protocol)
				if protocol == "" {
					protocol = "TCP"
				}
				ports = append(ports, ServicePort{Name: port.Name, Port: port.Port, TargetPort: decodeTargetPort(port.TargetPort), Protocol: protocol})
			}
			sort.Slice(ports, func(i, j int) bool {
				if ports[i].Port != ports[j].Port {
					return ports[i].Port < ports[j].Port
				}
				return ports[i].Name < ports[j].Name
			})
			inv.Dynamic.Services = append(inv.Dynamic.Services, ServiceInventory{
				ID:        namespacedObjectID("k8s_service", c.clusterID, item.Metadata.Namespace, item.Metadata.Name),
				ClusterID: c.clusterID, Namespace: item.Metadata.Namespace, Name: item.Metadata.Name, Type: serviceType, Ports: ports,
			})
		}
	}
	return out
}

func validTargetPort(raw json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return true
	}
	if _, err := strconv.ParseInt(trimmed, 10, 32); err == nil {
		return true
	}
	var text string
	return json.Unmarshal(raw, &text) == nil
}

func decodeTargetPort(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	if _, err := strconv.ParseInt(trimmed, 10, 32); err == nil {
		return trimmed
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return ""
}

func collectPersistentVolumes(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiPersistentVolume](c, "/api/v1/persistentvolumes")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			phase := strings.TrimSpace(item.Status.Phase)
			if phase == "" {
				phase = "unknown"
			}
			capacity := strings.TrimSpace(item.Spec.Capacity["storage"])
			if capacity == "" {
				capacity = "unknown"
			}
			reclaim := strings.TrimSpace(item.Spec.PersistentVolumeReclaimPolicy)
			if reclaim == "" {
				reclaim = "unknown"
			}
			pv := PersistentVolumeInventory{
				ID:        clusterScopedObjectID("k8s_persistentvolume", c.clusterID, item.Metadata.Name),
				ClusterID: c.clusterID, Name: item.Metadata.Name, Phase: phase, Capacity: capacity,
				AccessModes: nonNilStrings(item.Spec.AccessModes), ReclaimPolicy: reclaim,
				StorageClass: item.Spec.StorageClassName,
			}
			if item.Spec.ClaimRef != nil {
				pv.ClaimNamespace = item.Spec.ClaimRef.Namespace
				pv.ClaimName = item.Spec.ClaimRef.Name
			}
			inv.Dynamic.PersistentVolumes = append(inv.Dynamic.PersistentVolumes, pv)
		}
	}
	return out
}

func collectPersistentVolumeClaims(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiPersistentVolumeClaim](c, "/api/v1/persistentvolumeclaims")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" || strings.TrimSpace(item.Metadata.Namespace) == "" {
				out.failCode = "malformed"
				return out
			}
		}
		for _, item := range items {
			phase := strings.TrimSpace(item.Status.Phase)
			if phase == "" {
				phase = "unknown"
			}
			requested := strings.TrimSpace(item.Spec.Resources.Requests["storage"])
			if requested == "" {
				requested = "unknown"
			}
			capacity := strings.TrimSpace(item.Status.Capacity["storage"])
			if capacity == "" {
				capacity = "unknown"
			}
			storageClass := ""
			if item.Spec.StorageClassName != nil {
				storageClass = *item.Spec.StorageClassName
			}
			inv.Dynamic.PersistentVolumeClaims = append(inv.Dynamic.PersistentVolumeClaims, PersistentVolumeClaimInventory{
				ID:        namespacedObjectID("k8s_persistentvolumeclaim", c.clusterID, item.Metadata.Namespace, item.Metadata.Name),
				ClusterID: c.clusterID, Namespace: item.Metadata.Namespace, Name: item.Metadata.Name, Phase: phase,
				VolumeName: item.Spec.VolumeName, StorageClass: storageClass, RequestedStorage: requested, Capacity: capacity,
				AccessModes: nonNilStrings(item.Spec.AccessModes),
			})
		}
	}
	return out
}

func collectStorageClasses(c *collector, inv *InventoryResult) stepOutcome {
	items, out := fetchList[apiStorageClass](c, "/apis/storage.k8s.io/v1/storageclasses")
	if len(items) > 0 {
		for _, item := range items {
			if strings.TrimSpace(item.Metadata.Name) == "" {
				out.failCode = "malformed"
				return out
			}
			provisioner := strings.TrimSpace(item.Provisioner)
			if provisioner == "" {
				provisioner = "unknown"
			}
			reclaim := "unknown"
			if item.ReclaimPolicy != nil && strings.TrimSpace(*item.ReclaimPolicy) != "" {
				reclaim = strings.TrimSpace(*item.ReclaimPolicy)
			}
			mode := "unknown"
			if item.VolumeBindingMode != nil && strings.TrimSpace(*item.VolumeBindingMode) != "" {
				mode = strings.TrimSpace(*item.VolumeBindingMode)
			}
			expansion := false
			if item.AllowVolumeExpansion != nil {
				expansion = *item.AllowVolumeExpansion
			}
			inv.Static.StorageClasses = append(inv.Static.StorageClasses, StorageClassStatic{
				ID:        clusterScopedObjectID("k8s_storageclass", c.clusterID, item.Metadata.Name),
				ClusterID: c.clusterID, Name: item.Metadata.Name, Provisioner: provisioner, ReclaimPolicy: reclaim,
				VolumeBindingMode: mode, AllowVolumeExpansion: expansion,
			})
		}
	}
	return out
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	copyValues := append([]string(nil), values...)
	sort.Strings(copyValues)
	return copyValues
}
