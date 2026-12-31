package webauth

import (
	"mime"
	"net/http"
	"net/url"
	"strings"
)

const (
	// AuthCookieName is the default session cookie name checked by ExtractRequestToken.
	AuthCookieName = "web_auth_token"
	// AuthHeaderName is the default HTTP header name checked by ExtractRequestToken.
	AuthHeaderName = "X-Web-Token"
	// TokenQueryParam is the default query parameter checked on GET/HEAD requests.
	TokenQueryParam = "token"
)

// TokenExtractOptions customizes the header, cookie, and query parameter names
// inspected by ExtractRequestTokenWithOptions. Zero-value fields use package defaults.
type TokenExtractOptions struct {
	HeaderName     string // Custom token header (default AuthHeaderName)
	CookieName     string // Session token cookie (default AuthCookieName)
	QueryParamName string // GET/HEAD query parameter (default TokenQueryParam)
	DisableQuery   bool   // Disables reading tokens from the URL query string
}

// ActionPolicyOptions configures an ActionPolicy for HTTP-dispatched actions.
type ActionPolicyOptions struct {
	// ProtectedSettingPrefix is the setting ID prefix blocked from HTTP mutation
	// (default "web.").
	ProtectedSettingPrefix string
	// ExecActions lists exact action names gated behind exec permission.
	ExecActions []string
	// ExecActionPrefixes lists action prefixes gated behind exec permission.
	ExecActionPrefixes []string
}

// ActionPolicy evaluates whether HTTP-dispatched actions mutate protected
// security settings or require elevated exec permissions.
// Strictly encapsulated: zero exported fields.
type ActionPolicy struct {
	settingPrefix string
	execExact     map[string]bool
	execPrefixes  []string
}

// NewActionPolicy builds an immutable ActionPolicy from opts.
func NewActionPolicy(opts ActionPolicyOptions) *ActionPolicy {
	prefix := strings.TrimSpace(opts.ProtectedSettingPrefix)
	if prefix == "" {
		prefix = "web."
	}
	exact := make(map[string]bool, len(opts.ExecActions))
	for _, a := range opts.ExecActions {
		if a = strings.TrimSpace(a); a != "" {
			exact[a] = true
		}
	}
	var prefixes []string
	for _, p := range opts.ExecActionPrefixes {
		if p = strings.TrimSpace(p); p != "" {
			prefixes = append(prefixes, p)
		}
	}
	return &ActionPolicy{
		settingPrefix: prefix,
		execExact:     exact,
		execPrefixes:  prefixes,
	}
}

// IsProtectedSettingMutation reports whether action attempts to mutate a setting
// under the policy's protected prefix.
func (p *ActionPolicy) IsProtectedSettingMutation(action string, args map[string]any) bool {
	prefix := "web."
	if p != nil && p.settingPrefix != "" {
		prefix = p.settingPrefix
	}
	return IsProtectedSettingMutation(action, args, prefix)
}

// IsExecAction reports whether action matches the policy's exact exec action list or prefixes.
func (p *ActionPolicy) IsExecAction(action string) bool {
	if p == nil {
		return false
	}
	a := strings.TrimSpace(action)
	if p.execExact[a] {
		return true
	}
	for _, prefix := range p.execPrefixes {
		if strings.HasPrefix(a, prefix) {
			return true
		}
	}
	return false
}

// IsProtectedSettingMutation reports whether an HTTP action tries to alter a setting
// whose ID begins with settingPrefix (defaults to "web." when empty).
func IsProtectedSettingMutation(action string, args map[string]any, settingPrefix string) bool {
	a := strings.TrimSpace(action)
	if a != "record.set" && a != "record.create" && a != "record.delete" && a != "record.patch" && a != "setting.set" {
		return false
	}
	prefix := strings.TrimSpace(settingPrefix)
	if prefix == "" {
		prefix = "web."
	}
	kind, _ := args["kind"].(string)
	id, _ := args["id"].(string)
	if a == "setting.set" {
		kind = "setting"
	}
	return strings.TrimSpace(kind) == "setting" && strings.HasPrefix(strings.TrimSpace(id), prefix)
}

// IsWebSecuritySettingMutation reports whether an HTTP action tries to alter a web.* setting.
func IsWebSecuritySettingMutation(action string, args map[string]any) bool {
	return IsProtectedSettingMutation(action, args, "web.")
}

// ExtractRequestToken reads the auth token from Authorization: Bearer, AuthHeaderName,
// AuthCookieName, or GET/HEAD ?token=.
func ExtractRequestToken(r *http.Request) (tok string, fromQuery bool) {
	return ExtractRequestTokenWithOptions(r, TokenExtractOptions{})
}

// ExtractRequestTokenWithOptions reads the auth token from Authorization: Bearer,
// the configured header, the configured cookie, or (unless disabled) GET/HEAD query param.
func ExtractRequestTokenWithOptions(r *http.Request, opts TokenExtractOptions) (tok string, fromQuery bool) {
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		if v := strings.TrimSpace(auth[7:]); v != "" {
			return v, false
		}
	}
	headerName := strings.TrimSpace(opts.HeaderName)
	if headerName == "" {
		headerName = AuthHeaderName
	}
	if v := strings.TrimSpace(r.Header.Get(headerName)); v != "" {
		return v, false
	}
	cookieName := strings.TrimSpace(opts.CookieName)
	if cookieName == "" {
		cookieName = AuthCookieName
	}
	if c, err := r.Cookie(cookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value), false
	}
	if !opts.DisableQuery && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		queryParam := strings.TrimSpace(opts.QueryParamName)
		if queryParam == "" {
			queryParam = TokenQueryParam
		}
		if v := strings.TrimSpace(r.URL.Query().Get(queryParam)); v != "" {
			return v, true
		}
	}
	return "", false
}

// StripTokenQuery removes ?token= from u and returns its RequestURI.
func StripTokenQuery(u *url.URL) string {
	return StripQueryParam(u, TokenQueryParam)
}

// StripQueryParam removes paramName from u and returns its RequestURI.
// Empty paramName falls back to TokenQueryParam ("token").
func StripQueryParam(u *url.URL, paramName string) string {
	clone := *u
	param := strings.TrimSpace(paramName)
	if param == "" {
		param = TokenQueryParam
	}
	q := clone.Query()
	q.Del(param)
	clone.RawQuery = q.Encode()
	return clone.RequestURI()
}

// HasJSONContentType reports whether r has Content-Type: application/json.
func HasJSONContentType(r *http.Request) bool {
	mt, _, err := mime.ParseMediaType(strings.TrimSpace(r.Header.Get("Content-Type")))
	return err == nil && strings.EqualFold(mt, "application/json")
}

// IsMDPath reports whether path belongs to the /md or /files subtrees.
func IsMDPath(path string) bool {
	return path == "/md" || strings.HasPrefix(path, "/md/") || path == "/files" || strings.HasPrefix(path, "/files/")
}

// IsUploadRoute reports whether path belongs to the /upload or /api/upload subtrees.
func IsUploadRoute(path string) bool {
	return path == "/upload" || path == "/api/upload" || strings.HasPrefix(path, "/api/upload/")
}

// IsMutatingMethod reports whether m is POST, PUT, PATCH, or DELETE.
func IsMutatingMethod(m string) bool {
	return m == http.MethodPost || m == http.MethodPut || m == http.MethodPatch || m == http.MethodDelete
}
