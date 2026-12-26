package kubectl

import (
	"sort"
	"strings"
)

func clusterObjectID(clusterID string) string { return "k8s_cluster:" + clusterID }

func clusterScopedObjectID(objectType, clusterID, name string) string {
	return objectType + ":" + clusterID + "/" + name
}

func namespacedObjectID(objectType, clusterID, namespace, name string) string {
	if namespace == "" {
		return clusterScopedObjectID(objectType, clusterID, name)
	}
	return objectType + ":" + clusterID + "/" + namespace + "/" + name
}

func nodeRoles(labels map[string]string) []string {
	const prefix = "node-role.kubernetes.io/"
	seen := map[string]bool{}
	roles := make([]string, 0)
	for key := range labels {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		role := strings.TrimSpace(strings.TrimPrefix(key, prefix))
		if role == "" || len(role) > 64 {
			continue
		}
		valid := true
		for _, r := range role {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' && r != '_' && r != '.' {
				valid = false
				break
			}
		}
		if valid && !seen[role] {
			seen[role] = true
			roles = append(roles, role)
		}
	}
	sort.Strings(roles)
	return roles
}

func fallbackUnknown(value string) string {
	if strings.TrimSpace(value) == "" {
		return "unknown"
	}
	return value
}

func applyNodes(inv *InventoryResult, clusterID string, items []apiNode) {
	for _, item := range items {
		name := item.Metadata.Name
		id := clusterScopedObjectID("k8s_node", clusterID, name)
		inv.Static.Nodes = append(inv.Static.Nodes, NodeStatic{
			ID: id, ClusterID: clusterID, Name: name,
			Roles:            nodeRoles(item.Metadata.Labels),
			Architecture:     fallbackUnknown(item.Status.NodeInfo.Architecture),
			KubeletVersion:   fallbackUnknown(item.Status.NodeInfo.KubeletVersion),
			ContainerRuntime: fallbackUnknown(item.Status.NodeInfo.ContainerRuntime),
			OperatingSystem:  fallbackUnknown(item.Status.NodeInfo.OperatingSystem),
		})
		ready := "unknown"
		conditions := make([]NodeCondition, 0, len(item.Status.Conditions))
		for _, condition := range item.Status.Conditions {
			if strings.TrimSpace(condition.Type) == "" {
				continue
			}
			status := condition.Status
			if status != "True" && status != "False" && status != "Unknown" {
				status = "unknown"
			}
			conditions = append(conditions, NodeCondition{Type: condition.Type, Status: status})
			if condition.Type == "Ready" {
				switch condition.Status {
				case "True", "False", "Unknown":
					ready = condition.Status
				default:
					ready = "unknown"
				}
			}
		}
		sort.Slice(conditions, func(i, j int) bool { return conditions[i].Type < conditions[j].Type })
		schedulable := true
		if item.Spec.Unschedulable != nil {
			schedulable = !*item.Spec.Unschedulable
		}
		inv.Dynamic.Nodes = append(inv.Dynamic.Nodes, NodeDynamic{
			ID: id, ClusterID: clusterID, Name: name, Ready: ready, Schedulable: schedulable, Conditions: conditions,
		})
	}
}

func controllerOwner(refs []apiOwnerRef) (string, string) {
	fallbackKind, fallbackName := "", ""
	for _, ref := range refs {
		if strings.TrimSpace(ref.Kind) == "" || strings.TrimSpace(ref.Name) == "" {
			continue
		}
		if ref.Controller != nil && *ref.Controller {
			return ref.Kind, ref.Name
		}
		if fallbackKind == "" {
			fallbackKind, fallbackName = ref.Kind, ref.Name
		}
	}
	return fallbackKind, fallbackName
}

