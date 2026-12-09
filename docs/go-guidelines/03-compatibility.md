# 3. Compatibility and releases

A Go library's compatibility contract is larger than the language's. The Go 1
promise covers the language and the standard library, not your API, your
behavior, or your module's release process. This chapter is about the mechanics
that let users upgrade without fear: semantic versioning, `go.mod` directives,
minimum Go versions, deprecation, release validation, and publishing.

## Rules at a glance

- Treat the Go 1 promise as a floor, not your library's contract. Semver is
  stricter, and your users are stricter still.
- The `go` line is a hard minimum and a language switch. Raising it raises your
  consumers' line; do it in a minor release and announce it.
- Default to the oldest supported Go release (`go 1.26.0` as of December 2026);
  use the newest only when a feature is part of the value proposition.
- `toolchain` is a suggestion for the main module only. Libraries generally do
  not need it.
- `tool` (Go 1.24) replaces `tools.go`; `ignore` (Go 1.25) keeps directories out
  of package patterns.
- Never ship `replace` or `exclude` in a library; consumers ignore them.
- Commit `go.sum`; do not vendor a library; do not commit `go.work`.
- Semantic versioning is enforced by import paths: v2+ requires `/v2`.
- Add, don't change: most "we need a v2" cases fit a minor release.
- Deprecate with a `// Deprecated:` paragraph, ship the replacement first, and
  remove only in a major version.
- Retract bad versions; never delete or retag them.
- Run `gorelease`, an API diff, `go vet`, and `govulncheck` before every release.
  A green report is necessary, not sufficient.

## 3.1 The Go 1 promise is a floor

