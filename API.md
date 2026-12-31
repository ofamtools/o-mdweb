# github.com/ofamtools/o-mdweb — API Reference

Generated stripped-down Go API summary for agents (`apidoc`).

## `github.com/ofamtools/o-mdweb` (`package mdweb`)

### Constants
```go
const (
	DirSortName		= "name"
	DirSortCreatedDesc	= "created-desc"
	DirSortModifiedDesc	= "modified-desc"
)
const DefaultIndexRefreshInterval = 5 * time.Second
```

### Variables
```go
var AppCSS []byte
var AppJS []byte
var BeautifulMermaidJS []byte
var ErrHeadlessUnavailable = errors.New("headless Chrome unavailable")
var ErrServiceClosed = errors.New("mdweb service is closed")
var IndexJS []byte
var IndexPickerJS []byte
var ProxyShimJS []byte
var SideBySideJS []byte
```

### Functions
- `func ComputeRevision(source string) string` — ComputeRevision returns the first 16 lowercase hex characters of the SHA-256 digest of source.
- `func DefaultIndexPath() string` — DefaultIndexPath returns ~/.local/share/mdweb/mdweb-index.json.
- `func FilesURL(basePath, p string, dir bool) string` — FilesURL is the file server URL of p under basePath: an absolute p maps to <basePath>/files/<abs segments>, a relative p to <basePath>/files/<rel segments>.
- `func FormatEntrySummary(e IndexEntry) string` — FormatEntrySummary returns a compact human summary string for logging/diagnostics.
- `func FormatSortDate(t time.Time) string` — FormatSortDate formats an entry's sort timestamp cleanly for display.
- `func ParseDirSort(raw string) (string, error)` — ParseDirSort normalizes a directory sort order name. Empty input defaults to "name". Accepted values: "name", "created-desc" (alias "created"), "modified-desc" (alias "modified").
- `func PathURL(basePath, p string, dir bool) string` — PathURL is where the path p opens under basePath: the viewer for a Markdown or Mermaid file, the directory browser for a directory, the file server for any other file.
- `func RenderDocumentHTML(ir *DocumentIR, basePath, docFile string) (bodyHTML, tocHTML string)` — RenderDocumentHTML renders the parsed DocumentIR into document body HTML and sticky TOC HTML.
- `func RenderFullPage(opts PageRenderOptions) string` — RenderFullPage renders the complete interactive HTML page for a parsed document.
- `func RenderIndexPage(basePath, rootLabel string, files []string) string` — RenderIndexPage renders the landing page shown when no ?file= is active yet.
- `func RenderIndexView(opts IndexRenderOptions) string` — RenderIndexView renders the rich interactive Index page showing indexed entries sorted newest-first, paired Markdown+HTML links, and add/scan controls.
- `func ViewURL(basePath, p string) string` — ViewURL is the Markdown viewer URL of the document p under basePath.

### Types
#### `type ActionEvent`
ActionEvent is emitted over SSE and stored in memory for every user action.
```go
type ActionEvent struct {
	Seq		int64		`json:"seq"`
	TS		string		`json:"ts"`
	File		string		`json:"file"`
	Kind		WidgetKind	`json:"kind"`
	WidgetID	string		`json:"widgetId"`
	Name		string		`json:"name"`
	Label		string		`json:"label"`
	Line		int		`json:"line"`
	OldValue	any		`json:"oldValue"`
	NewValue	any		`json:"newValue"`
	Revision	string		`json:"revision"`
}
```

