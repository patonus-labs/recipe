# Sources

This is the annotated bibliography behind the series. It is not a link dump: each
entry says what the source is good for, what it does not cover, and how much
weight it carries. All URLs were checked in December 2026 against Go 1.27. The
official Go sources are the primary authority; Google's style guide and community
material are labeled as such.

## How to use this list

| Tier | Meaning | Weight |
|---|---|---|
| **Go official** | Published by the Go project: `go.dev`, `pkg.go.dev/std`, the spec, release notes, the Go source tree | Primary. If it conflicts with anything below, it wins. |
| **Go blog / talks** | Official Go blog and Go-team talks | Primary for design rationale; not a specification. |
| **Google style** | Google's Go Style Guide | Authoritative at Google; useful elsewhere; not published by the Go team. |
| **Community** | Maintainers, conferences, independent style guides | Context and experience; verify against official docs. |
| **Tooling** | `golang.org/x` tools and third-party linters | Practical checks; not language law. |

Two recurring cautions:

- **Effective Go is frozen at 2009.** It is the best statement of core idiom but
  does not cover generics, modules, error wrapping, iterators, or `log/slog`.
- **A talk is not a specification.** Conference talks explain design taste; they
  do not define the language or the compatibility promise.

## Go official: language and style

| Source | What it is good for | Notes |
|---|---|---|
| [The Go Programming Language Specification](https://go.dev/ref/spec) | The normative language definition: types, methods, generics, `for`/`range`, panics, channel close, aliases | The final word on syntax and semantics |
| [Effective Go](https://go.dev/doc/effective_go) | Core idiom: names, formatting, interfaces, embedding, errors, concurrency | Written for the 2009 release; says so itself. Not a source for generics or modules. |
| [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | The de facto review checklist: naming, interfaces, receiver types, contexts, errors, goroutine lifetimes | A "laundry list", not a complete style system; kept current |
| [Go Doc Comments](https://go.dev/doc/comment) | The authority for doc comments: attachment, syntax, links, headings, deprecation | Use this over older Godoc prose |
| [Package Names](https://go.dev/blog/package-names) | Why `util` fails, stutter, naming for the call site | Official blog |
| [Organizing Go Code](https://go.dev/blog/organizing-go-code) | Package size, minimal exports, "if in doubt, leave it out" | Official blog; older but still useful |
| [Go at Google: Language Design in the Service of Software Engineering](https://go.dev/talks/2012/splash.article) | The design philosophy: simplicity, dependency hygiene, build speed | Official talk/article; pre-generics |
| [Simplicity is Complicated](https://talks.golang.org/2015/simplicity-is-complicated.slide) | Readability, orthogonality, hiding complexity | Go-team talk; philosophy, not rules |
| [Go Proverbs](https://go-proverbs.github.io/) | Memorable heuristics: zero value, small interfaces, errors as values, don't panic | Community-maintained from a Rob Pike talk; not a spec |
| [Go FAQ](https://go.dev/doc/faq) | Language rationale, generics, `nil` errors, assertions, goroutines | Official; some answers age faster than others |

## Go official: modules and releases

| Source | What it is good for | Notes |
|---|---|---|
| [Go Modules Reference](https://go.dev/ref/mod) | `go.mod`, MVS, versions, checksums, private modules, vendor, workspaces | The normative module reference |
| [Organizing a Go Module](https://go.dev/doc/modules/layout) | Module root, `internal/`, `cmd/`, `testdata/`, multi-package layouts | The official layout guide; does not mention `pkg/` |
| [Module Version Numbers](https://go.dev/doc/modules/version-numbers) | v0/v1/v2 semantics, patch/minor/major rules | Official |
| [Module Release and Versioning Workflow](https://go.dev/doc/modules/release-workflow) | Release steps, pre-releases, v2 migration | Official |
| [Publishing a Module](https://go.dev/doc/modules/publishing) | Tag, push, proxy, pkg.go.dev | Official |
| [Go Toolchains](https://go.dev/doc/toolchain) | `go` vs `toolchain`, `GOTOOLCHAIN`, per-file language versions | Some prose is stale about auto-writing `toolchain`; verify with the release notes |
| [GODEBUG](https://go.dev/doc/godebug) | Compatibility switches, defaults keyed to the main module's `go` line | Settings expire; check the version |
| [Go 1 and the Future of Go Programs](https://go.dev/doc/go1compat) | What the compatibility promise covers and excludes | Source compatibility only; weaker than semver |
| [Release History](https://go.dev/doc/devel/release) | Release dates, patch releases, support policy | Check before every release |
| [Go 1.21 Release Notes](https://go.dev/doc/go1.21), [1.22](https://go.dev/doc/go1.22), [1.23](https://go.dev/doc/go1.23), [1.24](https://go.dev/doc/go1.24), [1.25](https://go.dev/doc/go1.25), [1.26](https://go.dev/doc/go1.26), [1.27](https://go.dev/doc/go1.27) | Exact feature introduction and behavior changes | The authority for "which version introduced this" |
| [Go Modules: v2 and Beyond](https://go.dev/blog/v2-go-modules) | v2 layout, major-version strategy | Official blog |
| [Go Modules: Compatibility](https://go.dev/blog/module-compatibility) | Add-don't-change, signatures, structs, interfaces | Official blog; essential for API evolution |
| [Go Wiki: Deprecated](https://go.dev/wiki/Deprecated) | Deprecation convention and compatibility expectations | Official wiki; deprecation is not removal |

## Go official: errors, concurrency, logging

| Source | What it is good for | Notes |
|---|---|---|
| [Error handling and Go](https://go.dev/blog/error-handling-and-go) | The `error` interface, context, custom types | 2011; predates `%w`/`Is`/`As` |
| [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) | `%w`, `Unwrap`, `Is`, `As`, wrap-or-not | The wrapping contract |
| [Errors are values](https://go.dev/blog/errors-are-values) | Errors as programmable values; `Scanner.Err` pattern | Official blog; older examples |
| [`errors` package](https://pkg.go.dev/errors) | `Is`, `As`, `AsType`, `Join`, `Unwrap`, `ErrUnsupported` | Exact signatures and traversal rules |
| [The Go Memory Model](https://go.dev/ref/mem) | Happens-before, data races, synchronization | The normative memory model |
| [Share Memory By Communicating](https://go.dev/doc/effective_go#sharing) | Channel ownership and its limits | Effective Go section; explicitly warns against overuse |
| [Go Concurrency Patterns: Pipelines](https://go.dev/blog/pipelines) | Pipelines, cancellation, bounded workers, goroutine leaks | Official blog |
| [Go Concurrency Patterns: Context](https://go.dev/blog/context) | Context purpose and propagation | Official blog |
| [Contexts and structs](https://go.dev/blog/context-and-structs) | Why not to store contexts; compatibility exceptions | Official blog |
| [`context` package](https://pkg.go.dev/context) | First-parameter, never-nil, value-scope rules; causes | Exact API and versions |
| [`sync` package](https://pkg.go.dev/sync) | Mutex, RWMutex, Once, Map, Cond, WaitGroup | Exact semantics; `WaitGroup.Go` is 1.25 |
| [`sync/atomic`](https://pkg.go.dev/sync/atomic) | Typed atomics and memory ordering | Exact API |
| [Structured Logging with slog](https://go.dev/blog/slog) | slog design, handlers, `LogValuer`, performance | Official blog |
| [`log/slog`](https://pkg.go.dev/log/slog) | Logger/Handler/Record APIs, `DiscardHandler`, `NewMultiHandler` | Exact signatures and versions |
| [Mutex or Channel](https://go.dev/wiki/MutexOrChannel) | Choosing between channels and mutexes | Official wiki; nuanced |

## Go official: generics and iterators

| Source | What it is good for | Notes |
|---|---|---|
| [When To Use Generics](https://go.dev/blog/when-generics) | The official use/don't-use criteria | Essential; short |
| [An Introduction To Generics](https://go.dev/blog/intro-generics) | Type sets, `~`, inference, the `Scale` pattern | Official tutorial |
| [Generic Methods](https://go.dev/blog/generic-methods) | Go 1.27 generic methods, interface limits, design rationale | Official blog |
| [Range Over Function Types](https://go.dev/blog/range-functions) | `iter.Seq`, `iter.Pull`, push vs pull, adapters | Official blog |
| [`iter` package](https://pkg.go.dev/iter) | Seq/Seq2, naming, single-use, panic semantics | Exact API |
| [`slices`](https://pkg.go.dev/slices), [`maps`](https://pkg.go.dev/maps), [`cmp`](https://pkg.go.dev/cmp) | Standard generic operations and `cmp.Ordered` | Exact APIs and versions |
| [Go Generics FAQ](https://go.dev/doc/faq#generics) | Implementation model and common questions | Some answers predate Go 1.27 generic methods; check release notes |
| [Range-over-func experiment wiki](https://go.dev/wiki/RangefuncExperiment) | Performance, `defer`/panic behavior, implementation notes | Official wiki; experimental-era caveats |

## Go official: testing, performance, security

| Source | What it is good for | Notes |
|---|---|---|
| [`testing` package](https://pkg.go.dev/testing) | `T`, `B`, `F`, examples, fuzzing, `B.Loop`, `synctest` links | The primary testing reference |
| [Fuzzing](https://go.dev/doc/fuzz/) | Native fuzzing workflow, corpus, requirements | Official guide |
| [Go Wiki: Test Comments](https://go.dev/wiki/TestComments) | Test style: tables, diffs, error semantics, helpers | De facto official test style |
| [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests) | Table-test patterns and pitfalls | Official wiki |
| [Testable Examples in Go](https://go.dev/blog/examples) | Example naming, output comments, playable examples | Official blog |
| [Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests) | `t.Run`, `t.Parallel`, cleanup ordering | Official blog |
| [Race Detector](https://go.dev/doc/articles/race_detector) | What `-race` detects, costs, platforms, `GORACE` | Official docs |
| [Coverage profiling](https://go.dev/blog/cover) | Coverage model and reports | Official blog |
| [Integration coverage](https://go.dev/doc/build-cover) | `go build -cover`, `GOCOVERDIR`, `covdata` | Official docs |
| [`testing/synctest`](https://pkg.go.dev/testing/synctest) | Virtual clock, bubbles, durable blocking, `Sleep` | Go 1.25+ |
| [The Go GC Guide](https://go.dev/doc/gc-guide) | GC behavior, `GOGC`, `GOMEMLIMIT`, memory retention | Official guide |
| [Profile-guided optimization](https://go.dev/doc/pgo) | `default.pgo`, `-pgo=auto`, expected gains | Official docs |
| [`runtime/pprof`](https://pkg.go.dev/runtime/pprof) | CPU, heap, goroutine, block, mutex profiles | Exact APIs |
| [`runtime/trace`](https://pkg.go.dev/runtime/trace) | Execution tracer, flight recorder | Exact APIs |
| [Go Security Policy](https://go.dev/security/policy) | Reporting, disclosure, supported versions | Covers the Go project, not your module |
| [Security decisions](https://go.dev/doc/security/decisions) | What Go does and does not treat as a vulnerability | Useful threat-model context |
| [Security best practices](https://go.dev/doc/security/best-practices) | Input limits, crypto, filesystem, supply chain | Official guidance |
| [FIPS 140-3](https://go.dev/doc/security/fips140) | `GOFIPS140`, `crypto/fips140` | Version-gated |
| [Vulnerability management](https://go.dev/doc/security/vuln/) | `govulncheck`, OSV database | Official docs |
| [`os.Root`](https://pkg.go.dev/os#Root) | Path confinement and its documented limits | Go 1.24+; not a sandbox |
| [`crypto/tls`](https://pkg.go.dev/crypto/tls) | TLS defaults, `InsecureSkipVerify`, verification hooks | Exact semantics |
| [`encoding/json/v2`](https://pkg.go.dev/encoding/json/v2) | Strict JSON, options, v1 compatibility | Go 1.27 stable |
| [JSON v2 migration](https://go.dev/doc/jsonv2-migration) | Behavior differences and migration options | Official guide |
| [`encoding/gob` security note](https://pkg.go.dev/encoding/gob#hdr-Security) | Why gob is not for adversarial input | Official warning |
| [`html/template` security model](https://pkg.go.dev/html/template#hdr-Security_Model) | Contextual escaping and trusted types | Official docs |
| [`unsafe`](https://pkg.go.dev/unsafe) | Why it is outside the compatibility promise | Official docs |

## Go official: tooling and diagnostics

| Source | What it is good for | Notes |
|---|---|---|
| [`cmd/go`](https://pkg.go.dev/cmd/go) | Test flags, build constraints, module commands, vet subset | The go command reference |
| [`cmd/vet`](https://pkg.go.dev/cmd/vet) | What vet checks and its limits | Heuristic, not proof |
| [Go Wiki: Go Test Comments](https://go.dev/wiki/TestComments) | Test review guidance | Official wiki |
| [`gorelease`](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) | Version-aware release checks | Experimental |
| [`apidiff`](https://pkg.go.dev/golang.org/x/exp/cmd/apidiff) | API diffing | Experimental; exits 0 on incompatibility, read output |
| [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) | Reachability-aware vulnerability scanning | Limitations are documented |
| [`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) | Statistical benchmark comparison | Go-team `x/perf` tool |
| [`pkgsite`](https://pkg.go.dev/golang.org/x/pkgsite/cmd/pkgsite) | Local pkg.go.dev server | Official subrepo |
| [pkg.go.dev: About](https://pkg.go.dev/about) | Indexing, rendering, license policy | Official |
| [`golang.org/x/sync/errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup) | `SetLimit`, `TryGo`, context cancellation | Official subrepo |
| [`golang.org/x/sync/semaphore`](https://pkg.go.dev/golang.org/x/sync/semaphore) | Weighted semaphore | Official subrepo |
| [`golang.org/x/tools/goimports`](https://pkg.go.dev/golang.org/x/tools/cmd/goimports) | Import management | Official subrepo |

## Google style

| Source | What it is good for | Notes |
|---|---|---|
| [Google Go Style Guide](https://google.github.io/styleguide/go/) | The overview and document hierarchy | Google-scoped, not Go-team official |
| [Guide](https://google.github.io/styleguide/go/guide) | Clarity, simplicity, concision, maintainability, consistency; least mechanism | The most generalizable part |
| [Decisions](https://google.github.io/styleguide/go/decisions) | Naming, comments, imports, errors, receivers, `Must`, generics | Normative at Google; some rules are Google-specific |
| [Best practices](https://google.github.io/styleguide/go/best-practices) | Package size, option shapes, global state, interfaces, tests | Not canonical even within Google |

## Community and maintainer material

| Source | What it is good for | Notes |
|---|---|---|
| [Dave Cheney: Practical Go](https://dave.cheney.net/practical-go/presentations/qcon-china.html) | Call-site design, package boundaries, zero values, API design | Community; pre-generics in places |
| [Dave Cheney: The Zen of Go](https://dave.cheney.net/2020/02/23/the-zen-of-go) | Values over dogma; failure-first design; benchmarks | Community; thoughtful |
| [Dave Cheney: Functional options for friendly APIs](https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis) | The option pattern and its rationale | Community; pattern, not a mandate |
| [Dave Cheney: Solid Go design](https://dave.cheney.net/2016/08/20/solid-go-design) | Interfaces, composition, consumer-side design | Community |
| [Dave Cheney: The package-level logger anti-pattern](https://dave.cheney.net/2017/01/23/the-package-level-logger-anti-pattern) | Why libraries should not own a logger | Community |
| [Peter Bourgon: Go best practices, six years in](https://peter.bourgon.org/go-best-practices-2016/) | Explicit dependencies, struct config, logger injection | Community; some GOPATH-era details |
| [Peter Bourgon: Logging v. instrumentation](https://peter.bourgon.org/blog/2016/02/07/logging-v-instrumentation.html) | Logs vs metrics | Community |
| [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) | Production pragmatism: interfaces, mutexes, copying, `init`, leaks | Community; company-specific |
| [Russ Cox: Principles of Versioning](https://research.swtch.com/vgo-principles) | Compatibility, repeatability, cooperation; v0/v1 | Community/Go-team; pre-modules detail |
| [Rob Pike: Self-referential functions and the design of options](https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html) | Origin of functional options | Community/Go-team talk |
| [golang-standards/project-layout issue #117](https://github.com/golang-standards/project-layout/issues/117) | Russ Cox on `pkg/` not being recommended | Community discussion; useful context |
| [Staticcheck checks](https://staticcheck.dev/docs/checks/) | Automated style and bug checks (`ST1003`, `ST1005`, `ST1006`, etc.) | Community tool |
| [golangci-lint configuration](https://golangci-lint.run/docs/configuration/file/) | Aggregated lint configuration, `//nolint` | Community tool |

## Version notes for this bibliography

- **Go 1.27** is the newest release (2026-08-19); the latest patch at the time
  of writing is 1.27.5 (2026-12-08).
- **Go 1.26 and 1.27** are the supported releases under the official policy.
- **Effective Go** is frozen at 2009. The **Go Code Review Comments** page is
  kept current.
- **Google's style guide** is not published by the Go team. Its "Godoc
  formatting" section predates Go 1.19's doc-comment reformatting.
- **Community talks** often predate modules, generics, `log/slog`, iterators, and
  `synctest`. Use them for design values, not for current API facts.
- **`gorelease` and `apidiff`** are experimental `golang.org/x/exp` tools. Treat
  a green run as necessary, not sufficient.
