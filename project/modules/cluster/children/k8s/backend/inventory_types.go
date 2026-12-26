package kubectl

// Inventory capability IDs and normalized result model for read-only Kubernetes
// resource collection. The model never carries raw API responses, UIDs, IPs,
// Secret values, ConfigMap data, Pod logs or environment variables.

const (
	// CapabilityInventory is the read-only Kubernetes inventory capability.
	CapabilityInventory = "cluster.k8s.inventory"

	// StatusOK means every whitelisted resource was observed completely.
	StatusOK = "ok"
	// StatusPartial means some resources were observed and some are missing or truncated.
	StatusPartial = "partial"
	// StatusError means no resource could be observed.
	StatusError = "error"

	// CredentialTypeKubeconfig is the module-owned server-bound read-only
	// kubeconfig reference credential type declared in module.json.
	CredentialTypeKubeconfig = "k8s_kubeconfig_readonly"
)

// InventoryInput selects the kubeconfig reference and bounded collection limits.
type InventoryInput struct {
	ProjectID    string `json:"project_id"`
	CredentialID string `json:"credential_id"`
	// Kubeconfig and KubeconfigEnv are retained only to reject untrusted
	// caller-supplied paths/environment names; they are not declared inputs.
	Kubeconfig    string `json:"kubeconfig"`
	KubeconfigEnv string `json:"kubeconfig_env"`
	Context       string `json:"context"`
	ClusterID     string `json:"cluster_id"`
	PageLimit     int    `json:"page_limit"`
	MaxPages      int    `json:"max_pages"`
	MaxBytes      int64  `json:"max_bytes"`
	TimeoutMS     int    `json:"timeout_ms"`
}

// InventoryLimits are the effective bounded limits applied to one collection.
type InventoryLimits struct {
	PageLimit int   `json:"page_limit"`
	MaxPages  int   `json:"max_pages"`
	MaxBytes  int64 `json:"max_bytes"`
	TimeoutMS int   `json:"timeout_ms"`
}

// MissingResource records an explicitly degraded resource or page window.
type MissingResource struct {
	Resource string `json:"resource"`
	Reason   string `json:"reason"`
	Observed int    `json:"observed,omitempty"`
}

// InventoryEvidence is a safe per-resource observation summary; it never
// contains raw responses, kubeconfig data, UIDs, IPs or error bodies.
type InventoryEvidence struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
	Resource   string `json:"resource"`
	ObservedAt string `json:"observed_at"`
	Outcome    string `json:"outcome"`
	Items      int    `json:"items"`
	Pages      int    `json:"pages"`
}

// ClusterStatic is the statically identified cluster entry.
type ClusterStatic struct {
	ID         string `json:"id"`
	ClusterID  string `json:"cluster_id"`
	GitVersion string `json:"git_version"`
	Platform   string `json:"platform"`
}

// NodeStatic holds node fields that describe configuration rather than health.
type NodeStatic struct {
	ID               string   `json:"id"`
	ClusterID        string   `json:"cluster_id"`
	Name             string   `json:"name"`
	Roles            []string `json:"roles"`
	Architecture     string   `json:"architecture"`
	KubeletVersion   string   `json:"kubelet_version"`
	ContainerRuntime string   `json:"container_runtime"`
	OperatingSystem  string   `json:"operating_system"`
}

// NodeCondition is one observed node condition without free-form messages.
type NodeCondition struct {
	Type   string `json:"type"`
	Status string `json:"status"`
}

// NodeDynamic holds node readiness and scheduling state.
type NodeDynamic struct {
	ID          string          `json:"id"`
	ClusterID   string          `json:"cluster_id"`
	Name        string          `json:"name"`
	Ready       string          `json:"ready"`
	Schedulable bool            `json:"schedulable"`
	Conditions  []NodeCondition `json:"conditions"`
}

// ContainerStatic is a declared container image reference.
type ContainerStatic struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// PodStatic is the declared part of a pod (no environment or volumes).
type PodStatic struct {
	ID         string            `json:"id"`
	ClusterID  string            `json:"cluster_id"`
	Namespace  string            `json:"namespace"`
	Name       string            `json:"name"`
	NodeName   string            `json:"node_name,omitempty"`
	OwnerKind  string            `json:"owner_kind,omitempty"`
	OwnerName  string            `json:"owner_name,omitempty"`
	Containers []ContainerStatic `json:"containers"`
}