#### `type BlockNode`
BlockNode is a parsed block-level Markdown element.
```go
type BlockNode struct {
	Type		string			`json:"type"`
	Level		int			`json:"level,omitempty"`
	ID		string			`json:"id,omitempty"`
	Text		string			`json:"text,omitempty"`
	Inlines		[]InlineNode		`json:"inlines,omitempty"`
	Alert		string			`json:"alert,omitempty"`
	Open		bool			`json:"open,omitempty"`
	Children	[]BlockNode		`json:"children,omitempty"`
	Ordered		bool			`json:"ordered,omitempty"`
	Start		int			`json:"start,omitempty"`
	Items		[]ListItemNode		`json:"items,omitempty"`
	Headers		[][]InlineNode		`json:"headers,omitempty"`
	Alignments	[]string		`json:"alignments,omitempty"`
	Rows		[][][]InlineNode	`json:"rows,omitempty"`
	Lang		string			`json:"lang,omitempty"`
	Code		string			`json:"code,omitempty"`
	Title		string			`json:"title,omitempty"`
	SourceFile	string			`json:"sourceFile,omitempty"`
	Direction	string			`json:"direction,omitempty"`
	Flippable	bool			`json:"flippable,omitempty"`
	Error		string			`json:"error,omitempty"`
	Widget		*WidgetSpec		`json:"widget,omitempty"`
	Span		SourceSpan		`json:"span"`
}
```

#### `type Config`
Config configures an mdweb HTTP/SSE Handler.
```go
type Config struct {
	RootDir			string
	DefaultFile		string
	BasePath		string
	AllowAnyLocalFile	bool
	IndexPath		string

	AssetsDir	string

	IndexRefreshInterval	time.Duration

	DisableSideBySide	bool
	DisableSideBySideProxy	bool
	ProxyClient		*http.Client

	ProxyHeadersPath	string

	ProxyHeaders			map[string]map[string]string
	HeadlessChromePath		string
	HeadlessRenderer		HeadlessRenderer
	DisableSideBySideProxyBar	bool
	SideBySideProxyMode		string

	DirSort	string

	CLIOpenHint	string
}
```

#### `type Document`
Document is a value snapshot of a loaded Markdown or Mermaid document.
```go
type Document struct {
	Path		string
	AbsPath		string
	Revision	string
	Title		string
	Source		string
	IR		*DocumentIR
}
```

#### `type DocumentIR`
DocumentIR is the deterministic intermediate representation of a Markdown or Mermaid file.
```go
type DocumentIR struct {
	File		string		`json:"file"`
	Revision	string		`json:"revision"`
	Title		string		`json:"title"`
	Headings	[]HeadingInfo	`json:"headings"`
	Blocks		[]BlockNode	`json:"blocks"`
	Widgets		[]WidgetSpec	`json:"widgets"`
	Stats		DocumentStats	`json:"stats"`

	AssetsViaQuery	bool	`json:"-"`
}
```
- `func ParseMarkdown(source string, opts ParseOptions) *DocumentIR` — ParseMarkdown deterministically parses a Markdown or standalone Mermaid source document into a DocumentIR with exact UTF-8 byte source spans.

#### `type DocumentStats`
DocumentStats summarizes interactive and structural counts in a document.
```go
type DocumentStats struct {
	CheckboxTotal	int	`json:"checkboxTotal"`
	CheckboxChecked	int	`json:"checkboxChecked"`
	InputCount	int	`json:"inputCount"`
	TableCount	int	`json:"tableCount"`
	MermaidCount	int	`json:"mermaidCount"`
	LineCount	int	`json:"lineCount"`
}
```

#### `type Facade`
Facade is an alias for Service.
```go
type Facade = Service
```

#### `type Handler`
Handler serves the interactive Markdown/Mermaid web UI, REST APIs, and SSE streams.
```go
type Handler struct {
	// contains filtered or unexported fields
}
```
- `func NewHandler(cfg Config) *Handler` — NewHandler constructs a new mdweb HTTP handler.
- `func (h *Handler) Close()` — Close shuts down all SSE streams and background pollers.
- `func (h *Handler) Index() *IndexStore` — Index returns the persistent index store managed by this handler.
- `func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request)` — ServeHTTP dispatches all mdweb routes after stripping Config.BasePath.
- `func (h *Handler) WrapHostDispatch(next http.Handler) http.Handler` — WrapHostDispatch gives the reserved subdomains their own route surface before the application's path mux can process any request.