func applyPods(inv *InventoryResult, clusterID string, items []apiPod) {
	for _, item := range items {
		name := item.Metadata.Name
		namespace := item.Metadata.Namespace
		id := namespacedObjectID("k8s_pod", clusterID, namespace, name)
		ownerKind, ownerName := controllerOwner(item.Metadata.OwnerReferences)
		staticContainers := make([]ContainerStatic, 0, len(item.Spec.Containers))
		for _, container := range item.Spec.Containers {
			staticContainers = append(staticContainers, ContainerStatic{Name: container.Name, Image: container.Image})
		}
		sort.Slice(staticContainers, func(i, j int) bool { return staticContainers[i].Name < staticContainers[j].Name })
		inv.Static.PodSpecs = append(inv.Static.PodSpecs, PodStatic{
			ID: id, ClusterID: clusterID, Namespace: namespace, Name: name,
			NodeName: item.Spec.NodeName, OwnerKind: ownerKind, OwnerName: ownerName, Containers: staticContainers,
		})
		statuses := map[string]struct {
			ready    bool
			restarts int
		}{}
		for _, status := range item.Status.ContainerStatuses {
			statuses[status.Name] = struct {
				ready    bool
				restarts int
			}{ready: status.Ready, restarts: status.RestartCount}
		}
		dynamicContainers := make([]ContainerDynamic, 0, len(item.Spec.Containers))
		readyCount, restartTotal := 0, 0
		for _, container := range item.Spec.Containers {
			entry := ContainerDynamic{Name: container.Name}
			if status, ok := statuses[container.Name]; ok {
				entry.Ready = status.ready
				entry.Restarts = status.restarts
				entry.StatusKnown = true
				if status.ready {
					readyCount++
				}
				restartTotal += status.restarts
			}
			dynamicContainers = append(dynamicContainers, entry)
		}
		sort.Slice(dynamicContainers, func(i, j int) bool { return dynamicContainers[i].Name < dynamicContainers[j].Name })
		phase := strings.TrimSpace(item.Status.Phase)
		if phase == "" {
			phase = "unknown"
		}
		inv.Dynamic.Pods = append(inv.Dynamic.Pods, PodDynamic{
			ID: id, ClusterID: clusterID, Namespace: namespace, Name: name, Phase: phase,
			Containers: dynamicContainers, ReadyContainers: readyCount, TotalContainers: len(item.Spec.Containers), TotalRestarts: restartTotal,
		})
	}
}

