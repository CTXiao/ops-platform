// Package backend is a template for externally imported capability packs.
package backend

import (
	"context"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityEcho is the sample capability ID.
const CapabilityEcho = "example.echo"

type echoHandler struct{}

func (echoHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	request.Report(50, "echo")
	return capapi.Result{Output: string(request.Input), Summary: "echo"}, nil
}

// Register registers the sample capability; external packs use the same contract.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityEcho, echoHandler{})
}