#### `type HeadingInfo`
HeadingInfo describes a heading for the table of contents.
```go
type HeadingInfo struct {
	ID	string	`json:"id"`
	Level	int	`json:"level"`
	Text	string	`json:"text"`
	Line	int	`json:"line"`
}
```

#### `type HeadlessOptions`
HeadlessOptions describes the viewport used to hydrate and capture a page.
```go
type HeadlessOptions struct {
	Width, Height		int
	DeviceScaleFactor	float64
}
```

#### `type HeadlessRenderer`
HeadlessRenderer captures a fresh browser page. Header rules are keyed by host pattern and must be matched separately for every browser request.
```go
type HeadlessRenderer interface {
	RenderDOM(ctx context.Context, targetURL string, headers map[string]map[string]string, opts HeadlessOptions) ([]byte, error)
	Screenshot(ctx context.Context, targetURL string, headers map[string]map[string]string, opts HeadlessOptions) ([]byte, error)
}
```

#### `type IndexEntry`
IndexEntry is a single entry in the web viewer index. Paired Markdown and HTML files share one IndexEntry carrying both MarkdownPath and HTMLPath.
```go
type IndexEntry struct {
	ID		string		`json:"id"`
	Key		string		`json:"key"`
	Title		string		`json:"title"`
	Dir		string		`json:"dir"`
	MarkdownPath	string		`json:"markdownPath,omitempty"`
	HTMLPath	string		`json:"htmlPath,omitempty"`
	CreatedAt	time.Time	`json:"createdAt"`
	UpdatedAt	time.Time	`json:"updatedAt"`
	SortTime	time.Time	`json:"sortTime"`
	Source		string		`json:"source"`
	Paired		bool		`json:"paired"`
}
```

#### `type IndexRenderOptions`
IndexRenderOptions configures RenderIndexView.
```go
type IndexRenderOptions struct {
	BasePath		string
	RootLabel		string
	Snapshot		IndexSnapshot
	RecentFiles		[]string
	AssetQuery		string
	CustomStylesheet	bool
	CLIOpenHint		string
}
```

#### `type IndexSnapshot`
IndexSnapshot is the serialized and API representation of the persistent index.
```go
type IndexSnapshot struct {
	Version	int		`json:"version"`
	Sources	[]IndexSource	`json:"sources"`
	Entries	[]IndexEntry	`json:"entries"`
	Count	int		`json:"count"`
}
```

#### `type IndexSource`
IndexSource records a persisted single file, single directory, or scanned base directory.
```go
type IndexSource struct {
	ID		string		`json:"id"`
	Kind		IndexSourceKind	`json:"kind"`
	Path		string		`json:"path"`
	Recursive	bool		`json:"recursive"`
	AddedAt		time.Time	`json:"addedAt"`
	ScannedAt	time.Time	`json:"scannedAt,omitempty"`
}
```

#### `type IndexSourceKind`
IndexSourceKind describes how a local path was registered in the index.
```go
type IndexSourceKind string
```

