package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
	landingapi "ops-platform/platform/core/api/landing"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/runtime"
)

const landingFreshWindow = 24 * time.Hour

// WithLanding enables project landing evidence, matching and candidate endpoints.
func WithLanding(repo landingapi.Repository) Option {
	return func(s *Server) { s.Landing = repo }
}

type LandingReadiness struct {
	Credentials int  `json:"credentials"`
	Targets     int  `json:"targets"`
	Configured  bool `json:"configured"`
}

type LandingCounts struct {
	Evidence  int `json:"evidence"`
	Pending   int `json:"pending"`
	Unmatched int `json:"unmatched"`
	Confirmed int `json:"confirmed"`
	Rejected  int `json:"rejected"`
}

type LandingDomain struct {
	ObjectType string `json:"object_type"`
	Title      string `json:"title"`
	ModuleID   string `json:"module_id,omitempty"`
	Confirmed  int    `json:"confirmed"`
	Landed     int    `json:"landed"`
	Stale      int    `json:"stale"`
	Drifted    int    `json:"drifted"`
	Missing    int    `json:"missing"`
	Status     string `json:"status"`
}

type LandingOverview struct {
	Project   storage.Asset    `json:"project"`
	Status    string           `json:"status"`
	Readiness LandingReadiness `json:"readiness"`
	Counts    LandingCounts    `json:"counts"`
	Domains   []LandingDomain  `json:"domains"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type CandidateView struct {
	landingapi.Candidate
	State   string `json:"state"`
	AssetID string `json:"asset_id,omitempty"`
}

type ProjectSummary struct {
	Project   storage.Asset    `json:"project"`
	Status    string           `json:"status"`
	Readiness LandingReadiness `json:"readiness"`
	Counts    LandingCounts    `json:"counts"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type landingSnapshot struct {
	overview   LandingOverview
	candidates []CandidateView
}

func newActivityID(prefix string) string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err == nil {
		return prefix + "-" + hex.EncodeToString(buf)
	}
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func (s *Server) matchDeclarations() []landingapi.MatchDecl {
	decls := make([]landingapi.MatchDecl, 0)
	for _, node := range s.enabledNodes() {
		for _, objectType := range node.ObjectTypes {
			if objectType.Match == nil || len(objectType.Match.Signals) == 0 {
				continue
			}
			decls = append(decls, landingapi.MatchDecl{ObjectType: objectType.Name, DisplayName: objectType.DisplayName, ModuleID: node.ID, Signals: objectType.Match.Signals})
		}
	}
	return decls
}

func (s *Server) landingSnapshot(ctx context.Context, projectID string, now time.Time) (*landingSnapshot, error) {
	if s.Landing == nil {
		return nil, errors.New("landing storage is not configured")
	}
	project, err := s.requireProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	evidence, err := s.Landing.ListEvidence(ctx, projectID)
	if err != nil {
		return nil, err
	}
	candidates, err := s.Landing.ListCandidates(ctx, projectID)
	if err != nil {
		return nil, err
	}
	assets, err := s.projectAssets(ctx, projectID)
	if err != nil {
		return nil, err
	}
	readiness := LandingReadiness{}
	if s.Access != nil {
		credentials, accessErr := s.Access.ListCredentials(ctx, projectID, s.credentialTypes())
		if accessErr != nil {
			return nil, accessErr
		}
		ranges, accessErr := s.Access.ListRanges(ctx, projectID)
		if accessErr != nil {
			return nil, accessErr
		}
		readiness.Credentials, readiness.Targets = len(credentials), len(ranges)
		for _, credential := range credentials {
			if len(credential.RangeIDs) > 0 {
				readiness.Configured = true
				break
			}
		}
		readiness.Configured = readiness.Configured && readiness.Credentials > 0 && readiness.Targets > 0
	} else {
		for _, asset := range assets {
			switch asset.ObjectType {
			case "credential":
				readiness.Credentials++
			case "target":
				readiness.Targets++
			}
		}
		readiness.Configured = readiness.Credentials > 0 && readiness.Targets > 0
	}
	counts := LandingCounts{Evidence: len(evidence)}
	decls := s.matchDeclarations()
	signalByType := map[string][]string{}
	moduleByType := map[string]string{}
	for _, decl := range decls {
		signalByType[decl.ObjectType] = landingapi.NormalizeSignals(decl.Signals)
		moduleByType[decl.ObjectType] = decl.ModuleID
	}
	domains := map[string]*LandingDomain{}
	views := make([]CandidateView, 0, len(candidates))
	for _, candidate := range candidates {
		view := CandidateView{Candidate: candidate, State: candidate.Status}
		switch candidate.Status {
		case landingapi.CandidateStatus:
			counts.Pending++
		case landingapi.UnmatchedStatus:
			counts.Unmatched++
		case landingapi.ConfirmedStatus:
			counts.Confirmed++
		case landingapi.RejectedStatus:
			counts.Rejected++
		}
		if candidate.Status == landingapi.ConfirmedStatus {
			view.State = s.confirmedState(candidate, assets, signalByType, now)
			if resource := confirmedResource(candidate, assets); resource != nil {
				view.AssetID = resource.ID
			}
			domain := domains[candidate.ObjectType]
			if domain == nil {
				domain = &LandingDomain{ObjectType: candidate.ObjectType, Title: candidate.Title, ModuleID: moduleByType[candidate.ObjectType]}
				domains[candidate.ObjectType] = domain
			}
			if domain.Title == "" {
				domain.Title = candidate.ObjectType
			}
			switch view.State {
			case "confirmed":
				domain.Confirmed++
			case "landed":
				domain.Landed++
			case "stale":
				domain.Stale++
			case "drifted":
				domain.Drifted++
			case "missing":
				domain.Missing++
			}
		}
		views = append(views, view)
	}
	domainList := make([]LandingDomain, 0, len(domains))
	for _, domain := range domains {
		if domain.Stale+domain.Drifted+domain.Missing > 0 {
			domain.Status = "updating"
		} else if domain.Landed > 0 {
			domain.Status = "landing"
		} else {
			domain.Status = "confirmed"
		}
		domainList = append(domainList, *domain)
	}
	sort.Slice(domainList, func(i, j int) bool { return domainList[i].ObjectType < domainList[j].ObjectType })
	status := "landed"
	switch {
	case !readiness.Configured:
		status = "initialization"
	case len(evidence) == 0:
		status = "seeding"
	case counts.Pending > 0 || counts.Unmatched > 0 || counts.Confirmed == 0:
		status = "discovering"
	default:
		attention := false
		waiting := false
		for _, domain := range domainList {
			if domain.Stale+domain.Drifted+domain.Missing > 0 {
				attention = true
			}
			if domain.Landed > 0 {
				waiting = true
			}
		}
		if attention {
			status = "updating"
		} else if waiting {
			status = "landing"
		}
	}
	snapshot := &landingSnapshot{candidates: views}
	snapshot.overview = LandingOverview{Project: *project, Status: status, Readiness: readiness, Counts: counts, Domains: domainList, UpdatedAt: now.UTC()}
	return snapshot, nil
}

func confirmedResource(candidate landingapi.Candidate, assets []storage.Asset) *storage.Asset {
	for index := range assets {
		asset := &assets[index]
		if asset.ObjectType != candidate.ObjectType {
			continue
		}
		if asset.Labels["landing_candidate_id"] == candidate.ID || strings.EqualFold(asset.IdentityKey, candidate.Address) {
			return asset
		}
	}
	return nil
}

func (s *Server) confirmedState(candidate landingapi.Candidate, assets []storage.Asset, signalByType map[string][]string, now time.Time) string {
	resource := confirmedResource(candidate, assets)
	if resource == nil {
		return "missing"
	}
	signalSet := map[string]bool{}
	for _, signal := range candidate.Signals {
		signalSet[signal] = true
	}
	declared, hasDecl := signalByType[candidate.ObjectType]
	if hasDecl {
		overlap := false
		for _, signal := range declared {
			if signalSet[signal] {
				overlap = true
				break
			}
		}
		if !overlap {
			return "drifted"
		}
	}
	latest := candidate.LastObservedAt
	if resource.LastSeenAt.After(latest) {
		latest = resource.LastSeenAt
	}
	if latest.IsZero() || now.Sub(latest) > landingFreshWindow {
		return "stale"
	}
	for _, asset := range assets {
		if asset.ObjectType != "baseline" {
			continue
		}
		if asset.Labels["object_id"] == resource.ID || asset.IdentityKey == resource.ID {
			return "confirmed"
		}
	}
	return "landed"
}

func (s *Server) recordLandingActivity(ctx context.Context, projectID, executionType, title, summary string) (*runtime.Execution, error) {
	operator, _ := IdentityFromContext(ctx)
	created, err := s.Engine.CreateExecution(ctx, runtime.CreateOptions{Type: executionType, Title: title, Operator: operator, ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	if err := s.Engine.CompleteExecution(ctx, created.ID, runtime.StatusSuccess, summary); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	if s.Landing == nil || s.Storage == nil {
		writeError(w, apierrors.Internal, "landing storage is not configured")
		return
	}
	projects, err := s.Storage.ListAssets(r.Context(), "project")
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	now := time.Now().UTC()
	items := make([]ProjectSummary, 0, len(projects))
	for _, project := range projects {
		snapshot, snapErr := s.landingSnapshot(r.Context(), project.ID, now)
		if snapErr != nil {
			writeError(w, apierrors.Internal, snapErr.Error())
			return
		}
		items = append(items, ProjectSummary{Project: project, Status: snapshot.overview.Status, Readiness: snapshot.overview.Readiness, Counts: snapshot.overview.Counts, UpdatedAt: snapshot.overview.UpdatedAt})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Project.Name < items[j].Project.Name })
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Name     string `json:"name"`
		Code     string `json:"code"`
		Owner    string `json:"owner"`
		Customer string `json:"customer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	if strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.Code) == "" {
		writeError(w, apierrors.InvalidBody, "name and code are required")
		return
	}
	output, err := s.runCoreFunction(r.Context(), "system.project.save", map[string]any{"name": request.Name, "code": request.Code, "owner": request.Owner, "customer": request.Customer})
	if err != nil {
		writeError(w, apierrors.InvalidBody, err.Error())
		return
	}
	projectID, _ := output["project_id"].(string)
	snapshot, err := s.landingSnapshot(r.Context(), projectID, time.Now().UTC())
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if s.Landing != nil {
		if _, activityErr := s.recordLandingActivity(r.Context(), projectID, "project_create", "新建项目 "+request.Name, "创建项目对象并建立接维上下文"); activityErr != nil {
			writeError(w, apierrors.Internal, activityErr.Error())
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"project": snapshot.overview.Project, "status": snapshot.overview.Status, "readiness": snapshot.overview.Readiness, "counts": snapshot.overview.Counts, "updated_at": snapshot.overview.UpdatedAt, "overview": snapshot.overview})
}

func (s *Server) getLanding(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	snapshot, err := s.landingSnapshot(r.Context(), projectID, time.Now().UTC())
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snapshot.overview)
}

func (s *Server) listEvidence(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	items, err := s.Landing.ListEvidence(r.Context(), projectID)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if items == nil {
		items = []landingapi.Evidence{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

type createEvidenceRequest struct {
	Address    string         `json:"address"`
	Signals    []string       `json:"signals"`
	Facts      map[string]any `json:"facts"`
	ObservedAt string         `json:"observed_at"`
}

func (s *Server) createEvidence(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	var request createEvidenceRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	address := strings.ToLower(strings.TrimSpace(request.Address))
	if address == "" {
		writeError(w, apierrors.InvalidBody, "address is required")
		return
	}
	now := time.Now().UTC()
	observed := now
	if raw := strings.TrimSpace(request.ObservedAt); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeError(w, apierrors.InvalidBody, "observed_at must be RFC3339")
			return
		}
		observed = parsed.UTC()
	}
	// Evidence source is bound by the backend to the owning module; clients cannot invent it.
	source := s.sourceForModule("system", "system.access.manual_input", "").ID
	evidence := landingapi.Evidence{ID: newActivityID("ev"), ProjectID: projectID, Address: address, Source: source, Signals: landingapi.NormalizeSignals(request.Signals), Facts: request.Facts, ObservedAt: observed, CreatedAt: now}
	if evidence.Signals == nil {
		evidence.Signals = []string{}
	}
	if err := s.Landing.AddEvidence(r.Context(), evidence); err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	execution, err := s.recordLandingActivity(r.Context(), projectID, "landing_collect", "登记观测证据 · "+address, fmt.Sprintf("来源=%s，信号=%d 项", source, len(evidence.Signals)))
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"evidence": evidence, "execution": execution})
}

func (s *Server) listCandidates(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	snapshot, err := s.landingSnapshot(r.Context(), projectID, time.Now().UTC())
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": snapshot.candidates, "next_cursor": ""})
}

func (s *Server) refreshLanding(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	now := time.Now().UTC()
	evidence, err := s.Landing.ListEvidence(r.Context(), projectID)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	existing, err := s.Landing.ListCandidates(r.Context(), projectID)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	grouped := map[string][]landingapi.Evidence{}
	order := make([]string, 0)
	for _, item := range evidence {
		if _, seen := grouped[item.Address]; !seen {
			order = append(order, item.Address)
		}
		grouped[item.Address] = append(grouped[item.Address], item)
	}
	sort.Strings(order)
	decls := s.matchDeclarations()
	desired := make([]landingapi.Candidate, 0, len(order))
	for _, address := range order {
		desired = append(desired, landingapi.DesiredCandidate(projectID, address, grouped[address], decls, now))
	}
	merged := landingapi.Reconcile(existing, desired, now)
	for _, item := range merged {
		if err := s.Landing.UpsertCandidate(r.Context(), item); err != nil {
			writeError(w, apierrors.Internal, err.Error())
			return
		}
	}
	snapshot, err := s.landingSnapshot(r.Context(), projectID, now)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	execution, err := s.recordLandingActivity(r.Context(), projectID, "landing_refresh", "重新匹配项目落地范围", fmt.Sprintf("证据 %d 条，候选/未匹配 %d 个，已确认 %d 个", len(evidence), snapshot.overview.Counts.Pending+snapshot.overview.Counts.Unmatched, snapshot.overview.Counts.Confirmed))
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"execution": execution, "overview": snapshot.overview})
}

func (s *Server) updateCandidate(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ProjectID  string `json:"project_id"`
		Status     string `json:"status"`
		ObjectType string `json:"object_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	candidate, err := s.Landing.GetCandidate(r.Context(), r.PathValue("id"))
	if errors.Is(err, landingapi.ErrNotFound) {
		writeError(w, apierrors.CandidateNotFound, "candidate not found")
		return
	}
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), strings.TrimSpace(request.ProjectID))
	if !ok {
		return
	}
	if projectID != candidate.ProjectID {
		writeError(w, apierrors.ProjectNotFound, "project not found")
		return
	}
	now := time.Now().UTC()
	switch request.Status {
	case landingapi.RejectedStatus:
		if candidate.Status == landingapi.ConfirmedStatus {
			writeError(w, apierrors.CandidateInvalid, "confirmed candidate cannot be rejected")
			return
		}
		candidate.Status = landingapi.RejectedStatus
		candidate.UpdatedAt = now
	case landingapi.ConfirmedStatus:
		if candidate.Status == landingapi.RejectedStatus || candidate.Status == landingapi.UnmatchedStatus || len(candidate.Matches) == 0 {
			writeError(w, apierrors.CandidateInvalid, "candidate has no confirmable match")
			return
		}
		chosen := strings.TrimSpace(request.ObjectType)
		if chosen == "" {
			chosen = candidate.ObjectType
		}
		matched := false
		for _, match := range candidate.Matches {
			if match.ObjectType == chosen {
				matched = true
				if candidate.Status != landingapi.ConfirmedStatus {
					candidate.Title = match.DisplayName
				}
				break
			}
		}
		if !matched {
			writeError(w, apierrors.CandidateInvalid, "object_type must be one of the candidate matches")
			return
		}
		if candidate.Status != landingapi.ConfirmedStatus || candidate.ObjectType != chosen {
			candidate.Status = landingapi.ConfirmedStatus
			candidate.ObjectType = chosen
			candidate.ConfirmedAt = &now
			candidate.UpdatedAt = now
			if err := s.upsertConfirmedCandidate(r.Context(), candidate, now); err != nil {
				writeError(w, apierrors.Internal, err.Error())
				return
			}
		}
	default:
		writeError(w, apierrors.CandidateInvalid, "status must be confirmed or rejected")
		return
	}
	if err := s.Landing.UpsertCandidate(r.Context(), *candidate); err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	title := "确认候选 · " + candidate.Address
	if request.Status == landingapi.RejectedStatus {
		title = "驳回候选 · " + candidate.Address
	}
	if _, err := s.recordLandingActivity(r.Context(), projectID, "landing_confirm", title, candidate.Status+" "+candidate.ObjectType); err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	snapshot, err := s.landingSnapshot(r.Context(), projectID, now)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	for _, view := range snapshot.candidates {
		if view.ID == candidate.ID {
			writeJSON(w, http.StatusOK, map[string]any{"candidate": view, "overview": snapshot.overview})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidate": candidate, "overview": snapshot.overview})
}

func (s *Server) upsertConfirmedCandidate(ctx context.Context, candidate *landingapi.Candidate, now time.Time) error {
	asset := storage.Asset{
		ProjectID: candidate.ProjectID, ObjectType: candidate.ObjectType, IdentityKey: candidate.Address,
		Name: candidate.Address, IP: candidate.Address, LastSeenAt: candidate.LastObservedAt,
		Labels:    map[string]string{"project_id": candidate.ProjectID, "landing_candidate_id": candidate.ID, "signals": strings.Join(candidate.Signals, ",")},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.Storage.UpsertAsset(ctx, asset); err != nil {
		return err
	}
	return nil
}

// projectActions projects enabled workflow declarations into the two server-validated
// usage buckets. A newly declared onboarding workflow appears without frontend changes.
func (s *Server) projectActions(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	onboarding := make([]string, 0)
	projectActions := make([]string, 0)
	for _, node := range s.enabledNodes() {
		if node.Workflow == nil {
			continue
		}
		applies, _, err := s.workflowAppliesToProject(r.Context(), node, projectID)
		if err != nil {
			writeError(w, apierrors.Internal, err.Error())
			return
		}
		if !applies {
			continue
		}
		switch node.Workflow.ActionScope {
		case "onboarding":
			onboarding = append(onboarding, node.Workflow.ID)
		case "project":
			projectActions = append(projectActions, node.Workflow.ID)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"onboarding_ids": onboarding, "project_ids": projectActions})
}
