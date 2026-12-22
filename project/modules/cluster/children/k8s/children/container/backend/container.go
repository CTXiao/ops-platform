package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// CapabilityInfo lists containers with image, readiness and restart counts.
const CapabilityInfo = "cluster.k8s.container.info"

// Input selects a cluster and optional namespace.
type Input struct {
	Kubeconfig string `json:"kubeconfig"`
	Context    string `json:"context"`
	Namespace  string `json:"namespace"`
	ClusterID  string `json:"cluster_id"`
}

// ContainerInfo is one normalized container row.
type ContainerInfo struct {
	ClusterID string `json:"cluster_id"`
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Ready     bool   `json:"ready"`
	Restarts  int    `json:"restarts"`
}

// InfoHandler reads containers from kubectl get pods -o json.
type InfoHandler struct {
	Runner kubectl.Runner
}

func NewInfoHandler(runner kubectl.Runner) *InfoHandler {
	return &InfoHandler{Runner: runner}
}

func (h *InfoHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("k8s container info: runner is nil")
	}
	var input Input
	if len(strings.TrimSpace(string(request.Input))) != 0 {
		if err := json.Unmarshal(request.Input, &input); err != nil {
			return capapi.Result{}, fmt.Errorf("k8s container info: invalid input: %w", err)
		}
	}
	args := kubectl.BaseArgs(input.Kubeconfig, input.Context)
	args = append(args, "get", "pods", "-o", "json")
	if strings.TrimSpace(input.Namespace) != "" {
		args = append(args, "-n", input.Namespace)
	} else {
		args = append(args, "--all-namespaces")
	}
	request.Report(10, "listing pods")
	output, err := h.Runner.Run(ctx, args...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("k8s container info: %w", err)
	}
	pods, err := kubectl.ParsePods(output)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("k8s container info: %w", err)
	}
	rows := make([]ContainerInfo, 0)
	for _, pod := range pods {
		statuses := map[string]kubectl.ContainerStatus{}
		for _, status := range pod.Status.ContainerStatuses {
			statuses[status.Name] = status
		}
		for _, container := range pod.Spec.Containers {
			row := ContainerInfo{
				ClusterID: input.ClusterID,
				Namespace: pod.Metadata.Namespace,
				Pod:       pod.Metadata.Name,
				Name:      container.Name,
				Image:     container.Image,
			}
			if status, ok := statuses[container.Name]; ok {
				row.Ready = status.Ready
				row.Restarts = status.RestartCount
				if row.Image == "" {
					row.Image = status.Image
				}
			}
			rows = append(rows, row)
		}
	}
	request.Report(100, "container info collected")
	return capapi.Result{
		Output:  rows,
		Summary: fmt.Sprintf("containers=%d", len(rows)),
	}, nil
}
