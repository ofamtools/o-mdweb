package webauth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthenticateLocalURL(t *testing.T) {
	tok := "abc123token"
	active := "http://127.0.0.1:7420"

	cases := []struct {
		name     string
		target   string
		active   string
		wantAuth bool
	}{
		{"exact active URL", "http://127.0.0.1:7420/page/demo", active, true},
		{"localhost same port", "http://localhost:7420/md/view?file=/tmp/a.md", active, true},
		{"default port when active empty", "http://127.0.0.1:7420/", "", true},
		{"wildcard active accepts loopback on same port", "https://127.0.0.1:8443/upload", "https://0.0.0.0:8443", true},
		{"different local port not authenticated", "http://127.0.0.1:3000/", active, false},
		{"external https URL never gets token", "https://github.com/ofamtools/o-mdweb", active, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := AuthenticateLocalURL(tc.target, tc.active, tok)
			hasTok := strings.Contains(got, "token="+tok)
			if hasTok != tc.wantAuth {
				t.Fatalf("AuthenticateLocalURL(%q, %q) = %q (hasTok=%v, want %v)", tc.target, tc.active, got, hasTok, tc.wantAuth)
			}
		})
	}
}

func TestAuthenticateLocalURLWithPort(t *testing.T) {
	tok := "tok999"
	got := AuthenticateLocalURLWithPort("http://127.0.0.1:9100/docs", "", "9100", tok)
	if !strings.Contains(got, "token="+tok) {
		t.Fatalf("expected token on custom default port, got %q", got)
	}
	if unchanged := AuthenticateLocalURLWithPort("http://127.0.0.1:7420/docs", "", "9100", tok); unchanged != "http://127.0.0.1:7420/docs" {
		t.Fatalf("unexpected token on non-matching port: %q", unchanged)
	}
}

func TestTokenFileLifecycle(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "app.db")

	if got := AuthTokenPath(":memory:"); got != "" {
		t.Fatalf("AuthTokenPath(:memory:) = %q, want empty", got)
	}
	if got := AuthTokenPath("file:memdb?mode=memory"); got != "" {
		t.Fatalf("AuthTokenPath(file:...) = %q, want empty", got)
	}

	tokPath := AuthTokenPath(dbPath)
	if filepath.Base(tokPath) != TokenFileName {
		t.Fatalf("AuthTokenPath = %q, want base %q", tokPath, TokenFileName)
	}
	customPath := AuthTokenPathNamed(dbPath, "custom.token")
	if filepath.Base(customPath) != "custom.token" {
		t.Fatalf("AuthTokenPathNamed = %q", customPath)
	}

	tok, err := GenerateAuthToken()
	if err != nil || len(tok) != 64 {
		t.Fatalf("GenerateAuthToken = (%q, %v)", tok, err)
	}
	if err := WriteTokenFile(tokPath, tok); err != nil {
		t.Fatalf("WriteTokenFile: %v", err)
	}
	fi, err := os.Stat(tokPath)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("token file perms = %v (err=%v), want 0600", fi, err)
	}
	if got := ReadTokenFile(tokPath); got != tok {
		t.Fatalf("ReadTokenFile = %q, want %q", got, tok)
	}
	if got := ReadAuthToken(dbPath); got != tok {
		t.Fatalf("ReadAuthToken = %q, want %q", got, tok)
	}
	if !ConstantTimeEqual(gotOrEmpty(tok), tok) || ConstantTimeEqual("", "") || ConstantTimeEqual("a", "b") {
		t.Fatal("ConstantTimeEqual mismatch")
	}

	// Non-matching remove keeps the file.
	RemoveTokenFileIfMatch(tokPath, "other-token")
	if ReadTokenFile(tokPath) != tok {
		t.Fatal("RemoveTokenFileIfMatch deleted file on mismatch")
	}
	// Matching remove deletes the file.
	RemoveTokenFileIfMatch(tokPath, tok)
	if ReadTokenFile(tokPath) != "" {
		t.Fatal("RemoveTokenFileIfMatch did not delete matching file")
	}
}

func gotOrEmpty(s string) string { return s }

func TestSafeNextPath(t *testing.T) {
	if got := SafeNextPath("/md/files/a.md?sort=name"); got != "/md/files/a.md?sort=name" {
		t.Fatalf("SafeNextPath relative = %q", got)
	}
	for _, bad := range []string{"", "//evil.example", "https://evil.example/foo", "/bad\r\nheader"} {
		if got := SafeNextPath(bad); got != "/" {
			t.Fatalf("SafeNextPath(%q) = %q, want /", bad, got)
		}
	}
}

func TestServeLoginPageDefaultsAndCustomOptions(t *testing.T) {
	rec := httptest.NewRecorder()
	ServeLoginPage(rec, http.StatusUnauthorized, "/md/doc.md?sort=name", "Bad token", true)
	body := rec.Body.String()
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	for _, want := range []string{"Web Login", "/md/doc.md?sort=name", "Bad token", `action="/login"`, `"/api/auth/session"`, "A web password is enabled"} {
		if !strings.Contains(body, want) {
			t.Errorf("default login page missing %q", want)
		}
	}

	rec2 := httptest.NewRecorder()
	ServeLoginPage(rec2, http.StatusOK, "//evil.example", "", false, LoginPageOptions{
		Title:          "Mabu Web Login",
		Badge:          "M",
		CLITokenHint:   "bright web token --copy",
		TUITokenHint:   ":web.copy_token",
		FormAction:     "/auth/login",
		SessionAPIPath: "/auth/session",
	})
	body2 := rec2.Body.String()
	for _, want := range []string{
		"<title>Mabu Web Login</title>",
		`<div class="dot">M</div>`,
		"bright web token --copy",
		":web.copy_token",
		`action="/auth/login"`,
		`"/auth/session"`,
		`value="/"`,
	} {
		if !strings.Contains(body2, want) {
			t.Errorf("custom login page missing %q", want)
		}
	}
}