#### `type IndexStore`
IndexStore manages persistent index sources, scanning, MD+HTML pairing, and newest-first sorting.
```go
type IndexStore struct {
	// contains filtered or unexported fields
}
```
- `func NewIndexStore(indexPath, baseDir string) *IndexStore` — NewIndexStore opens or initializes a persistent IndexStore. Passing "-" or "memory" disables disk persistence.
- `func (s *IndexStore) Add(rawPath string, mode IndexSourceKind, recursive bool) (IndexSnapshot, error)` — Add registers a single file, single directory, or scanned directory in the index.
- `func (s *IndexStore) AllowsHTMLPath(absPath string) bool` — AllowsHTMLPath reports whether absPath is present as an HTMLPath in the index.
- `func (s *IndexStore) AllowsMarkdownPath(absPath string) bool` — AllowsMarkdownPath reports whether absPath is present as a MarkdownPath in the index.
- `func (s *IndexStore) PairedHTMLForMarkdown(absPath string) string` — PairedHTMLForMarkdown returns the paired HTMLPath for a Markdown file, if any.
- `func (s *IndexStore) PairedMarkdownForHTML(absPath string) string` — PairedMarkdownForHTML returns the paired MarkdownPath for an HTML file, if any.
- `func (s *IndexStore) Path() string` — Path returns the configured persistence file path (empty if in-memory only).
- `func (s *IndexStore) Refresh() (IndexSnapshot, error)` — Refresh rescans all registered sources against disk, updates timestamps and pairing, and persists.
- `func (s *IndexStore) Remove(idOrPath string) (IndexSnapshot, bool, error)` — Remove deletes a source by ID or path and rebuilds the index.
- `func (s *IndexStore) Scan(rawDir string, recursive bool) (IndexSnapshot, error)` — Scan registers a base directory and scans it for Markdown and HTML files.
- `func (s *IndexStore) Snapshot() IndexSnapshot` — Snapshot returns a copy of all sources and entries sorted newest-first.

#### `type InlineNode`
InlineNode is a parsed inline Markdown or widget element.
```go
type InlineNode struct {
	Type		string		`json:"type"`
	Value		string		`json:"value,omitempty"`
	Href		string		`json:"href,omitempty"`
	Src		string		`json:"src,omitempty"`
	Alt		string		`json:"alt,omitempty"`
	Children	[]InlineNode	`json:"children,omitempty"`
	Widget		*WidgetSpec	`json:"widget,omitempty"`
}
```

#### `type LinkContext`
LinkContext is what the renderer knows about the document whose links it rewrites.
```go
type LinkContext struct {
	BasePath	string
	DocFile		string

	AssetsViaQuery	bool
	// contains filtered or unexported fields
}
```
- `func (lc LinkContext) ResolveImage(src string) string` — ResolveImage rewrites the src of a Markdown image to the file server, so a relative image renders inline. Anything that is not a relative file reference is returned as is.
- `func (lc LinkContext) ResolveLink(href string) string` — ResolveLink rewrites the href of a Markdown link so it works from the viewer: a Markdown or Mermaid file opens in the viewer, a directory in the directory browser, any other fil...

#### `type ListItemNode`
ListItemNode represents one item in an ordered or unordered list.
```go
type ListItemNode struct {
	Checkbox	*WidgetSpec	`json:"checkbox,omitempty"`
	Inlines		[]InlineNode	`json:"inlines"`
	Children	[]BlockNode	`json:"children,omitempty"`
	Line		int		`json:"line"`
}
```

#### `type MermaidOrientationInfo`
MermaidOrientationInfo describes the detected diagram family, current layout direction, and whether orientation flipping is supported.
```go
type MermaidOrientationInfo struct {
	DiagramType	string	`json:"diagramType"`
	Direction	string	`json:"direction"`
	Flippable	bool	`json:"flippable"`
}
```
- `func DetectMermaidOrientation(rawCode string) MermaidOrientationInfo` — DetectMermaidOrientation inspects Mermaid source to determine its diagram family, current layout direction, and whether orientation can be flipped.
- `func SetMermaidDirection(rawCode string, target string) (string, MermaidOrientationInfo)` — SetMermaidDirection updates or flips the layout direction of a flippable Mermaid diagram while preserving the original line ending style.

#### `type MutationRequest`
MutationRequest describes an interactive user action from the browser.
```go
type MutationRequest struct {
	Kind	WidgetKind	`json:"kind"`
	ID	string		`json:"id"`
	Checked	bool		`json:"checked,omitempty"`
	Value	string		`json:"value,omitempty"`
	Code	string		`json:"code,omitempty"`
}
```

