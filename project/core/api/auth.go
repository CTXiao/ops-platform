package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/store"
)

// Authorization model: the reverse proxy authenticates the caller and injects
// identity headers; core/api is the only place that decides access. Modules must
// never implement their own login or permission table (requirement 010, D0008).

type identityKey struct{}

// IdentityFromContext returns the authenticated proxy identity injected by Wrap.
func IdentityFromContext(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(identityKey{}).(string)
	return user, ok && user != ""
}

const (
	DefaultUserHeader   = "X-Forwarded-User"
	DefaultGroupsHeader = "X-Forwarded-Groups"
)

// DefaultPublicPaths are the only paths served without identity (probe endpoints).
var DefaultPublicPaths = []string{"/healthz"}

// AuthConfig is the single authorization knob set. The zero value is fail-closed:
// proxy headers required, writes denied unless WriteGroups is configured.
type AuthConfig struct {
	UserHeader   string
	GroupsHeader string
	WriteGroups  []string
	PublicPaths  []string
	Audit        store.AuditSink
	// Bypass skips the check for local development. It is not a second permission
	// model and must not be used behind a deployed proxy.
	Bypass bool
}

func (c AuthConfig) userHeader() string {
	if strings.TrimSpace(c.UserHeader) == "" {
		return DefaultUserHeader
	}
	return c.UserHeader
}

func (c AuthConfig) groupsHeader() string {
	if strings.TrimSpace(c.GroupsHeader) == "" {
		return DefaultGroupsHeader
	}
	return c.GroupsHeader
}

func (c AuthConfig) publicPaths() []string {
	if c.PublicPaths == nil {
		return DefaultPublicPaths
	}
	return c.PublicPaths
}

func (c AuthConfig) isPublic(path string) bool {
	for _, candidate := range c.publicPaths() {
		if candidate == path {
			return true
		}
	}
	return false
}

func (c AuthConfig) identity(r *http.Request) (string, []string, bool) {
	user := strings.TrimSpace(r.Header.Get(c.userHeader()))
	if user == "" {
		return "", nil, false
	}
	raw := r.Header.Get(c.groupsHeader())
	groups := []string{}
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' '
	}) {
		if group := strings.TrimSpace(part); group != "" {
			groups = append(groups, group)
		}
	}
	return user, groups, true
}

func safeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// canWrite reports whether the identity may call a non-safe method.
func (c AuthConfig) canWrite(groups []string) bool {
	if len(c.WriteGroups) == 0 {
		return false
	}
	for _, group := range groups {
		for _, allowed := range c.WriteGroups {
			if group == allowed {
				return true
			}
		}
	}
	return false
}

// Wrap applies the authorization check. It is the only authorization
// implementation in the platform.
func (c AuthConfig) Wrap(next http.Handler) http.Handler {
	if c.Bypass {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.isPublic(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		user, groups, ok := c.identity(r)
		if !ok {
			c.record(r, "anonymous", http.StatusUnauthorized, "missing identity header")
			writeError(w, apierrors.Unauthenticated, "unauthenticated")
			return
		}
		if !safeMethod(r.Method) && !c.canWrite(groups) {
			c.record(r, user, http.StatusForbidden, "insufficient group")
			writeError(w, apierrors.Forbidden, "forbidden")
			return
		}
		ctx := context.WithValue(r.Context(), identityKey{}, user)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r.WithContext(ctx))
		// Successful state-changing calls are audited too; reads stay out of the log.
		if !safeMethod(r.Method) && recorder.status < http.StatusBadRequest {
			c.recordSuccess(r, user, recorder.status, recorder.Header().Get("X-Execution-Id"))
		}
	})
}

// recordSuccess stores one audit row for a successful write request.
func (c AuthConfig) recordSuccess(r *http.Request, actor string, status int, executionID string) {
	if c.Audit == nil {
		return
	}
	if executionID == "" {
		executionID = executionIDFromPath(r.URL.Path)
	}
	detail, err := json.Marshal(map[string]any{
		"method": r.Method,
		"path":   r.URL.Path,
		"status": status,
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()
	_ = c.Audit.RecordAudit(ctx, store.AuditEntry{
		Actor:       actor,
		Action:      "http." + strings.ToLower(r.Method),
		ObjectType:  "route",
		ObjectID:    r.URL.Path,
		ExecutionID: executionID,
		Detail:      string(detail),
		At:          time.Now().UTC(),
	})
}

func executionIDFromPath(path string) string {
	const prefix = "/api/v1/executions/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	if index := strings.IndexByte(rest, '/'); index >= 0 {
		rest = rest[:index]
	}
	return rest
}

func (c AuthConfig) record(r *http.Request, actor string, status int, reason string) {
	if c.Audit == nil {
		return
	}
	detail, err := json.Marshal(map[string]any{
		"method": r.Method,
		"path":   r.URL.Path,
		"status": status,
		"reason": reason,
	})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 2*time.Second)
	defer cancel()
	_ = c.Audit.RecordAudit(ctx, store.AuditEntry{
		Actor:       actor,
		Action:      "http." + strings.ToLower(r.Method),
		ObjectType:  "route",
		ObjectID:    r.URL.Path,
		ExecutionID: executionIDFromPath(r.URL.Path),
		Detail:      string(detail),
		At:          time.Now().UTC(),
	})
}