func TestExtractRequestTokenAndPolicy(t *testing.T) {
	// Default extraction order: Bearer > custom header > cookie > GET query.
	r := httptest.NewRequest(http.MethodGet, "/api/test?token=qtok", nil)
	if tok, fromQ := ExtractRequestToken(r); tok != "qtok" || !fromQ {
		t.Fatalf("query extract = (%q, %v), want (qtok, true)", tok, fromQ)
	}

	// POST ignores query token.
	rPost := httptest.NewRequest(http.MethodPost, "/api/test?token=qtok", nil)
	if tok, _ := ExtractRequestToken(rPost); tok != "" {
		t.Fatalf("POST should not extract query token, got %q", tok)
	}

	// Custom header & cookie names.
	opts := TokenExtractOptions{HeaderName: "X-Mab-Token", CookieName: "mab_web_token"}
	rCookie := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	rCookie.AddCookie(&http.Cookie{Name: "mab_web_token", Value: "ctok"})
	if tok, fromQ := ExtractRequestTokenWithOptions(rCookie, opts); tok != "ctok" || fromQ {
		t.Fatalf("cookie extract = (%q, %v), want (ctok, false)", tok, fromQ)
	}

	rHeader := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	rHeader.Header.Set("X-Mab-Token", "htok")
	if tok, fromQ := ExtractRequestTokenWithOptions(rHeader, opts); tok != "htok" || fromQ {
		t.Fatalf("header extract = (%q, %v), want (htok, false)", tok, fromQ)
	}

	rBearer := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	rBearer.Header.Set("Authorization", "Bearer btok")
	rBearer.Header.Set("X-Mab-Token", "htok")
	if tok, fromQ := ExtractRequestTokenWithOptions(rBearer, opts); tok != "btok" || fromQ {
		t.Fatalf("bearer extract = (%q, %v), want (btok, false)", tok, fromQ)
	}

	u, _ := url.Parse("/md/view?file=a.md&token=secret&sort=name")
	if stripped := StripTokenQuery(u); stripped != "/md/view?file=a.md&sort=name" {
		t.Fatalf("StripTokenQuery = %q", stripped)
	}

	// ActionPolicy encapsulation and matching.
	pol := NewActionPolicy(ActionPolicyOptions{
		ProtectedSettingPrefix: "web.",
		ExecActions:            []string{"pane.spawn", "file.write"},
		ExecActionPrefixes:     []string{"shell.", "command."},
	})
	if !pol.IsExecAction("pane.spawn") || !pol.IsExecAction("shell.run") || pol.IsExecAction("task.list") {
		t.Fatal("ActionPolicy.IsExecAction unexpected result")
	}
	if !pol.IsProtectedSettingMutation("setting.set", map[string]any{"id": "web.password"}) {
		t.Fatal("expected web.password mutation to be blocked")
	}
	if pol.IsProtectedSettingMutation("setting.set", map[string]any{"id": "ui.theme"}) {
		t.Fatal("non-web setting should not be blocked")
	}
	if !IsWebSecuritySettingMutation("record.set", map[string]any{"kind": "setting", "id": "web.tls_enabled"}) {
		t.Fatal("IsWebSecuritySettingMutation should match record.set on web.* setting")
	}
}

func TestPathScopeAndUploadSave(t *testing.T) {
	outer := t.TempDir()
	root := filepath.Join(outer, "root")
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	resolvedRoot := ResolvePathForScope(root)
	resolvedNew := ResolvePathForScope(filepath.Join(sub, "future.md"))
	if !PathWithinRoot(resolvedNew, resolvedRoot) {
		t.Fatalf("expected %q within %q", resolvedNew, resolvedRoot)
	}
	if PathWithinRoot(ResolvePathForScope(filepath.Join(outer, "root2", "a.md")), resolvedRoot) {
		t.Fatal("sibling prefix dir must not match root")
	}

	if got := SanitizeUploadFilename("../../My Report (1).MD"); got != "My-Report-1.md" {
		t.Fatalf("SanitizeUploadFilename = %q", got)
	}
	if got := SanitizeUploadFilename(".."); got != "upload.bin" {
		t.Fatalf("SanitizeUploadFilename(..) = %q", got)
	}

	uploadDir := filepath.Join(root, "uploads")
	saved, err := SaveUploadedFile(uploadDir, "notes.txt", strings.NewReader("hello upload"), 1024)
	if err != nil {
		t.Fatalf("SaveUploadedFile: %v", err)
	}
	if saved.SafeName != "notes.txt" || saved.Size != 12 || saved.SHA256 == "" || saved.MimeType != "text/plain" {
		t.Fatalf("unexpected SavedUpload: %+v", saved)
	}

	_, err = SaveUploadedFile(uploadDir, "big.txt", strings.NewReader("0123456789abcdef"), 8)
	var maxErr *http.MaxBytesError
	if !errors.As(err, &maxErr) {
		t.Fatalf("expected MaxBytesError for oversized upload, got %v", err)
	}
}