#### `type PageRenderOptions`
PageRenderOptions configures RenderFullPage.
```go
type PageRenderOptions struct {
	IR		*DocumentIR
	Source		string
	Files		[]string
	RootLabel	string
	BasePath	string
	AssetQuery	string
	PairedHTML	string

	AbsolutePath	string

	CustomStylesheet	bool

	DisableSideBySide	bool

	DisableSideBySideProxy		bool
	DisableSideBySideProxyBar	bool
	SideBySideProxyMode		string
}
```

#### `type ParseOptions`
ParseOptions configures ParseMarkdown.
```go
type ParseOptions struct {
	File			string
	ResolveExternalMermaid	func(relPath string) (code string, err error)
}
```

#### `type PatchResult`
PatchResult is returned by ApplyMutation.
```go
type PatchResult struct {
	Changed		bool
	NextSource	string
	OldValue	any
	NewValue	any
	Widget		WidgetSpec
}
```
- `func ApplyMutation(source string, ir *DocumentIR, req MutationRequest) (PatchResult, error)` — ApplyMutation applies an interactive widget mutation to source using the exact UTF-8 byte spans recorded in ir, leaving all surrounding bytes intact.

#### `type RenderedDocument`
RenderedDocument holds the deterministic HTML outputs produced by Render.
```go
type RenderedDocument struct {
	Path		string
	Revision	string
	Title		string
	BodyHTML	string
	TOCHTML		string
	FullHTML	string
}
```

#### `type Service`
Service is the narrow 7-method o-mdweb facade for serving, opening, saving, watching, and rendering Markdown/Mermaid documents.
```go
type Service interface {
	Serve(ctx context.Context, addr string) (string, error)
	Handler() http.Handler
	Open(path string) (Document, error)
	Save(path, content string) (Document, error)
	Watch(ctx context.Context, path string) (<-chan WatchEvent, error)
	Render(doc Document) (RenderedDocument, error)
	Close() error
}
```
- `func New(cfg Config) Service` — New constructs a standalone o-mdweb Service configured by cfg.

#### `type SourceSpan`
SourceSpan holds exact UTF-8 byte offsets [Start, End) into the raw Markdown source string, along with 1-based start and end line numbers.
```go
type SourceSpan struct {
	Start	int	`json:"start"`
	End	int	`json:"end"`
	Line	int	`json:"line"`
	EndLine	int	`json:"endLine"`
}
```

#### `type WatchEvent`
WatchEvent reports a file revision change observed by Watch.
```go
type WatchEvent struct {
	Path		string
	Revision	string
}
```

#### `type WidgetKind`
WidgetKind identifies an interactive control embedded in Markdown.
```go
type WidgetKind string
```

#### `type WidgetSpec`
WidgetSpec is the declarative description of an interactive Markdown control together with the exact source span patched on mutation.
```go
type WidgetSpec struct {
	Kind		WidgetKind	`json:"kind"`
	ID		string		`json:"id"`
	Name		string		`json:"name"`
	Label		string		`json:"label,omitempty"`
	Checked		bool		`json:"checked,omitempty"`
	Value		string		`json:"value,omitempty"`
	InputType	string		`json:"inputType,omitempty"`
	Placeholder	string		`json:"placeholder,omitempty"`
	Options		[]string	`json:"options,omitempty"`
	Rows		int		`json:"rows,omitempty"`
	Style		string		`json:"style,omitempty"`
	Payload		string		`json:"payload,omitempty"`
	Code		string		`json:"code,omitempty"`
	SourceFile	string		`json:"sourceFile,omitempty"`
	Span		SourceSpan	`json:"span"`
	ValueSpan	SourceSpan	`json:"valueSpan"`
	Line		int		`json:"line"`
}
```


## `github.com/ofamtools/o-mdweb/webauth` (`package webauth`)

Package webauth holds shared local Web UI authentication token helpers, URL matching for automatic authenticated browser handoff, safe redirect helpers, path scoping, upload sav...

