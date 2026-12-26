package backend

import (
	"strings"
)

type ganeshaExportListSnapshot struct {
	Version string                  `json:"version"`
	Release string                  `json:"release"`
	Exports []ganeshaExportSnapshot `json:"exports"`
}

type ganeshaExportSnapshot struct {
	ID         string   `json:"id"`
	Path       string   `json:"path"`
	Protocol   string   `json:"protocol"`
	Protocols  []string `json:"protocols"`
	Access     []string `json:"access"`
	AccessMode string   `json:"access_mode"`
	Enabled    *bool    `json:"enabled"`
}

type sambaShareListSnapshot struct {
	Version string               `json:"version"`
	Release string               `json:"release"`
	Shares  []sambaShareSnapshot `json:"shares"`
}

type sambaShareSnapshot struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Protocol   string   `json:"protocol"`
	Access     []string `json:"access"`
	AccessMode string   `json:"access_mode"`
	Enabled    *bool    `json:"enabled"`
}

// applyGaneshaExports normalizes ganesha.export.list. Export paths and raw
// access/client rules only feed opaque references and summary counts.
func (c *collector) applyGaneshaExports(obs resolvedObservation) {
	query := QueryGaneshaExportList
	if !obs.usable() {
		return
	}
	var raw ganeshaExportListSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if raw.Exports == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	version, versionOK := safeVersion(raw.Version)
	release, releaseOK := safeVersion(raw.Release)
	if !versionOK || !releaseOK {
		notePartial("missing_fields")
	}
	if len(raw.Exports) > c.maxEntities {
		raw.Exports = raw.Exports[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, export := range raw.Exports {
		key := strings.TrimSpace(export.ID)
		if key == "" {
			key = strings.TrimSpace(export.Path)
		}
		if key == "" {
			notePartial("missing_fields")
			continue
		}
		exportRef := opaqueRef("export", key)
		protocols, protocolsOK := normalizeNFSProtocols(export.Protocols, export.Protocol)
		if !protocolsOK {
			notePartial("missing_fields")
		}
		accessMode := normalizeAccessMode(export.AccessMode)
		if accessMode == "unknown" && export.Access != nil {
			accessMode = accessModeFromRules(export.Access)
		}
		if accessMode == "unknown" {
			notePartial("missing_fields")
		}
		var ruleCount *int
		if export.Access != nil {
			ruleCount = intPtr(len(export.Access))
		}
		c.addObject(Object{
			Type:        ObjectTypeGaneshaExport,
			ID:          objectID(ObjectTypeGaneshaExport, exportRef),
			Identity:    exportRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static: ExportStatic{
				Component:       "ganesha",
				PlatformVersion: version,
				ReleaseVersion:  release,
				Protocols:       protocols,
				AccessMode:      accessMode,
				AccessRuleCount: ruleCount,
			},
			Dynamic: ShareDynamic{Present: true, State: normalizedShareState(export.Enabled)},
		})
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}

// applySambaShares normalizes samba.share.list. Share names, client data, or
// access rules are never emitted; only opaque refs and summaries are output.
func (c *collector) applySambaShares(obs resolvedObservation) {
	query := QuerySambaShareList
	if !obs.usable() {
		return
	}
	var raw sambaShareListSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if raw.Shares == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	version, versionOK := safeVersion(raw.Version)
	release, releaseOK := safeVersion(raw.Release)
	if !versionOK || !releaseOK {
		notePartial("missing_fields")
	}
	if len(raw.Shares) > c.maxEntities {
		raw.Shares = raw.Shares[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, share := range raw.Shares {
		name := strings.TrimSpace(share.Name)
		if name == "" {
			notePartial("missing_fields")
			continue
		}
		shareRef := opaqueRef("share", name)
		shareKind := normalizeShareKind(share.Kind)
		if shareKind == "unknown" {
			notePartial("missing_fields")
		}
		protocol := normalizeSambaProtocol(share.Protocol)
		if protocol == "unknown" {
			notePartial("missing_fields")
		}
		accessMode := normalizeAccessMode(share.AccessMode)
		if accessMode == "unknown" && share.Access != nil {
			accessMode = accessModeFromRules(share.Access)
		}
		if accessMode == "unknown" {
			notePartial("missing_fields")
		}
		var ruleCount *int
		if share.Access != nil {
			ruleCount = intPtr(len(share.Access))
		}
		c.addObject(Object{
			Type:        ObjectTypeSambaShare,
			ID:          objectID(ObjectTypeSambaShare, shareRef),
			Identity:    shareRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static: SambaShareStatic{
				Component:       "samba",
				PlatformVersion: version,
				ReleaseVersion:  release,
				ShareKind:       shareKind,
				Protocol:        protocol,
				AccessMode:      accessMode,
				AccessRuleCount: ruleCount,
			},
			Dynamic: ShareDynamic{Present: true, State: normalizedShareState(share.Enabled)},
		})
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}
