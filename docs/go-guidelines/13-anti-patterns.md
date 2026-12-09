# 13. Anti-patterns and field notes

Most library mistakes are not exotic. They are ordinary shortcuts that made
sense in the moment and became permanent contracts. This chapter catalogs the
recurring ones, separates official guidance from community wisdom, and corrects
a few pieces of folklore that are outdated in modern Go.

## How to read this chapter

- **Official** means Go project documentation, the standard library, or the Go
  blog.
- **Google style** means Google's Go style guide. It is authoritative at Google,
  not published by the Go team.
- **Community** means maintainers, talks, and style guides. Useful, but not a
  specification.

Where community advice conflicts with official guidance, official guidance wins.
Where community advice is merely dated, the modern alternative is given.

## 13.1 API and abstraction anti-patterns

| Anti-pattern | Why it hurts | Do instead | Status |
|---|---|---|---|
| `util`, `common`, `helpers` packages | No signal about contents; grows without bound; becomes a dependency magnet; collides with other packages | Name the package for its purpose and split by concept | Official ([Code Review Comments](https://go.dev/wiki/CodeReviewComments#package-names), [Package Names](https://go.dev/blog/package-names)) |
| Returning interfaces from constructors | Hides concrete methods; prevents adding methods without breaking callers; makes the implementation hard to extend | Return a concrete type; let consumers define the interface they need | Official ([Code Review Comments](https://go.dev/wiki/CodeReviewComments#interfaces)) |
| Premature interfaces | The method set is guessed before a real consumer exists, so it is usually wrong | Wait for a second implementation or a real consumer; start concrete | Official |
| Interface pollution | Large interfaces are hard to implement, fake, and evolve | Smallest interface at the consumer; compose from small pieces | Official; community proverb |
| `any`/reflection overuse | Runtime panics, no static checks, slower code | Generics for containers; interfaces for behavior; reflection only at true boundaries | Official ([When To Use Generics](https://go.dev/blog/when-generics)) |
| Premature generics | Complex signatures and constraints with no real duplication removed | Start concrete; add type parameters when the same body repeats for different types | Official |
| Generic `Result[T]`/`Option[T]` | A parallel error channel; hides `errors.Is`/`if err != nil`; encourages variant types Go does not have | `(T, error)`, `(T, bool)`, a documented `*T`, or a domain type | Community; consistent with Go's design |
| Huge exported surface | Every symbol is a compatibility promise and a maintenance obligation | Export only what users need; keep experiments in `internal/` | Official ([Organizing Go Code](https://go.dev/blog/organizing-go-code)) |
| Exposing third-party types | Locks users to that module's version and makes it impossible to swap implementations | Own the types/interfaces at your boundary; adapt internally | Community; follows from semver |
| Returning unexported types | Callers cannot name the type in signatures or docs; the API is awkward to use | Export the type, or return an exported concrete type | Community/tooling; `json/v2.Options` is a deliberate opacity exception |
| Mutable exported slices or maps | Callers can mutate internal state and race with the owner | Copy in/out, clone, return iterators, or document ownership precisely | Community; ownership rules |
| Stuttering names | `pkg.PkgThing` and `user.UserID` repeat context | Package name plus a short symbol: `user.ID` | Official |
| Nil-versus-empty ambiguity | Callers write defensive checks; JSON output differs (`null` vs `[]`) | Document the contract; accept both as empty; pick one and test it | Official (nil slices preferred, JSON exception) |

### The `util` gravity well

The failure mode is predictable. A package called `util` has no noun, so anything
can go in it. It accumulates unrelated helpers, then dependencies, then import
cycles, and eventually every package imports it. The official blog's refactor is
instructive: `util.NewStringSet` becomes `stringset.New`, with a package name
that tells the reader what it contains ([Package Names](https://go.dev/blog/package-names)).

If you cannot name a package with a meaningful prefix for its contents, the
package boundary is probably wrong. If users must import two packages to use
either one meaningfully, combine them.

### The interface-for-mocking trap

Producers sometimes export an interface with one implementation "so users can
mock it." This freezes the producer's method set and does not help consumers,
who can define their own interface for the methods they actually use. The
official guidance is direct: define interfaces where they are used, return
concrete types, and do not define interfaces on the implementor side "for
mocking" ([Code Review Comments](https://go.dev/wiki/CodeReviewComments#interfaces)).

## 13.2 State, lifecycle, and concurrency anti-patterns

| Anti-pattern | Why it hurts | Do instead | Status |
|---|---|---|---|
| `init()` side effects | Import-time I/O, environment coupling, ordering surprises, untestable behavior | Explicit constructor; deterministic registration only | Google/Uber style; spec defines `init`, not a ban |
| Global mutable state | Hidden dependencies, races, tests that interfere with each other | Fields and parameters; inject dependencies | Community; Google style |
| Package-level logger | Hidden dependency; no per-request context; users cannot opt out | Accept a logger; default to silence | Community; official slog design supports it |
| Panic for expected errors | Crashes the caller and bypasses error handling | Return an error; panic only for programmer errors | Official |
| Logging inside libraries | Users cannot control format, level, sampling, or redaction; duplicate handling | Return errors; optionally accept a logger | Community; consistent with slog design |
| Channels as queues or state | Deadlocks, leaks, and poor fit for protected state | Mutex for state; channels for ownership and work | Official ([Mutex or Channel](https://go.dev/wiki/MutexOrChannel)) |
| Goroutines with no shutdown | Leaks, retained resources, flaky tests, process exit problems | Context, `WaitGroup`/`errgroup`, documented exit | Official |
| Context stored in a struct | Obscures lifetime; one deadline for every method; callers cannot vary it | `ctx` first argument; compatibility shim only | Official |
| Mutex held across I/O | Serializes callers, spikes latency, risks deadlock | Copy state, unlock, then do the slow call | Community/judgment |
| `time.Sleep` in tests | Slow, flaky, CI-dependent; hides races | `testing/synctest`, channels, `t.Context`, fake clocks | Community; official `synctest` |
| `os.Exit`/`log.Fatal` in a library | Kills the host process, skips defers, cannot be tested | Return an error; exit only in `main` | Community; official `slog` has no `Fatal` |
| `sync.Pool` in a public API | Pooled items may vanish at any GC; callers treat it as a cache | Keep pools internal; expose constructors | Official |
| Closing a channel from the receiver | Panic on send or double close | Only the sender closes, once; directional types | Official-adjacent/community |
| Unbounded `go f(item)` | One goroutine per item multiplies memory and connections | `errgroup.SetLimit`, `semaphore.Weighted`, worker pools | Community; official pipelines |

### `init` is not the problem; surprise is

"Never use `init`" is common advice, but it is not in Effective Go, Code Review
Comments, or Google's guide. The standard library registers drivers and image
formats in `init`. The real rule is narrower:

- No I/O, network, environment reads, or flag parsing in a library's `init`.
- No goroutines that outlive the import.
- No mutable global state that callers cannot reset.
- No panics on configuration that the caller could have handled.
- Deterministic, idempotent registration required by an interface is acceptable,
  but document it.

If importing your package can fail, start a goroutine, or contact a service,
move that work to an explicit constructor.

## 13.3 Compatibility, documentation, and dependencies

| Anti-pattern | Why it hurts | Do instead | Status |
|---|---|---|---|
| Naked returns in medium/large functions | Readers must track named results; shadowing bugs | Explicit returns; naked only in short functions | Official |
| Huge functions | Hard to test, review, and change | Split by responsibility; no numeric line limit | Community; Code Review Comments |
| Deep nesting | Buries the happy path | Guard clauses and early returns | Community; Google style |
| Copy-paste | Divergent bugs; fixes land in one copy | Small helper, or a deliberate documented copy | Community; tension with "a little copying" |
| Dependency bloat | Build time, vulnerabilities, version conflicts, lock-in | Standard library first; small dependencies; `govulncheck` | Community; tooling |
| Semantic-versioning lies | Minor releases break builds or behavior | Major for breaks; additive changes otherwise; `gorelease` | Official |
| Undocumented behavior | Users depend on accidents and you cannot change them | Doc comments, examples, contract tests | Official |
| No examples | Users guess the call sequence | Runnable `Example` tests | Official |
| `Must` on user input | Import-time or request-time panic with no recovery | `Must` only for static/programmer-controlled values | Mixed; `Must` is legitimate at init |
| Breaking changes in minor versions | Violates semver and user trust | New major or additive change | Official |
| Zero-value trap | `var x T; x.Do()` panics; every caller must find the constructor | Useful zero, or document constructor-only and return errors | Community; standard library practice |
| Shipping `replace`/`exclude` | Consumers ignore them, so resolution differs | Keep `go.mod` minimal and tidy | Official module reference |
| Retagging a published version | Breaks checksums for everyone who fetched it | Retract and publish a higher version | Official |

### The "add, don't change" rule

The Go team almost never changes an exported signature. It adds a function
(`database/sql.QueryContext`), a method (`http.Request.Context`), an interface
(`http.ResponseController`), or a type (`os.Root`). When the abstraction is
fundamentally weak, it takes the major-version hit (protobuf APIv2). This is the
strongest argument for designing additive APIs and for treating a v2 as a last
resort.

## 13.4 Myth-busting

| Claim | Verdict | Evidence and nuance |
|---|---|---|
| "Never use mutexes; channels are always better." | **False** | Channels for ownership/work, mutexes for state. Effective Go says the channel approach "can be taken too far" ([Effective Go](https://go.dev/doc/effective_go#sharing)). |
| "Always use functional options." | **False** | Namespace growth, repeated package name, duplicate-option ambiguity ([Go Modules: v2 and Beyond](https://go.dev/blog/module-compatibility)). Option structs fit many/required fields; options fit sparse configuration. |
| "Generics are slow." | **Not blanket** | Type parameters are generally not faster than interfaces ([When To Use Generics](https://go.dev/blog/when-generics)); containers can avoid boxing. Benchmark. |
| "Context should be in every function." | **Overstated** | Request-path functions take it first; pure in-memory helpers do not need it. Never store it for optional parameters. |
| "Return interfaces for testability." | **False** | Implementors return concrete; consumers define interfaces for fakes ([Code Review Comments](https://go.dev/wiki/CodeReviewComments#interfaces)). |
| "RWMutex is faster than Mutex." | **Workload-dependent** | `RWMutex` has writer preference and extra bookkeeping; tiny critical sections gain nothing. Measure. |
| "sync.Map is always faster." | **False** | It is specialized for write-once/read-many and disjoint-key writes. A plain map plus a mutex is usually clearer. |
| "GOMAXPROCS should be set manually." | **Outdated** | Go 1.25 makes it container-aware and periodically updated; setting it manually disables both behaviors. Override only with a measured reason. |
| "Always preallocate slices and maps." | **False as an absolute** | Preallocate when the size is known or the hot path is measured; over-allocation wastes memory and cache. |
| "Errors should always be wrapped." | **False** | Wrap to expose; do not wrap implementation details. Wrapping makes the error part of your API ([Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)). |
| "Never use panic." | **Overstated** | Do not panic for normal errors; `Must` at init and internal panic/recover are legitimate. Do not leak panics across the API. |
| "init is always bad." | **Overstated** | Deterministic registration is fine; I/O, environment reads, and unstoppable goroutines are not. |
| "`pkg/` is the standard Go layout." | **False** | The official layout guide does not mention it. It is an optional application convention; libraries use the module root or `internal/`. |
| "`errors.New` is always faster than `fmt.Errorf`." | **Outdated** | Go 1.26 made `fmt.Errorf("x")` allocate like `errors.New("x")`. Use `errors.New` for sentinels and `fmt.Errorf` for context. |

## 13.5 Standard-library lessons

The standard library is the best API-design textbook because it has lived with
its decisions for decades.

| API | Lesson | Tradeoff |
|---|---|---|
| `io.Reader`/`Writer` | Small interfaces compose; document the behavioral contract (short reads, `n > 0` with error, no retention of `p`) as carefully as the method set | One method is not automatically simple; the contract is subtle |
| `net/http.Handler` | Adapters turn functions into interfaces; middleware is composition | Optional `ResponseWriter` capabilities were undiscoverable and led to `ResponseController` |
| `database/sql/driver` | Optional interfaces (`QueryerContext`, `ExecerContext`, `NamedValueChecker`) evolve APIs without breaking implementations | Drivers implement a matrix; support is hard to see |
| `context.Context` | Do not add methods to a widely implemented interface; add functions (`WithCancelCause`, `Cause`, `WithoutCancel`, `AfterFunc`) | `Value(any) any` is untyped and collision-prone, but it is the cross-boundary lingua franca |
| `errors.Is`/`As` | Errors are values with a contract; wrapping exposes the wrapped error as API | Wrapping can leak internals; `As`'s pointer-to-pointer signature led to `AsType` |
| `log/slog.Handler` | An implementor-facing interface can be larger if its contract is precise | Handlers must handle concurrency, attribute ownership, and group flattening; `Logger` discards handler errors |
| `slices`/`maps` | Generics shine for containers and algorithms, not domain types | Generic signatures are noisy; callers must understand constraints |
| `iter.Seq` | Standardize traversal so adapters compose; support early exit and cleanup; name for the sequence | Function-call overhead; sometimes a loop is clearer |
| `os.Root` | Security-sensitive APIs should be additive and explicit; document platform caveats; never claim "sandbox" | Not a sandbox: bind mounts, `/proc`, devices, and some TOCTOU cases remain |

The pattern is consistent: **add, don't change**. New functions, new methods, new
interfaces, and new types are the standard library's compatibility strategy.

## 13.6 Where community guides disagree

Use this table to avoid treating one guide as universal law.

| Question | Verdict |
|---|---|
| `pkg/` directory | Optional application convention, not idiomatic for libraries. The official layout guide omits it; libraries use the module root or `internal/`. |
| Functional options | Contextual, not a default. Use for sparse optional configuration; use an option struct for many or required fields. |
| Interface returns | Official wins: implementors return concrete; consumers define interfaces. |
| Context in structs | Do not, except a compatibility shim such as `http.Request`. |
| Panic and `Must` | Nuanced: no panic for expected errors; `Must` at init/tests; no panic leaks across the API. |
| Nil versus empty slice | Nil by default; document the JSON exception; do not make APIs distinguish them otherwise. |
| `sync.Map` | Specialized, not a general replacement for map plus mutex. |
| Global loggers | Libraries accept a logger; global defaults belong in `main`. |
| `pkg/errors` | Use standard-library errors for new code; `pkg/errors` is in maintenance mode. |
| `any` versus `interface{}` | Use `any`; it is an alias, not a new type. |
| Generics | Use for genuine duplication and containers, not to replace interfaces or chase speed. |

## 13.7 Maturity and maintenance

Releasing a library is the start of a relationship, not the end of a project.

- **v0 is for learning; v1 is for promises.** Stay v0 until the API survives real
  use. Tag v1 when you can support compatibility and security fixes.
- **Freeze after real use, not after a design document.** One external consumer
  and one release cycle is a reasonable signal. Use `gorelease` and an API diff
  as gates; they are necessary, not sufficient.
- **Say no to features without a use case, owner, and compatibility plan.** Every
  accepted feature is a permanent maintenance obligation.
- **Deprecate in place.** Ship the replacement, add a `// Deprecated:` paragraph,
  keep the old API working, and use `//go:fix inline` when migration is
  mechanical ([Go wiki: Deprecated](https://go.dev/wiki/Deprecated)).
- **Retract, never delete.** A broken release is fixed by a higher version with a
  `retract` directive, not by moving a tag.
- **Maintenance mode is legitimate.** If you cannot maintain the library, say so,
  point to alternatives, and keep security fixes flowing for as long as you
  promise. Disappearing silently is worse than a clear sunset.
- **Publish a security policy.** A private disclosure channel, supported
  versions, and a response expectation are part of the product.

## 13.8 The shortest list

If you remember nothing else:

1. Export less.
2. Return concrete types; accept small interfaces.
3. Make the zero value useful or clearly invalid.
4. Treat errors as API.
5. Do not start goroutines you cannot stop.
6. Put context in arguments, not structs.
7. Do not log by default.
8. Version honestly; add, don't change.
9. Document ownership, concurrency, and failure.
10. Prefer the boring, standard-library solution.
