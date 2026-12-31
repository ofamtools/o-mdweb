# o-mdweb

Interactive Markdown, Mermaid, and local file web viewer library for Go (standard library only), plus reusable local web authentication and self-signed TLS subpackages.

## Install

```bash
go get github.com/ofamtools/o-mdweb
```

## Packages

- `github.com/ofamtools/o-mdweb` — Interactive Markdown/Mermaid/file web UI and 7-method `Service` facade.
- `github.com/ofamtools/o-mdweb/webauth` — Local auth token files, authenticated loopback handoff URLs, safe redirects, configurable HTML login page, request token/action policy helpers, path scoping, and atomic upload saving.
- `github.com/ofamtools/o-mdweb/webtls` — Local LAN IPv4 discovery, wildcard/loopback/LAN URL helpers, and self-signed ECDSA P-256 TLS certificate generation.

## Facade (`Service`)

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

- Zero external dependencies (Go standard library only).
- Enforces root-jail path boundaries and atomic file writes.
- Supports live SSE reload, interactive document index, folder picker, directory browsing, side-by-side HTML preview, and isolated localhost proxy origins.
