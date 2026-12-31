# o-mdweb — Agent Instructions

Module: `github.com/ofamtools/o-mdweb` (Go 1.26+)

## 1. What This Package Owns (vs `mabuchii` & Sibling `o-*` Libraries)

`o-mdweb` owns the interactive Markdown, Mermaid, and local file web viewer library, local web authentication, and self-signed LAN TLS across its 3 packages:
- `github.com/ofamtools/o-mdweb` (`mdweb`) — Interactive Markdown/Mermaid/file web UI, 7-method `Service` facade, HTTP `Handler`, span-preserving `ApplyMutation`, `IndexStore`, live SSE watch, and isolated preview proxy
- `github.com/ofamtools/o-mdweb/webauth` — Local `0600` auth token files, authenticated loopback URL handoff, safe redirects, customizable HTML login page, `ActionPolicy`, path scoping, and atomic uploads
- `github.com/ofamtools/o-mdweb/webtls` — Local LAN IPv4 discovery, loopback/LAN URL helpers, and self-signed ECDSA P-256 TLS 1.2+ certificate generation and renewal

**Dependency & ownership boundaries:**
- **Zero external dependencies:** keep `o-mdweb` 100% Go standard-library-only.
- **Zero circular dependencies back to `mabuchii`:** never import `mabuchii` or any app-level package (`boundary_test.go` enforces library boundaries).
- **Keep domain work in its owner:** terminal Markdown parsing/rendering belongs in `o-tui/markdown` and `o-tui/reader`; Mabuchii record storage, MCP routes, and TUI belong in `mabuchii`. Reusable web Markdown/Mermaid viewing, mutations, preview proxying, `webauth`, and `webtls` belong HERE first, then get bumped in `mabuchii`.

## 2. Constitutional Laws & Architectural Principles (Zero Exceptions)

Every change in `o-mdweb` MUST uphold the o-family foundations:
1. **Complete Transparency:** Zero hidden concepts, hidden fields, or hidden behavior. Never add hiding/omission props (`FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*`, `InternalOnly`).
2. **The Enabling Principle:** Expose document browsing, rendering, mutation, and preview capabilities cleanly; enforce only genuine security boundaries (root jailing, auth token scoping), never artificial CRUD limitations.
3. **The Only Exception Is No Exceptions (Instances Are Data, Code Is Only the System):** Drive themes, index sources, routes, policies, and login templates from caller data/configuration rather than hardcoded app-specific special cases.
4. **Stop Looking for Limitations:** Never invent limitations or workarounds out of assumptions. If you hit an apparent limitation, stop and document it for the owner before writing code.
- **Data-From-Behavior:** Keep Markdown parsing, span patching, and HTML rendering pure and separate from HTTP transport, filesystem watch, and auth middleware.
- **3-Bucket Rule:** Never hardcode magic policy numbers (timeouts, poll intervals, upload size limits, cert renewal windows) without caller-configurable fields/options; never hardcode Mabuchii-specific copy or key hints.
- **Strict Encapsulation:** Zero exported mutable state fields on stateful structs (`Service`, `Handler`, `IndexStore`), zero cross-receiver private field access, method-only boundaries, and full race safety (`-race`).

## 3. Reviewer Mandate

Reviewers (human or agent) MUST actively audit every diff for:
- Constitutional Law violations (hidden fields/behavior, artificial restrictions, app-specific special cases, unapproved limitations)
- Principle regressions (path-traversal or auth-scope holes, magic policy numbers without configuration, Data-From-Behavior leaks, race conditions)
- Encapsulation leaks or dependency-boundary violations (introducing external deps, importing `mabuchii`)
- Misplaced ownership (Mabuchii record/store semantics pushed into `o-mdweb`, or reusable Markdown web viewer/proxy/auth/TLS logic duplicated in `mabuchii/internal/`)

Flag any violation as **`REVISE`** with file, line, violated rule, and required fix.

## 4. Build, Test & Release Convention

```bash
gofmt -l .   # must print nothing
GOWORK=off GOFLAGS=-trimpath ~/bin/heavy bash -c 'go vet ./... && go test -race -count=1 ./...'
```

- Regenerate `API.md` when exported APIs change: `go run ofam.dev/o-archtest/cmd/apidoc@latest -root . -out API.md`.
- Commit cleanly on `main`, tag semver (`vX.Y.Z`), push `main` and the tag, then bump `github.com/ofamtools/o-mdweb` in `~/proj/mabuchii`.