### Constants
```go
const (
	// TokenFileName is the default 0600 file written beside a database or daemon socket.
	TokenFileName	= "web-auth.token"
	// DefaultPort is the default local Web UI TCP port used when no active URL is known.
	DefaultPort	= "7420"
)
const (
	// AuthCookieName is the default session cookie name checked by ExtractRequestToken.
	AuthCookieName	= "web_auth_token"
	// AuthHeaderName is the default HTTP header name checked by ExtractRequestToken.
	AuthHeaderName	= "X-Web-Token"
	// TokenQueryParam is the default query parameter checked on GET/HEAD requests.
	TokenQueryParam	= "token"
)
```

### Functions
- `func AuthTokenPath(dbOrSockPath string) string` — AuthTokenPath returns the 0600 token file path beside a file-backed DB or socket, or "".
- `func AuthTokenPathNamed(dbOrSockPath, fileName string) string` — AuthTokenPathNamed returns the 0600 token file path named fileName beside a file-backed DB or socket, or "". Empty fileName falls back to TokenFileName.
- `func AuthenticateLocalURL(targetURL, activeWebURL, token string) string` — AuthenticateLocalURL appends ?token=<token> when targetURL targets the running local Web server; external URLs are returned unchanged so tokens never leak.
- `func AuthenticateLocalURLWithPort(targetURL, activeWebURL, defaultPort, token string) string` — AuthenticateLocalURLWithPort appends ?token=<token> when targetURL targets the running local Web server (falling back to defaultPort when activeWebURL is empty).
- `func ConstantTimeEqual(got, want string) bool` — ConstantTimeEqual returns true when both non-empty strings match in constant time.
- `func ExtractRequestToken(r *http.Request) (tok string, fromQuery bool)` — ExtractRequestToken reads the auth token from Authorization: Bearer, AuthHeaderName, AuthCookieName, or GET/HEAD ?token=.
- `func ExtractRequestTokenWithOptions(r *http.Request, opts TokenExtractOptions) (tok string, fromQuery bool)` — ExtractRequestTokenWithOptions reads the auth token from Authorization: Bearer, the configured header, the configured cookie, or (unless disabled) GET/HEAD query param.
- `func GenerateAuthToken() (string, error)` — GenerateAuthToken returns a random 32-byte hex-encoded authentication token.
- `func HasJSONContentType(r *http.Request) bool` — HasJSONContentType reports whether r has Content-Type: application/json.
- `func HostWithoutPort(hostport string) (host, port string)` — HostWithoutPort splits a host[:port] value into bare host and port.
- `func IsLocalWebURL(targetURL, activeWebURL string) bool` — IsLocalWebURL reports whether targetURL points at the running local Web server (same host/port as activeWebURL, or loopback on the active Web port / DefaultPort).
- `func IsLocalWebURLWithPort(targetURL, activeWebURL, defaultPort string) bool` — IsLocalWebURLWithPort reports whether targetURL points at the running local Web server, using defaultPort (or DefaultPort when empty) if activeWebURL is unset.
- `func IsLoopbackHost(host string) bool` — IsLoopbackHost reports whether host (without port) is localhost or a loopback IP.
- `func IsMDPath(path string) bool` — IsMDPath reports whether path belongs to the /md or /files subtrees.
- `func IsMutatingMethod(m string) bool` — IsMutatingMethod reports whether m is POST, PUT, PATCH, or DELETE.
- `func IsProtectedSettingMutation(action string, args map[string]any, settingPrefix string) bool` — IsProtectedSettingMutation reports whether an HTTP action tries to alter a setting whose ID begins with settingPrefix (defaults to "web." when empty).
- `func IsUploadRoute(path string) bool` — IsUploadRoute reports whether path belongs to the /upload or /api/upload subtrees.
- `func IsWebSecuritySettingMutation(action string, args map[string]any) bool` — IsWebSecuritySettingMutation reports whether an HTTP action tries to alter a web.* setting.
- `func PathWithinRoot(target, root string) bool` — PathWithinRoot reports whether target equals root or resides strictly beneath root.
- `func ReadAuthToken(dbOrSockPath string) string` — ReadAuthToken reads the local Web API auth token from beside dbOrSockPath.
- `func ReadAuthTokenNamed(dbOrSockPath, fileName string) string` — ReadAuthTokenNamed reads the local Web API auth token from fileName beside dbOrSockPath.
- `func ReadTokenFile(path string) string` — ReadTokenFile reads a persisted auth token directly from path (returns "" if missing or too short).
- `func RemoveTokenFileIfMatch(path, token string)` — RemoveTokenFileIfMatch removes path only when its contents still match token.
- `func ResolvePathForScope(p string) string` — ResolvePathForScope canonicalizes p and resolves symlinks on existing ancestors.
- `func SafeNextPath(raw string) string` — SafeNextPath validates a post-login redirect target, ensuring it is a relative same-origin path (starting with "/" and not "//") and falling back to "/".
- `func SanitizeUploadFilename(raw string) string` — SanitizeUploadFilename cleans an untrusted client filename into a safe basename.
- `func ServeLoginPage(w http.ResponseWriter, status int, nextPath, errMsg string, hasPassword bool, opts ...LoginPageOptions)` — ServeLoginPage writes the styled HTML login page with a validated next path. Optional LoginPageOptions customize title, badge, hints, and endpoints.
- `func ServeLoginPageWithOptions(w http.ResponseWriter, status int, opts LoginPageOptions)` — ServeLoginPageWithOptions writes the styled HTML login page configured by opts.
- `func StripQueryParam(u *url.URL, paramName string) string` — StripQueryParam removes paramName from u and returns its RequestURI. Empty paramName falls back to TokenQueryParam ("token").
- `func StripTokenQuery(u *url.URL) string` — StripTokenQuery removes ?token= from u and returns its RequestURI.
- `func WantsHTML(r *http.Request) bool` — WantsHTML reports whether r is a browser GET/HEAD navigation accepting text/html.
- `func WithAuthToken(targetURL, token string) string` — WithAuthToken appends the local auth token as ?token=... for browser handoff.
- `func WithAuthTokenParam(targetURL, paramName, token string) string` — WithAuthTokenParam appends token as ?<paramName>=... for browser handoff. Empty paramName falls back to TokenQueryParam ("token").
- `func WriteTokenFile(path, token string) error` — WriteTokenFile atomically writes token to path with mode 0600.

