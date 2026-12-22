// Package kubectl runs kubectl with JSON output and parses the shared shapes
// used by the Kubernetes capability modules.
package kubectl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Runner executes one kubectl invocation.
type Runner interface {
	Run(ctx context.Context, args ...string) ([]byte, error)
}

// ExecRunner runs the real kubectl binary.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "kubectl", args...)
	output, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("kubectl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("kubectl %s: %w", strings.Join(args, " "), err)
	}
	return output, nil
}

// Container is one container declared in a pod spec.
type Container struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// ContainerStatus is one container runtime status.
type ContainerStatus struct {
	Name         string `json:"name"`
	Image        string `json:"image"`
	Ready        bool   `json:"ready"`
	RestartCount int    `json:"restartCount"`
}

// Pod is the subset of a pod object the capabilities read.
type Pod struct {
	Metadata struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	} `json:"metadata"`
	Spec struct {
		NodeName   string      `json:"nodeName"`
		Containers []Container `json:"containers"`
	} `json:"spec"`
	Status struct {
		Phase             string            `json:"phase"`
		PodIP             string            `json:"podIP"`
		ContainerStatuses []ContainerStatus `json:"containerStatuses"`
	} `json:"status"`
}

// PodList is a kubectl get pods -o json payload.
type PodList struct {
	Items []Pod `json:"items"`
}

// ParsePods decodes kubectl get pods -o json output.
func ParsePods(output []byte) ([]Pod, error) {
	var list PodList
	if err := json.Unmarshal(output, &list); err != nil {
		return nil, fmt.Errorf("kubectl: invalid pod list: %w", err)
	}
	if list.Items == nil {
		list.Items = []Pod{}
	}
	return list.Items, nil
}

// BaseArgs builds connection flags shared by every call.
func BaseArgs(kubeconfig, contextName string) []string {
	args := make([]string, 0, 4)
	if strings.TrimSpace(kubeconfig) != "" {
		args = append(args, "--kubeconfig", kubeconfig)
	}
	if strings.TrimSpace(contextName) != "" {
		args = append(args, "--context", contextName)
	}
	return args
}