// ContainerDynamic is one container's runtime readiness and restart count.
type ContainerDynamic struct {
	Name        string `json:"name"`
	Ready       bool   `json:"ready"`
	Restarts    int    `json:"restarts"`
	StatusKnown bool   `json:"status_known"`
}

// PodDynamic is the observed part of a pod.
type PodDynamic struct {
	ID              string             `json:"id"`
	ClusterID       string             `json:"cluster_id"`
	Namespace       string             `json:"namespace"`
	Name            string             `json:"name"`
	Phase           string             `json:"phase"`
	Containers      []ContainerDynamic `json:"containers"`
	ReadyContainers int                `json:"ready_containers"`
	TotalContainers int                `json:"total_containers"`
	TotalRestarts   int                `json:"total_restarts"`
}

// NamespaceInventory is one observed namespace.
type NamespaceInventory struct {
	ID        string `json:"id"`
	ClusterID string `json:"cluster_id"`
	Name      string `json:"name"`
	Phase     string `json:"phase"`
}

// WorkloadReplicas is the replica summary of a Deployment or StatefulSet.
type WorkloadReplicas struct {
	ID        string `json:"id"`
	ClusterID string `json:"cluster_id"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Desired   int32  `json:"desired"`
	Ready     int32  `json:"ready"`
	Available int32  `json:"available"`
	Updated   int32  `json:"updated"`
}

// DaemonSetReplicas is the replica summary of a DaemonSet.
type DaemonSetReplicas struct {
	ID           string `json:"id"`
	ClusterID    string `json:"cluster_id"`
	Namespace    string `json:"namespace"`
	Name         string `json:"name"`
	Desired      int32  `json:"desired"`
	Ready        int32  `json:"ready"`
	Available    int32  `json:"available"`
	Updated      int32  `json:"updated"`
	Misscheduled int32  `json:"misscheduled"`
}

// ServicePort is one normalized service port without any address fields.
type ServicePort struct {
	Name       string `json:"name,omitempty"`
	Port       int32  `json:"port"`
	TargetPort string `json:"target_port,omitempty"`
	Protocol   string `json:"protocol"`
}

// ServiceInventory is one observed service type and its ports.
type ServiceInventory struct {
	ID        string        `json:"id"`
	ClusterID string        `json:"cluster_id"`
	Namespace string        `json:"namespace"`
	Name      string        `json:"name"`
	Type      string        `json:"type"`
	Ports     []ServicePort `json:"ports"`
}

// PersistentVolumeInventory is one observed PV phase and capacity.
type PersistentVolumeInventory struct {
	ID             string   `json:"id"`
	ClusterID      string   `json:"cluster_id"`
	Name           string   `json:"name"`
	Phase          string   `json:"phase"`
	Capacity       string   `json:"capacity"`
	AccessModes    []string `json:"access_modes"`
	ReclaimPolicy  string   `json:"reclaim_policy"`
	StorageClass   string   `json:"storage_class,omitempty"`
	ClaimNamespace string   `json:"claim_namespace,omitempty"`
	ClaimName      string   `json:"claim_name,omitempty"`
}

// PersistentVolumeClaimInventory is one observed PVC binding and capacity.
type PersistentVolumeClaimInventory struct {
	ID               string   `json:"id"`
	ClusterID        string   `json:"cluster_id"`
	Namespace        string   `json:"namespace"`
	Name             string   `json:"name"`
	Phase            string   `json:"phase"`
	VolumeName       string   `json:"volume_name,omitempty"`
	StorageClass     string   `json:"storage_class,omitempty"`
	RequestedStorage string   `json:"requested_storage"`
	Capacity         string   `json:"capacity"`
	AccessModes      []string `json:"access_modes"`
}

// StorageClassStatic is the non-sensitive summary of a StorageClass; parameters
// and annotations are deliberately never decoded or output.
type StorageClassStatic struct {
	ID                   string `json:"id"`
	ClusterID            string `json:"cluster_id"`
	Name                 string `json:"name"`
	Provisioner          string `json:"provisioner"`
	ReclaimPolicy        string `json:"reclaim_policy"`
	VolumeBindingMode    string `json:"volume_binding_mode"`
	AllowVolumeExpansion bool   `json:"allow_volume_expansion"`
}

// StaticInventory holds configuration/version fields separated from runtime state.
type StaticInventory struct {
	Cluster        ClusterStatic        `json:"cluster"`
	Nodes          []NodeStatic         `json:"nodes"`
	PodSpecs       []PodStatic          `json:"pod_specs"`
	StorageClasses []StorageClassStatic `json:"storage_classes"`
}

// DynamicInventory holds runtime state and summaries.
type DynamicInventory struct {
	Nodes                  []NodeDynamic                    `json:"nodes"`
	Namespaces             []NamespaceInventory             `json:"namespaces"`
	Deployments            []WorkloadReplicas               `json:"deployments"`
	StatefulSets           []WorkloadReplicas               `json:"stateful_sets"`
	DaemonSets             []DaemonSetReplicas              `json:"daemon_sets"`
	Pods                   []PodDynamic                     `json:"pods"`
	Services               []ServiceInventory               `json:"services"`
	PersistentVolumes      []PersistentVolumeInventory      `json:"persistent_volumes"`
	PersistentVolumeClaims []PersistentVolumeClaimInventory `json:"persistent_volume_claims"`
}

// InventorySummary aggregates observed counts without raw identifiers.
type InventorySummary struct {
	Nodes                  int            `json:"nodes"`
	NodesReady             int            `json:"nodes_ready"`
	NodesNotReady          int            `json:"nodes_not_ready"`
	NodesUnknown           int            `json:"nodes_unknown"`
	Namespaces             int            `json:"namespaces"`
	Deployments            int            `json:"deployments"`
	StatefulSets           int            `json:"stateful_sets"`
	DaemonSets             int            `json:"daemon_sets"`
	WorkloadDesired        int32          `json:"workload_desired"`
	WorkloadReady          int32          `json:"workload_ready"`
	Pods                   int            `json:"pods"`
	PodPhases              map[string]int `json:"pod_phases"`
	PodRestarts            int            `json:"pod_restarts"`
	Services               int            `json:"services"`
	ServiceTypes           map[string]int `json:"service_types"`
	PersistentVolumes      int            `json:"persistent_volumes"`
	PersistentVolumesBound int            `json:"persistent_volumes_bound"`
	PersistentVolumeClaims int            `json:"persistent_volume_claims"`
	PVCBound               int            `json:"pvc_bound"`
	StorageClasses         int            `json:"storage_classes"`
}

// InventoryRelation is one normalized edge between observed objects.
type InventoryRelation struct {
	SourceType string `json:"source_type"`
	SourceID   string `json:"source_id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Semantics  string `json:"semantics"`
}

// InventoryResult is the normalized read-only inventory returned by the capability.
type InventoryResult struct {
	Status      string              `json:"status"`
	Reason      string              `json:"reason,omitempty"`
	CollectedAt string              `json:"collected_at"`
	Static      StaticInventory     `json:"static"`
	Dynamic     DynamicInventory    `json:"dynamic"`
	Summary     InventorySummary    `json:"summary"`
	Limits      InventoryLimits     `json:"limits"`
	Truncated   bool                `json:"truncated,omitempty"`
	Missing     []MissingResource   `json:"missing,omitempty"`
	Relations   []InventoryRelation `json:"relations"`
	Evidence    []InventoryEvidence `json:"evidence"`
}

// InventoryError is a classified, sanitized failure. Its message never embeds
// raw runner errors, stderr, kubeconfig paths or API responses.
type InventoryError struct {
	Code     string
	Resource string
	cause    error
}

func (e *InventoryError) Error() string {
	if e.Resource != "" {
		return "k8s inventory: " + e.Code + " (" + e.Resource + ")"
	}
	return "k8s inventory: " + e.Code
}

// Unwrap exposes only context sentinel causes so callers can use errors.Is.
func (e *InventoryError) Unwrap() error { return e.cause }