The [Go 1 compatibility document](https://go.dev/doc/go1compat) promises **source
compatibility** for the language specification and the standard library API.
It explicitly does not guarantee:

- Binary compatibility between releases. Programs must be recompiled.
- Performance.
- Unspecified behavior.
- Bug-free behavior: bugs may be fixed, and programs depending on them may
  break.
- Security fixes that require a compatibility break.
- Unkeyed composite literals after a struct gains a field.
- Embedded-method collisions after a type gains a method.
- Dot imports, `unsafe`, `golang.org/x/*`, `syscall`, or operating-system
  interfaces.
- Toolchain behavior.

The promise is also weaker than semantic versioning. It permits adding exported
fields and methods, and it permits behavior changes that the Go team considers
bug fixes. A library should be stricter: adding a field that breaks `==`,
changing a documented default, or changing an error contract can break real
users even when the compiler is happy.

This is why the rest of this chapter treats "compatible" as "a reasonable user
would not need to change code or behavior." That is the standard your users
apply, not the Go 1 document.

## 3.2 The `go.mod` contract in 2026

`go.mod` is not just dependency metadata. It declares the module path, the
minimum Go version, the language version, the toolchain suggestion, and the
release's dependency graph.

| Directive | Since | Honored in | Effect |
|---|---|---|---|
| `module` | 1.11 | main and deps | Module path; optional `// Deprecated:` comment |
| `go` | 1.12; mandatory 1.21 | main and deps | Minimum toolchain, language version; main module also selects GODEBUG defaults |
| `toolchain` | 1.21 | main only | Suggested toolchain; ignored in dependencies; not auto-written since 1.25 |
| `godebug` | 1.23 | main only | GODEBUG defaults; dependency settings are ignored |
| `require` | 1.11 | main and deps | Minimum versions for MVS |
| `tool` | 1.24 | main | Executable dependency run with `go tool`; replaces `tools.go` |
| `ignore` | 1.25 | main | Excludes directories from `./...` and `all`; still included in module zips |
| `exclude` | 1.11 | main only | Drops a version from the graph |
| `replace` | 1.11 | main and `go.work` | Substitutes module contents; ignored in dependencies |
| `retract` | 1.16 | from `@latest` | Hides bad versions from selection and upgrades |

### The `go` line

Since Go 1.21, the `go` line is a **hard minimum**:

- A toolchain older than the line refuses to load the module.
- The compiler enforces the language version for the module's files.
- A module's line must be greater than or equal to every dependency's line.
- For the main module only, the line selects GODEBUG defaults.

It is also a **compatibility event**. Raising your line forces every consumer to
raise theirs; `go mod tidy` in a `go 1.24.0` module that requires a `go 1.27.0`
module will rewrite the main module to `go 1.27.0`. That is a silent toolchain
upgrade for users who never changed their code.

Rules:

- Raise the `go` line only in a **minor** release, never a patch. State the new
  minimum in the release notes and name the last release that supported the old
  one.
- Set the line deliberately. `go mod init` behavior has changed: Go 1.26.0 wrote
  `go 1.(N-1).0`, but that was reverted in Go 1.26.1, and Go 1.27.4 writes
  `go 1.27.4` ([issue #77653](https://go.dev/issue/77653)). Do not trust the
  generated value.
- Use the full `1.26.0` form when the minimum matters. A bare `1.26` is satisfied
  by release candidates; `1.26.0` is not.

### The `toolchain` line

`toolchain` is a **suggestion**, not a requirement, and it only has effect in the
main module. It is ignored in dependencies. Since Go 1.25, the go command no
longer writes a `toolchain` line when it bumps the `go` line; this is verified
against the 1.25 release notes and the 1.27 toolchain, although some reference
docs still describe the old behavior. For a library, adding one mostly churns
your repository; leave it out unless your development team needs a specific
toolchain for reproduction.

`GOTOOLCHAIN=auto` lets the go command download and verify a newer toolchain;
`local` refuses modules that require a newer version; downloads require the
checksum database unless disabled. Document any non-default `GOTOOLCHAIN` in your
development docs, not as a consumer requirement.

### `tool` and `ignore`

Go 1.24's `tool` directive replaces the old `tools.go` pattern:

```go
tool (
    golang.org/x/tools/cmd/stringer
    golang.org/x/vuln/cmd/govulncheck
)
```

Add tools with `go get -tool path@version`; run them with `go tool stringer`.
This keeps tool dependencies in `go.mod` and out of your package imports.

Go 1.25's `ignore` directive removes directories from `./...` and `all`:

```go
ignore ./testdata ./examples/broken
```

Ignored directories are still included in module zips. Use `ignore` for
fixtures, examples that intentionally do not compile, and large test data, not
as a security boundary.

### Hygiene

- **`replace` and `exclude` are main-module-only.** A consumer ignores both in a
  dependency. Never ship them in a library; they create a false sense of
  resolution.
- **`go.sum` is not a lock file.** It records module content hashes; selection
  lives in `go.mod`. Commit it for reproducible CI, but do not hand-edit it.
- **The checksum database authenticates content, not authorship.** It proves the
  bytes did not change, not who tagged them. Signed tags are a convention the go
  command does not verify.
- **`go mod verify` checks the module cache**, not `go.sum`.
- **Do not vendor a library.** Vendoring is an application concern; `vendor/` is
  excluded from module zips and bloats consumers.
- **Do not commit `go.work`.** Workspaces are development tools; CI should build
  the module, not the workspace.
- **Run `go mod tidy` and check that it produces no diff.** A dirty `go.mod` or
  `go.sum` is a release blocker.

## 3.3 Semantic versioning and module paths

Go enforces semantic import versioning:

- `v0.x.y` makes no stability promise. It may break, but users still depend on
  it; avoid gratuitous breakage.
- `v1.x.y` promises backward compatibility within the major version.
- `v2.0.0` and later require a `/vN` suffix on the module path: `example.com/mod/v2`.
  The v2 module is a distinct module with a distinct history and distinct types.
- `+incompatible` is a legacy escape hatch for v2+ tags in a repository without
  a `go.mod`. It is never the right target for new work.
- Pseudo-versions are generated by the go command from a commit; never
  hand-write one.
- Build metadata (`+meta`) is ignored for version ordering and is not usable for
  releases.

### What change needs which release?

| Change | Release | Why |
|---|---|---|
| Docs, internal refactor, no API or behavior change | patch | No API diff |
| Bug fix restoring documented behavior | patch | Restores the contract |
| New function, type, constant, or concrete-type method | minor | Additive |
| New comparable field on an exported struct | minor | Keyed literals still work; `==` still works |
| New non-comparable field (slice, map, func) | **major** | Breaks `==` and map-key use |
| New method on an exported interface | **major** | Breaks every external implementation |
| Signature change, rename, removal, type change | **major** | Breaks compilation |
| Deprecation notice with a shipped replacement | minor (patch acceptable) | No API removal |
| Observable behavior change that can break callers | **major**, or minor with opt-in | Semver covers documented functionality |
| Raise the `go` line or drop a Go release | minor + announcement | Forces consumer toolchains up |
| Dependency minor/major upgrade | minor | Changes the build graph |
| Retraction-only release | patch, must sort above the retracted version | Selection filter |
| Security fix | patch on every supported line | Separate release per line |
| First v2+ release | new `/vN` path, `vN.0.0` | Semantic import versioning |

The "new non-comparable field" row surprises people. Adding `Tags []string` to an
exported struct is source-compatible for keyed literals, but it makes the struct
non-comparable, so `==` and map keys stop compiling. Treat that as breaking.
If you need to reserve the right to add fields while keeping comparability, a
zero-width `[0]func()` field is the conventional trick; document it.

## 3.4 Choosing a minimum Go version

The official support window is two major releases: each release is supported
until two newer major releases exist. As of December 2026, that means **Go 1.26
and Go 1.27**. Go 1.25 is no longer supported.

A reasonable library policy:

1. **Default to the oldest supported release: `go 1.26.0`.** This excludes no
   supported user. Use the full `1.26.0` form.
2. **Use `go 1.27.0` only when a 1.27 feature is part of the value proposition**
   (generic methods, `encoding/json/v2`) or the implementation genuinely needs
   it. Say so in the README and release notes.
3. **Bump only in a minor release**, never a patch, and announce it.
4. **Test the minimum and the latest** in CI:
   `GOTOOLCHAIN=go1.26.x go test ./...` and `go test ./...` on 1.27.x.
   Add `tip` if you want early warning.
5. **Publish a support statement**: "supports the two most recent Go releases;
   security fixes on the oldest supported minor."

This repository currently declares `go 1.27.0`. That is fine for a v0 library
and for a library that uses 1.27 features, but it should be a deliberate choice
before v1.0.0. If broad adoption matters more than 1.27-only features, lower the
line to `1.26.0` and test both.

### Per-file language versions

A build constraint can raise the language version for one file without raising
the module's minimum:

```go
//go:build go1.27

package recipe
```

A `go1.27` file is compiled only by Go 1.27+ and may use 1.27 language features
and standard-library symbols; older toolchains skip it. The module's exported
API must remain identical across both paths. This is the clean way to adopt a
new feature while keeping an older minimum, but it doubles the code paths you
must test.

Go 1.27's `go test` runs the `stdversion` vet check by default, which reports
standard-library symbols that are too new for the file's effective Go version.
That catches accidental 1.27 usage in a 1.26 module.

## 3.5 Deprecation and removal

The mechanism is a doc comment paragraph:

```go
// OldClient is the pre-context client.
//
// Deprecated: use Client instead. OldClient will be removed in v3.
type OldClient struct { /* ... */ }
```

Rules:

- **Ship the replacement first.** Deprecating without an alternative strands
  users.
- **Deprecate in a minor release.** It is an API addition, not a removal.
- **Do not remove in a minor.** Removal requires a major version, and even then
  consider keeping an alias or shim for one release.
- **Deprecation does not imply removal.** Go's own policy says a deprecation
  "does not mean it is going to be removed"
  ([Go wiki: Deprecated](https://go.dev/wiki/Deprecated)). Your users should not
  have to guess.
- **Module-level deprecation is separate.** A `// Deprecated:` comment on the
  `module` line in `go.mod` tells users the module is superseded, without
  breaking builds.
- **Use `//go:fix inline` where migration is mechanical.** Go 1.26's revamped
  `go fix` can rewrite callers to a replacement, including moving off a
  deprecated function or import path. `go tool fix help inline` documents the
  directive.

Aliases (`type Old = New`) and forwarding wrappers are compatible additions,
but they still have costs: aliases share identity and cannot gain methods;
wrappers add a layer and must be tested. Remove them only in a major version.

## 3.6 Validating a release

### `gorelease`

`gorelease` is the version-aware release check. It compares the current module
against a base version and reports:

- API changes that do not match the proposed semantic version.
- A missing or wrong `/vN` path suffix.
- Reused or retracted versions.
- Missing requirements, `go.sum` entries, or tidy problems.
- `replace`/`exclude` problems.
- Self-dependency on an earlier major.

```sh
gorelease -base=latest
gorelease -base=example.com/mod@v1.9.0 -version=v2.0.0
```

It is still labeled experimental. Its own TODO notes that it does not handle
GOOS/GOARCH-specific APIs, cgo, licenses, nested modules, or packages that
import an earlier major of the same module. A clean run is necessary, not
sufficient.

### `apidiff`

`apidiff` compares two API snapshots:

```sh
# At the old tag:
apidiff -m -w /tmp/base.export example.com/mod

# In the new tree:
apidiff -m /tmp/base.export example.com/mod
```

Important limits:

- `apidiff` exits 0 even when it reports incompatible changes. Read the output;
  do not rely on the exit code.
- It takes package patterns, not `@version` selectors; snapshot the base first.
- It ignores unkeyed composite literals, embedding/shadowing changes, identical
  type substitutions, `unsafe` size constants, and type-switch merges.
- It does catch comparability loss and generic-constraint changes.
- It cannot detect behavior changes.

### The rest of the toolbox

- `go vet ./...` runs the standard analyzers, including `copylocks`,
  `loopclosure`, `lostcancel`, `stdversion`, and (Go 1.24+) `tests`.
- `go test ./...` runs `stdversion` in Go 1.27+.
- `go list -m -u all` reports available updates, retractions, and deprecations.
- `go mod graph`, `go mod why -m`, and `go list -m -versions` explain the graph.
- `govulncheck ./...` reports known vulnerabilities reachable from your code. It
  is call-graph-based: it has false negatives for reflection, function
  pointers, and binaries built before Go 1.18. Treat it as a runtime-risk tool,
  not an audit.
- `go version -m binary` prints module versions and VCS metadata.

None of these tools understand your behavior. Tests and documentation are the
only defense there.

## 3.7 Release checklist

- [ ] `go mod tidy`; `git diff --exit-code go.mod go.sum`.
- [ ] `go build ./...`, `go vet ./...`, `go test ./...`.
- [ ] `go test -race ./...` and a GOOS/GOARCH spot check.
- [ ] Test the minimum toolchain: `GOTOOLCHAIN=go1.26.x go test ./...`.
- [ ] Run `gorelease -base=latest` (or `-base=none` for a first release); fix
      every diagnostic.
- [ ] Diff the API against the previous release; every incompatibility matches
      the version bump.
- [ ] `govulncheck ./...`; review `go list -m -u all` for retractions and
      deprecations.
- [ ] Deprecations point at a shipped replacement; no removals outside a major.
- [ ] `LICENSE` at the module root; README and CHANGELOG updated.
- [ ] Release notes mention any `go`-line change, new minimum, and migration
      steps.
- [ ] Choose the version from the table above; sanity-check `gorelease`'s
      suggestion.
- [ ] Tag with the correct prefix, push, and never move the tag.
- [ ] Verify with `GOPROXY=proxy.golang.org go list -m example.com/mod@vX.Y.Z`;
      check pkg.go.dev.

## 3.8 Publishing

The official path is tag-driven:

1. Commit the release.
2. Tag it (`git tag -a v1.2.3 -m "v1.2.3"`).
3. Push the tag.
4. Fetch it through the module proxy to verify.
5. pkg.go.dev indexes it from the proxy.

Tag names depend on module location:

- Root module or major-version subdirectory: `v2.0.0`.
- Non-major subdirectory module: `gopls/v0.4.0`.

Published versions are immutable. Do not delete, move, or retag a version;
anyone who fetched it has a checksum, and a retag is a security error.

A few practical details:

- **License placement matters.** For a subdirectory module without a `LICENSE`
  beside its `go.mod`, the go command copies the repository root's `LICENSE`
  into the zip. Only the exact name `LICENSE` is special; `LICENSE.md` at the
  root may leave the module without a detectable license, and pkg.go.dev may
  limit docs.
- **Vanity import paths are an HTTP contract.** The go command fetches
  `https://host/path?go-get=1` and reads the `go-import` meta tag. Losing the
  domain breaks every consumer; GitHub paths avoid this.
- **README, CHANGELOG, release notes, and signed tags are convention.** The go
  command does not verify signatures. The checksum database authenticates
  content, not authorship.
- **pkg.go.dev uses the package comment's first sentence as the search summary.**
  Write it for users, not for yourself.

## 3.9 Planning a v2

A v2 is a new module with a new import path. The three viable layouts:

1. **`v2/` subdirectory** with `module example.com/mod/v2`. The official blog
   recommends this; paths match tooling expectations and both majors can live in
   one repository ([Go Modules: v2 and Beyond](https://go.dev/blog/v2-go-modules)).
2. **A branch** whose root `go.mod` says `/v2`. The official major-version guide
   calls this the most straightforward approach; tags stay `v2.x.y`, but it is
   easy to tag the wrong branch.
3. **A separate repository.** Clean separation, but more maintenance.

`+incompatible` is legacy; do not start there.

Migration steps:

- Change the `module` line to `/v2`.
- Rewrite intra-module imports.
- Publish a `v2.0.0-alpha.1` or `v2.0.0-rc.1` before `v2.0.0`.
- Run `gorelease -base=example.com/mod@v1.9.0 -version=v2.0.0`.
- Provide a migration guide and, where possible, adapters.

Cross-major types are distinct: `v1.Config` and `v2.Config` are not assignable.
If both majors must interoperate, define interfaces in v2 and provide adapters,
or keep v1 maintained while v2 stabilizes.

**Avoid v2 unless the break is worth it.** The official "add, don't change or
remove" guidance covers most cases: new functions instead of new parameters,
options structs, new interfaces plus type assertions, and configuration methods
instead of behavior changes. A v2 doubles maintenance and splits the ecosystem.
Most "we need a v2" requests fit a minor release.

## 3.10 Retractions and security

### Retractions

A retraction is a selection filter, not a deletion:

```go
retract (
    v1.2.0 // published with a broken code generator
    [v1.3.0, v1.3.4] // range with a data race
)
```

Rules:

- Publish a **higher version** containing the `retract` directive. A retraction
  in a version that users cannot select has no effect.
- Add a rationale.
- Retracted versions remain downloadable; users already on them keep building.
- `go list -m -versions` hides them unless `-retracted`; `@latest` and ranges
  skip them; pkg.go.dev hides them.
- Never retag or delete a published version. If a release is bad, retract it and
  publish a fix.

### Security

- Publish a `SECURITY.md` with a disclosure channel and a supported-version
  policy.
- Mirror the Go support window or state a stronger one: for example, "latest
  minor, security fixes backported one minor."
- Ship patches on every supported line; a security fix is not a reason to break
  users on an older major without a patch.
- Request a Go vulnerability database entry for your module when a fix is
  released, via the maintainer form at <https://go.dev/security/vuln>.
- Keep dependencies minimal and run `govulncheck` in CI.
- If a security fix changes behavior, say so prominently in the release notes.
  Security is one of the few legitimate reasons to break compatibility in a
  minor release; users need to know.

## 3.11 Checklist

- [ ] The `go` line is a deliberate minimum, tested in CI, and changed only in a
      minor release with an announcement.
- [ ] No `replace`, `exclude`, `vendor/`, or committed `go.work` in the library.
- [ ] `go.mod` and `go.sum` are tidy; `go.sum` is committed.
- [ ] The version bump matches the API and behavior changes.
- [ ] New non-comparable fields and new interface methods are treated as major.
- [ ] Deprecations have replacements and no removals outside a major.
- [ ] `gorelease`, API diff, `go vet`, `go test -race`, and `govulncheck` pass.
- [ ] `LICENSE` is at the module root; README and CHANGELOG are current.
- [ ] The tag prefix is correct; the tag is immutable after publishing.
- [ ] Retractions are published in a higher version, never as deletions.
- [ ] `SECURITY.md` states the disclosure channel and supported versions.
