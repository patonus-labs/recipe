# 12. Project layout and tooling

Layout is not decoration. It determines what users can import, what they can
depend on, what the go command includes in a module, and how easy the code is to
navigate. Tooling turns those decisions into a repeatable build.

## Rules at a glance

- Start flat: a small library is a package at the module root.
- Use `internal/` early and often; it is the main API-surface tool.
- Add `cmd/` only when the repository ships commands.
- Do not create `util`, `common`, `helpers`, `api`, `types`, `models`, or `lib`
  dumping grounds.
- Package by domain, not by layer.
- Do not use `pkg/` for a library; it adds a path element and no enforcement.
- Keep `go.mod` minimal: a deliberate `go` line, no `replace`, `tool` only for
  generators.
- Run `gofmt`, `go vet`, `staticcheck`/`golangci-lint`, and `govulncheck` in CI.
- Test the oldest Go version you claim and the newest supported one.
- Use `//go:build`, not `// +build`; use `go:embed` carefully and expose
  `fs.FS`, not `embed.FS`.
- Mark generated code exactly; make generation reproducible.
- Run `go fix` on a branch after each toolchain upgrade.

## 12.1 The official layout

The official guide is [Organizing a Go module](https://go.dev/doc/modules/layout).
It describes a small set of patterns:

```
# Basic package
project-root/
├── go.mod
├── modname.go
└── modname_test.go

# Package with implementation details
project-root/
├── go.mod
├── modname.go
├── modname_test.go
└── internal/
    ├── auth/
    └── hash/

# Package and commands
project-root/
├── go.mod
├── modname.go
├── internal/
├── cmd/
│   ├── prog1/main.go
│   └── prog2/main.go
└── testdata/
```

Only a few names have toolchain behavior:

| Path | Behavior |
|---|---|
| `internal/` | Importable only by code under the parent of `internal`; enforced by the go command |
| `testdata/` | Ignored by package matching; available to tests |
| `vendor/` | Main-module dependencies; ignored in dependencies and module zips |
| `.` or `_` prefix | Ignored by package patterns |
| A directory with `go.mod` | A separate module, excluded from the parent's `./...` |

`pkg/`, `api/`, `types/`, `models/`, `docs/`, `examples/`, `scripts/`, and
`third_party/` have no special toolchain meaning. `pkg/` is a community
convention for applications, not an official recommendation. For a library it
adds an import path element and no enforcement; use the module root or
`internal/`.

### Start flat, split for a reason

A basic library has its package at the module root:

```go
module example.com/widget

package widget
```

Users import `example.com/widget`, not `example.com/widget/pkg/widget`.

Split into subpackages when:

- **Privacy:** implementation details belong in `internal/`.
- **Independent utility:** a subpackage is useful on its own and has a coherent
  name.
- **Dependency isolation:** a subpackage pulls in a heavy dependency that the
  core should not require.
- **Navigation:** the package is genuinely too large to navigate, and the split
  follows domain boundaries.

Do not split when:

- The pieces are always imported together.
- The split only exists to avoid a cycle; fix the design instead.
- The package name would be a layer (`handlers`, `services`, `models`,
  `repositories`).
- The split creates exports only to cross the boundary.

If a user must import two packages to use either one meaningfully, combine them.
If you cannot name a package with a meaningful prefix for its contents, the
boundary is probably wrong.

### `internal/`

`internal/` is the simplest way to keep an API private. The go command enforces
that only code under the parent directory can import it. Start implementation
packages there and promote them only when an external user exists and you are
willing to support them.

Do not create an `internal/` package just to hide a single helper; if it belongs
to the public type's implementation, keep it in the same package. Do not expose
an `internal/` type in a public signature; users cannot name it.

### `cmd/`

`cmd/` is a convention, not a requirement. It is useful in a mixed repository
that provides both importable packages and installable commands:

```
cmd/
├── widgetctl/main.go
└── widgetd/main.go
```

Users install with `go install example.com/widget/cmd/widgetctl@latest`. Shared
command code belongs in `internal/`, not in a `cmd/internal` that every command
must import.

## 12.2 Package boundaries

A package is a naming and visibility boundary. It should be cohesive: a user
should be able to describe what it does in one sentence.

- **Avoid `util`, `common`, `misc`, `helpers`, `api`, `types`, `interfaces`,
  `models`, and `lib`.** They give no signal, accumulate unrelated code, and
  become dependency magnets ([Package Names](https://go.dev/blog/package-names)).
- **Package by domain, not layer.** `recipe`, `schema`, and `normalize` are
  domains; `handlers`, `services`, and `repositories` are layers. Layer packages
  tend to force cycles and export internals.
- **Import cycles are illegal.** Fix them by moving shared types down, merging
  packages, or defining a small interface in the consumer. An interface created
  only to break a cycle is often a sign of misstructured packages.
- **Keep the exported surface small.** Every export is a promise. If in doubt,
  leave it out.
- **Use `internal/` for implementation.** It is cheaper to promote a package
  later than to remove a public one.

The package name is part of every call site. `http.Server` is better than
`http.HTTPServer`; `recipe.Recipe` is better than `recipe.RecipeData`.

## 12.3 Files

File names are convention, not API. A practical organization:

```
widget/
├── doc.go          // package comment only (optional)
├── widget.go       // core type
├── options.go      // Option and WithX
├── errors.go       // ErrX and *XError
├── example_test.go // package widget_test; playable examples
├── widget_test.go  // tests
└── testdata/       // fixtures
```

- `doc.go` is optional; use it when the package comment is long or no file is the
  obvious home.
- **One type per file is not a Go convention.** Files should be focused enough
  that a maintainer can guess where something lives.
- Test files end in `_test.go`; `package foo_test` is compiled separately and
  linked into the test binary.
- `testdata/` is ignored by the go tool but included in module zips. Keep it
  small and review what you ship.
- Platform files use `name_GOOS.go`, `name_GOARCH.go`, or
  `name_GOOS_GOARCH.go`; `_test` is stripped before the suffix is interpreted.
- Build constraints use `//go:build`; `// +build` is obsolete. `gofmt` adds the
  new form, and `go fix` removes the old.
- `//go:embed` requires importing `embed` (blank for `string`/`[]byte`), sits
  above a package-level variable, and cannot escape the module or follow
  symlinks. Directory patterns skip `.`/`_` files unless you use `all:`.
- `//go:generate` lines start at the beginning of a comment, with no space in
  `//go`. Generation does not parse the file, so directives inside strings still
  run.
- Generated files must contain a line matching
  `^// Code generated .* DO NOT EDIT\.$` before the first non-comment text.
- Prefer `tool` directives plus `go tool` for generators (Go 1.24+) over a
  `tools.go` blank-import file.

### Embedding files

Accept `fs.FS` in public APIs, not `embed.FS`; `embed.FS` implements `fs.FS`,
so callers can pass it, but tests and alternative implementations can pass
`fstest.MapFS` or `os.DirFS`. Use `fs.Sub` to expose a subtree, `fs.ReadFile` for
one file, and `http.FS` or `template.ParseFS` at the boundary.

Embedding is for static assets that must ship with the binary: templates,
schemas, default configs. It is not a database or a substitute for a filesystem
abstraction. Document the size of large embedded assets; they increase every
consumer's binary.

## 12.4 Naming

Most naming rules are convention, not compiler enforcement. Follow them because
they make code predictable.

- **Packages:** short, lower-case, single-word, no underscores or mixedCaps.
  Avoid names that collide with popular standard packages. "Singular" is not
  official: `strings`, `bytes`, `errors`, `maps`, and `slices` are plurals.
- **Exported names:** MixedCaps, no underscores (except test names such as
  `TestFoo_DoesBar`). Initialisms keep case: `URL`, `ID`, `HTTP`, `ServeHTTP`,
  `xmlHTTPRequest`, `appID`.
- **Receivers:** one or two letters, consistent, derived from the type. Never
  `this`, `self`, or `me`.
- **Constructors:** `New` returns a ready value, usually `*T`; `NewX` when the
  type is not the package's namesake; `Open` for an existing resource; `Create`
  for a new or truncated one; `Parse` for text; `MustX` for panic-on-error
  initialization and tests.
- **Errors:** `ErrX` for sentinels, `XError` for types. `io.EOF` is a historical
  exception. Document pointer vs value and wrapping.
- **`Config` vs `Options`:** no official rule. `Config` is loaded configuration;
  `Options` is optional behavior; functional options use `type Option
  func(*options)` and `New(..., opts ...Option)`.
- **Interfaces:** one-method interfaces take the method plus `-er` (`Reader`,
  `Writer`, `Formatter`). Do not reuse `Read`, `Write`, `Close`, `String`, or
  `ServeHTTP` with different semantics.
- **Avoid `Interface` and `Impl` suffixes.** `store.Store` is fine;
  `StoreInterface` stutters.

## 12.5 Formatting and linting

- **`gofmt` is effectively mandatory.** It is not language law, but it is
  universal and checked by the Go project and Google. Do not configure it; change
  the code.
- **`goimports`** adds/removes imports and groups standard-library imports first.
  Use it or an editor equivalent.
- **`gofumpt`** is a stricter community formatter. Adopt it only by team
  agreement; it is not official.
- **`go vet`** is the official heuristic checker. `go test` runs a curated subset
  and fails on it; `go vet ./...` runs all. Since Go 1.27, the subset includes
  `stdversion`.
- **`staticcheck`** is the highest-value community linter: bugs, concurrency,
  tests, simplifications, and style. It is not official, but it catches real
  problems.
- **`golangci-lint`** aggregates linters. Use a small, justified set: `errcheck`,
  `govet`, `ineffassign`, `staticcheck`, `unused`, plus `bodyclose`, `errorlint`,
  `nilerr`, `misspell`, and `nolintlint`. `gosec` is useful for security-sensitive
  code. Avoid noisy size/style linters unless the team agrees.
- **`//nolint` must name a linter and a reason.** `//nolint:errcheck // closing
  a read-only file cannot fail` is acceptable; a bare `//nolint` hides findings.
- **Pin the toolchain.** Go 1.27's `gofmt` can produce small whitespace changes
  on code formatted by older versions; a CI formatting check must use the same
  toolchain as the code.

## 12.6 CI baseline

A sensible library CI matrix:

- **Go versions:** the oldest version allowed by the `go` line, plus the newest
  supported release. A `go 1.27.0` module cannot be built by Go 1.26, so do not
  claim 1.26 support without lowering the line and testing it.
- **Operating systems:** Linux, macOS, and Windows. Run the race detector on
  Linux (it requires cgo and is slower).
- **Checks:**
  - `go mod tidy` produces no diff.
  - `gofmt -l .` is empty; `.gitattributes` sets `*.go text eol=lf`.
  - `go vet ./...` is clean (includes `stdversion`).
  - `go test ./...` passes on every OS.
  - `go test -race -shuffle=on -covermode=atomic -coverprofile=coverage.out ./...`
    passes on Linux.
  - `staticcheck ./...` or `golangci-lint run` is clean.
  - `govulncheck ./...` is clean.
  - A short fuzz run per package (optional, but useful for parsers).
  - `gorelease -base=latest` passes on the release PR.
- **Environment:** `GOWORK=off` for multi-module repos, `GOTOOLCHAIN=local` to
  test the installed toolchain rather than downloading one, and no global
  `GOFLAGS=-mod=mod`.
- **Release jobs:** `fetch-depth: 0` for `gorelease`, and a separate tag job so a
  release cannot be published from a dirty tree.

A minimal GitHub Actions shape:

```yaml
name: ci
on:
  push: { branches: [main] }
  pull_request:
permissions:
  contents: read

jobs:
  test:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]
        go: ['1.27.x'] # add 1.26.x only if the go line allows it
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: ${{ matrix.go }}
          cache: true
      - run: go mod tidy && git diff --exit-code -- go.mod go.sum
      - name: gofmt
        shell: bash
        run: test -z "$(gofmt -l .)"
      - run: go vet ./...
      - run: go test ./...
      - if: runner.os == 'Linux'
        run: go test -race -shuffle=on -covermode=atomic -coverprofile=coverage.out ./...
```

Add a lint job (`golangci-lint`), a `govulncheck` job, and a release job with
`gorelease`. Do not enable fuzzing for multiple packages in one `go test`
invocation; `-fuzz` accepts one target.

## 12.7 Tooling reference

- `go env -w` writes per-user configuration; set CI environment variables
  explicitly.
- `GOTOOLCHAIN=auto` may download a toolchain based on `go`/`toolchain`;
  `GOTOOLCHAIN=local` forces the installed one. Document which your CI uses.
- `GOMODCACHE` and `GOCACHE` are caches. `GOPATH` is legacy.
- `GOPROXY` defaults to `https://proxy.golang.org,direct`; keep `GOSUMDB` on;
  use `GOPRIVATE` only for private dependencies.
- `go work` lists modules; `GOWORK=off` disables it. Do not commit `go.work` for
  a single-module library.
- `go tool` runs `tool`-declared executables (Go 1.24+).
- `go version -m binary` prints embedded module versions and VCS metadata.
- `go list` introspects packages and modules; `go list -m -u all` reports
  updates and retractions.
- `go doc` is the terminal documentation viewer. `go doc -all`, `-u`, `-src`,
  `-cmd`, and `-short` are useful. Go 1.27 adds `-ex` for examples and
  `package@version` for released docs.
- `pkgsite` is the pkg.go.dev server: `go install
  golang.org/x/pkgsite/cmd/pkgsite@latest`, then `pkgsite -open .`.
- `godoc` is gone; Go 1.26 deleted `cmd/doc` and `go tool doc`. Use `go doc`.

## 12.8 `go fix` and `stdversion`

Go 1.26 rebuilt `go fix` around the vet analysis framework. Go 1.27.4 registers
26 analyzers, including `any`, `errorsastype`, `mapsloop`, `minmax`, `newexpr`,
`omitzero`, `rangeint`, `stringscut`, `stringsseq`, `testingcontext`,
`waitgroupgo`, `atomictypes`, `embedlit`, `slicesbackward`, and `unsafefuncs`.

Workflow:

1. Upgrade the toolchain on a clean tree.
2. Run `go fix ./...` (or `go fix -diff ./...` to preview).
3. Review every change as if a contributor wrote it.
4. Run tests on every supported GOOS/GOARCH; platform files may need separate
   passes.
5. Commit the result with the toolchain bump.

`//go:fix inline` (Go 1.26+) lets you mark a deprecated function or constant so
the inliner rewrites callers. Pair it with a `Deprecated:` comment and keep a
test for the old API until removal.

`stdversion` reports standard-library symbols that are too new for the Go
version in force, based on the `go` directive and build tags. `go vet` includes
it since Go 1.23; `go test` runs it by default since Go 1.27. It skips modules
declaring a `go` line below 1.21, so an old line removes the protection. Keep the
line at the oldest version you test and use per-file `//go:build go1.N` when one
file needs a newer API.

## 12.9 Checklist

- [ ] The module root is the primary package, or the repo is explicitly a
      multi-package/module layout.
- [ ] Implementation details live in `internal/`; commands live in `cmd/`.
- [ ] No `util`, `common`, `helpers`, `api`, `types`, `models`, or `lib` package.
- [ ] Packages are named by domain, not layer; there are no import cycles.
- [ ] `pkg/` is absent unless there is a documented, non-standard reason.
- [ ] `go.mod` has a deliberate `go` line, no `replace`, and only intentional
      `tool` directives.
- [ ] `go.sum` is committed; `go mod tidy` produces no diff.
- [ ] `gofmt` is clean; `go vet` and `staticcheck`/`golangci-lint` are clean.
- [ ] Every `//nolint` names a linter and a reason.
- [ ] CI tests the minimum and latest Go versions on the supported OS matrix.
- [ ] Race tests run on Linux; `govulncheck` runs on every push.
- [ ] `//go:build` is used, not `// +build`; generated files carry the exact
      marker.
- [ ] `go fix` has been run after the last toolchain upgrade and the diff was
      reviewed.
- [ ] The README, changelog, license, and security policy are present and
      current.