func finalizeInventory(inv *InventoryResult) {
	sort.Slice(inv.Static.Nodes, func(i, j int) bool { return inv.Static.Nodes[i].Name < inv.Static.Nodes[j].Name })
	sort.Slice(inv.Dynamic.Nodes, func(i, j int) bool { return inv.Dynamic.Nodes[i].Name < inv.Dynamic.Nodes[j].Name })
	sort.Slice(inv.Static.PodSpecs, func(i, j int) bool {
		if inv.Static.PodSpecs[i].Namespace != inv.Static.PodSpecs[j].Namespace {
			return inv.Static.PodSpecs[i].Namespace < inv.Static.PodSpecs[j].Namespace
		}
		return inv.Static.PodSpecs[i].Name < inv.Static.PodSpecs[j].Name
	})
	sort.Slice(inv.Dynamic.Pods, func(i, j int) bool {
		if inv.Dynamic.Pods[i].Namespace != inv.Dynamic.Pods[j].Namespace {
			return inv.Dynamic.Pods[i].Namespace < inv.Dynamic.Pods[j].Namespace
		}
		return inv.Dynamic.Pods[i].Name < inv.Dynamic.Pods[j].Name
	})
	sort.Slice(inv.Dynamic.Namespaces, func(i, j int) bool { return inv.Dynamic.Namespaces[i].Name < inv.Dynamic.Namespaces[j].Name })
	sort.Slice(inv.Dynamic.Deployments, func(i, j int) bool {
		return workloadKey(inv.Dynamic.Deployments[i].Namespace, inv.Dynamic.Deployments[i].Name) < workloadKey(inv.Dynamic.Deployments[j].Namespace, inv.Dynamic.Deployments[j].Name)
	})
	sort.Slice(inv.Dynamic.StatefulSets, func(i, j int) bool {
		return workloadKey(inv.Dynamic.StatefulSets[i].Namespace, inv.Dynamic.StatefulSets[i].Name) < workloadKey(inv.Dynamic.StatefulSets[j].Namespace, inv.Dynamic.StatefulSets[j].Name)
	})
	sort.Slice(inv.Dynamic.DaemonSets, func(i, j int) bool {
		return workloadKey(inv.Dynamic.DaemonSets[i].Namespace, inv.Dynamic.DaemonSets[i].Name) < workloadKey(inv.Dynamic.DaemonSets[j].Namespace, inv.Dynamic.DaemonSets[j].Name)
	})
	sort.Slice(inv.Dynamic.Services, func(i, j int) bool {
		return workloadKey(inv.Dynamic.Services[i].Namespace, inv.Dynamic.Services[i].Name) < workloadKey(inv.Dynamic.Services[j].Namespace, inv.Dynamic.Services[j].Name)
	})
	sort.Slice(inv.Dynamic.PersistentVolumes, func(i, j int) bool {
		return inv.Dynamic.PersistentVolumes[i].Name < inv.Dynamic.PersistentVolumes[j].Name
	})
	sort.Slice(inv.Dynamic.PersistentVolumeClaims, func(i, j int) bool {
		return workloadKey(inv.Dynamic.PersistentVolumeClaims[i].Namespace, inv.Dynamic.PersistentVolumeClaims[i].Name) < workloadKey(inv.Dynamic.PersistentVolumeClaims[j].Namespace, inv.Dynamic.PersistentVolumeClaims[j].Name)
	})
	sort.Slice(inv.Static.StorageClasses, func(i, j int) bool { return inv.Static.StorageClasses[i].Name < inv.Static.StorageClasses[j].Name })

	summary := InventorySummary{PodPhases: map[string]int{}, ServiceTypes: map[string]int{}}
	summary.Nodes = len(inv.Dynamic.Nodes)
	for _, node := range inv.Dynamic.Nodes {
		switch node.Ready {
		case "True":
			summary.NodesReady++
		case "False":
			summary.NodesNotReady++
		default:
			summary.NodesUnknown++
		}
	}
	summary.Namespaces = len(inv.Dynamic.Namespaces)
	summary.Deployments = len(inv.Dynamic.Deployments)
	for _, workload := range inv.Dynamic.Deployments {
		summary.WorkloadDesired += workload.Desired
		summary.WorkloadReady += workload.Ready
	}
	summary.StatefulSets = len(inv.Dynamic.StatefulSets)
	for _, workload := range inv.Dynamic.StatefulSets {
		summary.WorkloadDesired += workload.Desired
		summary.WorkloadReady += workload.Ready
	}
	summary.DaemonSets = len(inv.Dynamic.DaemonSets)
	for _, workload := range inv.Dynamic.DaemonSets {
		summary.WorkloadDesired += workload.Desired
		summary.WorkloadReady += workload.Ready
	}
	summary.Pods = len(inv.Dynamic.Pods)
	for _, pod := range inv.Dynamic.Pods {
		phase := pod.Phase
		if phase == "" {
			phase = "unknown"
		}
		summary.PodPhases[phase]++
		summary.PodRestarts += pod.TotalRestarts
	}
	summary.Services = len(inv.Dynamic.Services)
	for _, service := range inv.Dynamic.Services {
		summary.ServiceTypes[service.Type]++
	}
	summary.PersistentVolumes = len(inv.Dynamic.PersistentVolumes)
	for _, volume := range inv.Dynamic.PersistentVolumes {
		if volume.Phase == "Bound" {
			summary.PersistentVolumesBound++
		}
	}
	summary.PersistentVolumeClaims = len(inv.Dynamic.PersistentVolumeClaims)
	for _, claim := range inv.Dynamic.PersistentVolumeClaims {
		if claim.Phase == "Bound" {
			summary.PVCBound++
		}
	}
	summary.StorageClasses = len(inv.Static.StorageClasses)
	inv.Summary = summary

	inv.Relations = buildInventoryRelations(inv)
}

func workloadKey(namespace, name string) string { return namespace + "/" + name }

