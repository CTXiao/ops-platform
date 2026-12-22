package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// CapabilitySummary aggregates image usage across pods.
const CapabilitySummary = "cluster.k8s.image.summary"

// Input selects a cluster and optional namespace.
type Input struct {
	Kubeconfig string `json:"kubeconfig"`
	Context    string `json:"context"`
	Namespace  string `json:"namespace"`
	ClusterID  string `json:"cluster_id"`
}

// ImageSummary is one image with its usage.
type ImageSummary struct {
	Image string   `json:"image"`
	Count int      `json:"count"`
	Pods  []string `json:"pods"`
}

// SummaryHandler counts image usage from kubectl get pods -o json.
type SummaryHandler struct {
	Runner kubectl.Runner
}

func NewSummaryHandler(runner kubectl.Runner) *SummaryHandler {
	return &SummaryHandler{Runner: runner}
}

func (h *SummaryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("k8s image summary: runner is nil")
	}
	var input Input
	if len(strings.TrimSpace(string(request.Input))) != 0 {
		if err := json.Unmarshal(request.Input, &input); err != nil {
			return capapi.Result{}, fmt.Errorf("k8s image summary: invalid input: %w", err)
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
		return capapi.Result{}, fmt.Errorf("k8s image summary: %w", err)
	}
	pods, err := kubectl.ParsePods(output)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("k8s image summary: %w", err)
	}
	byImage := map[string]*ImageSummary{}
	for _, pod := range pods {
		seen := map[string]bool{}
		for _, container := range pod.Spec.Containers {
			if container.Image == "" || seen[container.Image] {
				continue
			}
			seen[container.Image] = true
			entry, ok := byImage[container.Image]
			if !ok {
				entry = &ImageSummary{Image: container.Image, Pods: []string{}}
				byImage[container.Image] = entry
			}
			entry.Count++
			entry.Pods = append(entry.Pods, pod.Metadata.Namespace+"/"+pod.Metadata.Name)
		}
	}
	rows := make([]ImageSummary, 0, len(byImage))
	for _, entry := range byImage {
		rows = append(rows, *entry)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Count != rows[j].Count {
			return rows[i].Count > rows[j].Count
		}
		return rows[i].Image < rows[j].Image
	})
	request.Report(100, "image summary collected")
	return capapi.Result{
		Output:  rows,
		Summary: fmt.Sprintf("images=%d pods=%d", len(rows), len(pods)),
	}, nil
}