### Types
#### `type ActionPolicy`
ActionPolicy evaluates whether HTTP-dispatched actions mutate protected security settings or require elevated exec permissions. Strictly encapsulated: zero exported fields.
```go
type ActionPolicy struct {
	// contains filtered or unexported fields
}
```
- `func NewActionPolicy(opts ActionPolicyOptions) *ActionPolicy` — NewActionPolicy builds an immutable ActionPolicy from opts.
- `func (p *ActionPolicy) IsExecAction(action string) bool` — IsExecAction reports whether action matches the policy's exact exec action list or prefixes.
- `func (p *ActionPolicy) IsProtectedSettingMutation(action string, args map[string]any) bool` — IsProtectedSettingMutation reports whether action attempts to mutate a setting under the policy's protected prefix.

#### `type ActionPolicyOptions`
ActionPolicyOptions configures an ActionPolicy for HTTP-dispatched actions.
```go
type ActionPolicyOptions struct {
	ProtectedSettingPrefix	string

	ExecActions	[]string

	ExecActionPrefixes	[]string
}
```

#### `type LoginPageOptions`
LoginPageOptions customizes the rendered HTML login page. Zero-value fields fall back to generic local web UI defaults.
```go
type LoginPageOptions struct {
	Title		string
	Badge		string
	Subtitle	string
	CLITokenHint	string
	TUITokenHint	string
	HintText	string
	FormAction	string
	SessionAPIPath	string
	Next		string
	Error		string
	HasPassword	bool
}
```

