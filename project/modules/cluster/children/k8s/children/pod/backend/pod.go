package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// CapabilityStatus lists pod status across namespaces.
const CapabilityStatus = "cluster.k8s.pod.status"

// Input selects a cluster and optional namespace.
type Input struct {
	Kubeconfig string `json:"kubeconfig"`
	Context    string `json:"context"`
	Namespace  string `json:"namespace"`
	ClusterID  string `json:"cluster_id"`
}

// PodStatus is one normalized pod row.
type PodStatus struct {
	ClusterID string `json:"cluster_id"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	Node      string `json:"node"`
	PodIP     string `json:"pod_ip"`
	Ready     int    `json:"ready"`
	Total     int    `json:"total"`
	Restarts  int    `json:"restarts"`
}

// StatusHandler reads pods with kubectl get pods -o json.
type StatusHandler struct {
	Runner kubectl.Runner
}

func NewStatusHandler(runner kubectl.Runner) *StatusHandler {
	return &StatusHandler{Runner: runner}
}

func (h *StatusHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("k8s pod status: runner is nil")
	}
	var input Input
	if len(strings.TrimSpace(string(request.Input))) == 0 {
		input = Input{}
	} else if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("k8s pod status: invalid input: %w", err)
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
		return capapi.Result{}, fmt.Errorf("k8s pod status: %w", err)
	}
	pods, err := kubectl.ParsePods(output)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("k8s pod status: %w", err)
	}
	rows := make([]PodStatus, 0, len(pods))
	notRunning := 0
	for _, pod := range pods {
		row := PodStatus{
			ClusterID: input.ClusterID,
			Namespace: pod.Metadata.Namespace,
			Name:      pod.Metadata.Name,
			Phase:     pod.Status.Phase,
			Node:      pod.Spec.NodeName,
			PodIP:     pod.Status.PodIP,
			Total:     len(pod.Spec.Containers),
		}
		for _, status := range pod.Status.ContainerStatuses {
			if status.Ready {
				row.Ready++
			}
			row.Restarts += status.RestartCount
		}
		if row.Phase != "Running" && row.Phase != "Succeeded" {
			notRunning++
		}
		rows = append(rows, row)
	}
	request.Report(100, "pod status collected")
	return capapi.Result{
		Output:  rows,
		Summary: fmt.Sprintf("pods=%d not_running=%d", len(rows), notRunning),
	}, nil
}
