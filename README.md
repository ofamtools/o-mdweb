# o-mdweb

Interactive Markdown, Mermaid, and local file web viewer library for Go (standard library only).

## Install

```bash
go get github.com/ofamtools/o-mdweb
```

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