#### `type SavedUpload`
SavedUpload holds metadata for an atomically saved uploaded file.
```go
type SavedUpload struct {
	SafeName	string
	SavedPath	string
	Size		int64
	SHA256		string
	MimeType	string
}
```
- `func SaveUploadedFile(dir, rawName string, src io.Reader, maxBytes int64) (SavedUpload, error)` — SaveUploadedFile streams src into dir atomically with a unique timestamp-hash prefix, enforcing maxBytes and returning the saved file metadata.

#### `type TokenExtractOptions`
TokenExtractOptions customizes the header, cookie, and query parameter names inspected by ExtractRequestTokenWithOptions. Zero-value fields use package defaults.
```go
type TokenExtractOptions struct {
	HeaderName	string
	CookieName	string
	QueryParamName	string
	DisableQuery	bool
}
```


## `github.com/ofamtools/o-mdweb/webtls` (`package webtls`)

Package webtls provides local LAN IPv4 discovery and self-signed ECDSA P-256 TLS certificate generation for optional local HTTPS web servers.

### Constants
```go
const (
	// DefaultCertFileName is the default certificate filename inside a data directory.
	DefaultCertFileName	= "web-tls.crt"
	// DefaultKeyFileName is the default private key filename inside a data directory.
	DefaultKeyFileName	= "web-tls.key"
	// DefaultCommonName is the default X.509 Subject CommonName for generated certs.
	DefaultCommonName	= "Local Web UI"
	// DefaultOrganization is the default X.509 Subject Organization for generated certs.
	DefaultOrganization	= "Local Web"
	// DefaultCertValidity is the default lifetime for generated self-signed certs.
	DefaultCertValidity	= 365 * 24 * time.Hour
	// DefaultRenewBefore is how soon before expiry an existing cert is regenerated.
	DefaultRenewBefore	= 7 * 24 * time.Hour
)
```

### Functions
- `func EnsureSelfSignedCert(dataDir string) (certPath, keyPath string, err error)` — EnsureSelfSignedCert ensures web-tls.crt and web-tls.key exist in dataDir with mode 0600 and valid SANs for localhost, 127.0.0.1, ::1, and current LAN IPv4s.
- `func EnsureSelfSignedCertWithOptions(dataDir string, opts CertOptions) (certPath, keyPath string, err error)` — EnsureSelfSignedCertWithOptions ensures a self-signed certificate and private key exist in dataDir with mode 0600 using the parameters in opts.
- `func IsWildcardAddr(addr string) bool` — IsWildcardAddr reports whether addr binds all interfaces (0.0.0.0, ::, or empty host).
- `func LANURL(rawURL string) string` — LANURL builds a reachable LAN URL (e.g. http://192.168.1.42:7420) from a wildcard or non-loopback listen URL. Returns "" when no LAN IPv4 is available.
- `func LoadTLSConfig(dataDir string) (*tls.Config, error)` — LoadTLSConfig returns a TLS 1.2+ server config backed by the self-signed cert in dataDir (or an ephemeral in-memory self-signed cert when dataDir is empty).
- `func LoadTLSConfigWithOptions(dataDir string, opts CertOptions) (*tls.Config, error)` — LoadTLSConfigWithOptions returns a TLS 1.2+ server config backed by a self-signed cert configured with opts (stored in dataDir, or ephemeral in memory when dataDir is empty).
- `func LocalLANIPv4s() []string` — LocalLANIPv4s returns non-loopback, non-link-local IPv4 addresses on active network interfaces, ordered with private RFC1918 LAN addresses first.
- `func LoopbackURL(rawURL string) string` — LoopbackURL rewrites a wildcard listen URL (e.g. http://0.0.0.0:7420) to 127.0.0.1:<port>.

### Types
#### `type CertOptions`
CertOptions customizes self-signed certificate generation, renewal, and filenames. Zero-value fields fall back to package defaults.
```go
type CertOptions struct {
	CommonName	string
	Organization	string
	CertFileName	string
	KeyFileName	string
	ExtraDNSNames	[]string
	ExtraIPs	[]string
	Validity	time.Duration
	RenewBefore	time.Duration
}
```