func buildInventoryRelations(inv *InventoryResult) []InventoryRelation {
	clusterID := inv.Static.Cluster.ClusterID
	clusterRef := inv.Static.Cluster.ID
	set := map[InventoryRelation]bool{}
	add := func(sourceType, sourceID, targetType, targetID, semantics string) {
		set[InventoryRelation{SourceType: sourceType, SourceID: sourceID, TargetType: targetType, TargetID: targetID, Semantics: semantics}] = true
	}
	nodeSet := map[string]bool{}
	for _, node := range inv.Static.Nodes {
		nodeSet[node.Name] = true
		add("k8s_cluster", clusterRef, "k8s_node", node.ID, "contains")
	}
	nsSet := map[string]bool{}
	for _, namespace := range inv.Dynamic.Namespaces {
		nsSet[namespace.Name] = true
		add("k8s_cluster", clusterRef, "k8s_namespace", namespace.ID, "contains")
	}
	workloads := map[string]map[string]bool{"k8s_deployment": {}, "k8s_statefulset": {}, "k8s_daemonset": {}}
	for _, workload := range inv.Dynamic.Deployments {
		workloads["k8s_deployment"][workloadKey(workload.Namespace, workload.Name)] = true
		if nsSet[workload.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", workload.Namespace), "k8s_deployment", workload.ID, "contains")
		}
	}
	for _, workload := range inv.Dynamic.StatefulSets {
		workloads["k8s_statefulset"][workloadKey(workload.Namespace, workload.Name)] = true
		if nsSet[workload.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", workload.Namespace), "k8s_statefulset", workload.ID, "contains")
		}
	}
	for _, workload := range inv.Dynamic.DaemonSets {
		workloads["k8s_daemonset"][workloadKey(workload.Namespace, workload.Name)] = true
		if nsSet[workload.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", workload.Namespace), "k8s_daemonset", workload.ID, "contains")
		}
	}
	for _, pod := range inv.Static.PodSpecs {
		if nsSet[pod.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", pod.Namespace), "k8s_pod", pod.ID, "contains")
		}
		if pod.NodeName != "" && nodeSet[pod.NodeName] {
			add("k8s_node", clusterScopedObjectID("k8s_node", clusterID, pod.NodeName), "k8s_pod", pod.ID, "runs")
		}
		ownerType, ok := map[string]string{"Deployment": "k8s_deployment", "StatefulSet": "k8s_statefulset", "DaemonSet": "k8s_daemonset"}[pod.OwnerKind]
		if ok && pod.OwnerName != "" && workloads[ownerType][workloadKey(pod.Namespace, pod.OwnerName)] {
			add(ownerType, namespacedObjectID(ownerType, clusterID, pod.Namespace, pod.OwnerName), "k8s_pod", pod.ID, "owns")
		}
	}
	for _, service := range inv.Dynamic.Services {
		if nsSet[service.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", service.Namespace), "k8s_service", service.ID, "contains")
		}
	}
	scSet := map[string]bool{}
	for _, storageClass := range inv.Static.StorageClasses {
		scSet[storageClass.Name] = true
		add("k8s_cluster", clusterRef, "k8s_storageclass", storageClass.ID, "contains")
	}
	pvSet := map[string]bool{}
	for _, volume := range inv.Dynamic.PersistentVolumes {
		pvSet[volume.Name] = true
		add("k8s_cluster", clusterRef, "k8s_persistentvolume", volume.ID, "contains")
		if volume.StorageClass != "" && scSet[volume.StorageClass] {
			add("k8s_persistentvolume", volume.ID, "k8s_storageclass", clusterScopedObjectID("k8s_storageclass", clusterID, volume.StorageClass), "uses_storage_class")
		}
	}
	pvcSet := map[string]bool{}
	for _, claim := range inv.Dynamic.PersistentVolumeClaims {
		pvcSet[workloadKey(claim.Namespace, claim.Name)] = true
		if nsSet[claim.Namespace] {
			add("k8s_namespace", namespacedObjectID("k8s_namespace", clusterID, "", claim.Namespace), "k8s_persistentvolumeclaim", claim.ID, "contains")
		}
		if claim.VolumeName != "" && pvSet[claim.VolumeName] {
			add("k8s_persistentvolumeclaim", claim.ID, "k8s_persistentvolume", clusterScopedObjectID("k8s_persistentvolume", clusterID, claim.VolumeName), "binds")
		}
		if claim.StorageClass != "" && scSet[claim.StorageClass] {
			add("k8s_persistentvolumeclaim", claim.ID, "k8s_storageclass", clusterScopedObjectID("k8s_storageclass", clusterID, claim.StorageClass), "uses_storage_class")
		}
	}
	for _, volume := range inv.Dynamic.PersistentVolumes {
		if volume.ClaimName != "" && volume.ClaimNamespace != "" && pvcSet[workloadKey(volume.ClaimNamespace, volume.ClaimName)] {
			add("k8s_persistentvolumeclaim", namespacedObjectID("k8s_persistentvolumeclaim", clusterID, volume.ClaimNamespace, volume.ClaimName), "k8s_persistentvolume", volume.ID, "binds")
		}
	}
	relations := make([]InventoryRelation, 0, len(set))
	for relation := range set {
		relations = append(relations, relation)
	}
	sort.Slice(relations, func(i, j int) bool {
		left, right := relations[i], relations[j]
		if left.SourceType != right.SourceType {
			return left.SourceType < right.SourceType
		}
		if left.SourceID != right.SourceID {
			return left.SourceID < right.SourceID
		}
		if left.TargetType != right.TargetType {
			return left.TargetType < right.TargetType
		}
		if left.TargetID != right.TargetID {
			return left.TargetID < right.TargetID
		}
		return left.Semantics < right.Semantics
	})
	return relations
}
