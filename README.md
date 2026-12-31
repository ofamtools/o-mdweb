<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img alt="o-mdweb" src="assets/banner-light.svg" width="760">
  </picture>
  <br>
  <a href="https://github.com/ofamtools/o-mdweb/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/ofamtools/o-mdweb"></a>
  <a href="https://pkg.go.dev/github.com/ofamtools/o-mdweb"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/ofamtools/o-mdweb.svg"></a>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/ofamtools/o-mdweb"></a>
  <a href="https://ofam.dev/"><img alt="ofam.dev" src="https://img.shields.io/badge/ofam.dev-o--mdweb-ffb43a?labelColor=2a1a12"></a>
</p>

<p align="center">
  Interactive Markdown, Mermaid, and local file web viewer library for Go with zero external dependencies, paired with reusable local web authentication and self-signed TLS subpackages.
</p>

Module `github.com/ofamtools/o-mdweb` · requires Go 1.26 or newer · zero external dependencies · see [API.md](API.md) for the complete agent-readable API reference.

## Install

```sh
go get github.com/ofamtools/o-mdweb@latest
```

## Package Map

| Package | Import Path | Responsibility |
| --- | --- | --- |
| `mdweb` | `github.com/ofamtools/o-mdweb` | Interactive Markdown/Mermaid/file web UI, 7-method `Service` facade, `Handler`, span-preserving `ApplyMutation`, `IndexStore`, live SSE watch, and isolated preview proxy |
| `webauth` | `github.com/ofamtools/o-mdweb/webauth` | Local `0600` auth token files, authenticated loopback URL handoff, safe redirects, customizable HTML login page, `ActionPolicy`, path scoping, and atomic uploads |
| `webtls` | `github.com/ofamtools/o-mdweb/webtls` | Local LAN IPv4 discovery, loopback/LAN URL helpers, and self-signed ECDSA P-256 TLS 1.2+ certificate generation and renewal |

## Architecture

```mermaid
flowchart LR
  Browser["Browser Client (HTML + SSE)"] --> TLS["webtls (Optional Local HTTPS)"]
  TLS --> Auth["webauth (Token, Login & Path Scope)"]
  Auth --> Service["mdweb.Service / Handler"]
  Service --> Parser["ParseMarkdown & ApplyMutation"]
  Service --> Render["RenderDocumentHTML & RenderFullPage"]
  Service --> Index["IndexStore (Sources & MD+HTML Pairs)"]
  Service --> Proxy["Isolated Preview Proxy & File Server"]
```

## Quick Start

Open and render a root-jailed Markdown document and serve the live interactive viewer on loopback:

```go
package main

import (
	"context"
	"fmt"
	"log"

	mdweb "github.com/ofamtools/o-mdweb"
)

func main() {
	svc := mdweb.New(mdweb.Config{
		RootDir:   "./docs",
		IndexPath: "memory",
	})
	defer svc.Close()

	doc, err := svc.Open("README.md")
	if err != nil {
		log.Fatal(err)
	}
	rendered, err := svc.Render(doc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("rendered %q (%d bytes)\n", rendered.Title, len(rendered.FullHTML))

	url, err := svc.Serve(context.Background(), "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("listening at", url)
}
```

## Design Principles & Testing

- **Zero external dependencies:** Verified statically by `TestZeroExternalDependencies` — every package depends exclusively on the Go standard library.
- **Root-jail & atomic persistence:** `Service` (`Serve`, `Handler`, `Open`, `Save`, `Watch`, `Render`, `Close`) rejects path traversal and symlink escapes outside `RootDir`, writes files atomically, and patches interactive Markdown widgets by exact UTF-8 byte `SourceSpan`.
- **Composable local web security:** Pair `mdweb.Handler` with `webauth` (`GenerateAuthToken`, `ExtractRequestToken`, `ServeLoginPage`, `ActionPolicy`) and `webtls` (`LoadTLSConfig`, `EnsureSelfSignedCert`) for authenticated local or LAN HTTPS access.

```sh
go test -race ./...
```

## In the o-family

Part of the [ofam.dev](https://ofam.dev/) stack of modular Go libraries powering [mabuchii](https://ofam.dev/mabuchii/).
