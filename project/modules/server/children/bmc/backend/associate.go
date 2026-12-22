package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
)

// CapabilityAssociate is the BMC-to-host association capability ID.
const CapabilityAssociate = "server.bmc.associate"

// AssociateInput is the module input for one association.
type AssociateInput struct {
	SourceAssetID string         `json:"source_asset_id"`
	TargetAssetID string         `json:"target_asset_id"`
	Kind          string         `json:"kind"`
	Evidence      map[string]any `json:"evidence"`
}

// AssociateHandler links two existing assets with audit evidence.
type AssociateHandler struct {
	Storage storage.Store
}

func NewAssociateHandler(objectStore storage.Store) *AssociateHandler {
	return &AssociateHandler{Storage: objectStore}
}

func (h *AssociateHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Storage == nil {
		return capapi.Result{}, fmt.Errorf("bmc associate: storage is nil")
	}
	if strings.TrimSpace(request.ExecutionID) == "" {
		return capapi.Result{}, fmt.Errorf("bmc associate: execution_id is required for audit")
	}
	if len(bytes.TrimSpace(request.Input)) == 0 {
		return capapi.Result{}, fmt.Errorf("bmc associate: input is required")
	}
	var input AssociateInput
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("bmc associate: invalid input: %w", err)
	}
	input.SourceAssetID = strings.TrimSpace(input.SourceAssetID)
	input.TargetAssetID = strings.TrimSpace(input.TargetAssetID)
	input.Kind = strings.TrimSpace(input.Kind)
	if input.SourceAssetID == "" || input.TargetAssetID == "" || input.Kind == "" {
		return capapi.Result{}, fmt.Errorf("bmc associate: source_asset_id, target_asset_id and kind are required")
	}
	request.Report(10, "validating assets")
	if _, err := h.Storage.GetAsset(context.Background(), input.SourceAssetID); err != nil {
		return capapi.Result{}, assetError("source", input.SourceAssetID, err)
	}
	if _, err := h.Storage.GetAsset(context.Background(), input.TargetAssetID); err != nil {
		return capapi.Result{}, assetError("target", input.TargetAssetID, err)
	}
	association := storage.Association{
		ID:          associationID(input),
		SourceID:    input.SourceAssetID,
		TargetID:    input.TargetAssetID,
		Kind:        input.Kind,
		Evidence:    input.Evidence,
		ExecutionID: request.ExecutionID,
		ActionID:    request.ActionID,
		CreatedAt:   time.Now().UTC(),
	}
	request.Report(50, "writing association")
	if err := h.Storage.UpsertAssociation(context.Background(), association); err != nil {
		return capapi.Result{}, fmt.Errorf("bmc associate: %w", err)
	}
	request.Report(100, "association written")
	return capapi.Result{
		Output:  association,
		Summary: fmt.Sprintf("associated %s -> %s kind=%s", input.SourceAssetID, input.TargetAssetID, input.Kind),
	}, nil
}

// associationID is deterministic per (source, target, kind) so re-associating the
// same pair updates one row instead of creating duplicates.
func associationID(input AssociateInput) string {
	sum := sha256.Sum256([]byte(input.SourceAssetID + "|" + input.TargetAssetID + "|" + input.Kind))
	return "assoc-" + hex.EncodeToString(sum[:8])
}

func assetError(role, id string, err error) error {
	if errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("bmc associate: %s asset %q not found", role, id)
	}
	return fmt.Errorf("bmc associate: read %s asset %q: %w", role, id, err)
}
