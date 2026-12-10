# 1. Principles

A library is a promise. The exported names are only the visible part of that
promise. Users also build on the documented behavior, the error identities, the
zero values, the ownership rules, the concurrency guarantees, and the
performance characteristics. Every one of those is part of the API.

This chapter describes the durable principles behind the concrete rules in the
rest of the series. When a specific rule seems arbitrary, come back here.

## Rules at a glance

- Design for the caller, not for the implementation.
- Treat every exported identifier and every documented behavior as a
  compatibility commitment.
- Make the common case one line and the zero value useful.
- Prefer clarity and the least mechanism over flexibility and cleverness.
- Be explicit: no hidden I/O, global state, `init` side effects, or
  unowned goroutines.
- Return errors for expected failures; reserve panics for programmer errors.
- Make concurrency a documented part of the API, not an implementation detail.
- Version honestly. Adding is cheap; changing behavior is not.
- Measure performance before optimizing, and never trade away the API to get it.
- Default to safe behavior for untrusted input.
- Document what you promise. If it is not documented, users cannot rely on it.
- Prefer the boring solution: the standard library, small dependencies, familiar
  patterns.

## 1.1 The exported API is a contract

Go's [compatibility promise](https://go.dev/doc/go1compat) covers the language
and the standard library. Your library needs its own equivalent. The contract
includes:

- **Signatures and types.** Names, parameters, results, methods, and fields.
- **Behavior.** What the function does, including edge cases.
- **Errors.** Which errors can occur, whether they wrap, and what
  `errors.Is`/`errors.As` will find. See [Errors](04-errors.md).
- **Zero values and nil.** Whether `var x T` is usable, and what `nil` means.
- **Ownership.** Whether the library retains a slice, map, or pointer, and
  whether the caller may mutate it afterward.
- **Concurrency.** Whether the type is safe for concurrent use, and under what
  conditions.
- **Side effects.** Network calls, filesystem access, logging, goroutines, and
  global registration.
- **Performance.** Asymptotic complexity, allocations, and any documented
  limits.
- **Toolchain requirements.** The `go` line in `go.mod` is a minimum version,
  not a suggestion.

Adding new API is usually compatible. Changing existing behavior is not, even
when the signature is unchanged. Flipping a default option from `true` to
`false`, changing an error string that users match on, or making a previously
nil slice non-nil can break real programs. The Go 1 compatibility document calls
out one subtle case explicitly: adding a field to an exported struct breaks
unkeyed composite literals, so callers should use keyed literals and library
authors should think twice before exposing structs whose fields may grow
([Go 1 and the Future of Go Programs](https://go.dev/doc/go1compat#expectations)).

> **Rule of thumb:** every exported identifier is a liability. Export less than
> you think you need. You can add API later; removing it requires a major
> version. The official blog puts it bluntly: "The larger the interface you
> provide, the more you must support... If in doubt, leave it out!"
> ([Organizing Go Code](https://go.dev/blog/organizing-go-code)).

## 1.2 Optimize for the caller

The caller experiences your library through call sites, not through your
implementation. Write the call site first, before the API:

```go
r, err := recipe.Scrape(html, sourceURL)
if errors.Is(err, recipe.ErrNotFound) {
    // handle the common "no recipe here" case
}
```

If the common case needs three setup objects, a builder, and a context, the API
is probably wrong. If the common case silently ignores an error or loses data,
it is definitely wrong.

Two related principles:

**Make the zero value useful.** Effective Go's advice still holds: arrange
types so that the zero value is ready to use, as `bytes.Buffer` and `sync.Mutex`
are ([Effective Go: The zero value](https://go.dev/doc/effective_go#allocation_new)).
Effective Go is officially frozen at Go's 2009 release and does not cover
generics, modules, error wrapping, iterators, or structured logging; use it for
core idiom, not for modern API questions. If the zero value cannot work, make it
fail loudly and document the required constructor. Do not leave a
half-initialized value that panics on first use.

**Default to the safe behavior.** The default should be the behavior a careful
caller would choose: validation on, limits on, insecure modes off,
timeouts finite. The `recipe` library defaults `WithSupportedOnly` and
`WithBestImage` to their upstream-compatible enabled states for behavioral
reasons; a security-sensitive library should default to the strict mode and make
the permissive mode opt-in.

**Make the easy thing correct.** An API that is easy to call incorrectly will be
called incorrectly. Prefer signatures where the obvious argument order and the
obvious error handling produce the right result.

## 1.3 Clarity, simplicity, concision

Google's Go style guide orders readability attributes as clarity, simplicity,
concision, maintainability, and consistency
([Google Go Style Guide](https://google.github.io/styleguide/go/guide#style-principles)).
That ordering is a useful tie-breaker even outside Google:

- **Clarity:** the reader can see what the code does and why.
- **Simplicity:** the goal is achieved with the least mechanism.
- **Concision:** the signal-to-noise ratio is high.
- **Maintainability:** the code and API can change safely.
- **Consistency:** similar problems are solved the same way.

The "least mechanism" rule is especially important for libraries. Use a core
language construct first, then the standard library, then a dependency, then
your own abstraction
([Google Go Style Guide: Least mechanism](https://google.github.io/styleguide/go/guide#least-mechanism)).
Every abstraction you add is a permanent thing users must learn and you must
maintain.

Avoid speculative generality. A plugin interface with one implementation, an
option for a behavior nobody requested, or a generic type parameter that appears
once are all costs paid today for a benefit that may never arrive. Add the
abstraction when the second or third real use case appears, not before. If the
API is additive, adding it later is cheap; removing a bad abstraction is not.

The Go community's shorthand for this is *"a little copying is better than a
little dependency"* and *"clear is better than clever"* (Rob Pike's
[Go Proverbs](https://go-proverbs.github.io/)). Treat those as heuristics, not
laws: copying security-sensitive code is usually worse than taking a maintained
dependency.

### 1.3.1 Where the rules come from

There is no single official total style guide. When sources disagree, use this
order:

1. **The language spec and compiler.** Syntax, export-by-initial-capital, import
   cycles, `internal` visibility, and `go`-line feature gating are enforced.
2. **`gofmt`.** It is not language law, but it is universal and checked by the Go
   project and Google. Rearrange the code rather than fight the formatter.
3. **`go vet` and the `go test` vet subset.** These are correctness-adjacent
   heuristics; fix them or document a false positive.
4. **Official prose.** `go.dev/doc/comment` is the authority for doc comments;
   Effective Go covers core idiom but is frozen at 2009; Code Review Comments is
   a current review checklist, not a complete style system.
5. **Google's Go style guide.** Normative at Google, useful elsewhere. It is not
   published by the Go team, and some rules are Google-specific (flags, internal
   logging, import grouping, proto conventions).
6. **Team convention.** It wins only where the layers above are silent, and it
   should not make an existing deviation worse.

Most naming rules are convention, not compiler enforcement. Only export status,
import cycles, and `internal` are enforced. That means you should follow the
conventions because they make code predictable, not because the compiler will
stop you. If your team deviates, document why and stay consistent.

`init` is a good example of the nuance. "Never use `init`" is common community
advice, but it is not in Effective Go, Code Review Comments, or Google's guide.
The real rule is: no `init` side effects that surprise the caller, mutate global
state, read the environment, start goroutines, or fail at import time. A pure,
deterministic registration required by an interface can be legitimate.

## 1.4 Explicitness over magic

Library code should not surprise its caller. That means:

- No hidden network, filesystem, clock, or environment access.
- No package-level mutable state that changes behavior between calls.
- No `init` functions that register, configure, or fail at import time.
- No background goroutines that outlive the operation without a shutdown path.
- No implicit global logger, global random source, or global HTTP client.
- No silent fallback from a strict mode to a permissive one.

Prefer explicit dependencies:

```go
// Explicit and testable.
type Client struct {
    HTTP *http.Client
    Now  func() time.Time
}

func New(httpClient *http.Client, now func() time.Time) *Client
```

This is more verbose at the call site than a package-level default, but it makes
the dependency visible, replaceable in tests, and safe under concurrent use.
It also avoids the classic library bug where two callers with different
configurations fight over one global.

`init` is not categorically forbidden. The standard library's `database/sql`
driver registration and `image` format registration are legitimate uses:
import-for-side-effect registration required by an interface. If your library
does this, document it prominently and keep the registered state immutable. For
everything else, prefer an explicit constructor.

## 1.5 Errors are values; panic is not error handling

Expected failures — bad input, missing data, timeouts, cancellation, I/O errors —
belong in the `error` return. Panics are for programmer errors and impossible
states, not for input validation
([Code Review Comments: Don't Panic](https://go.dev/wiki/CodeReviewComments#dont-panic)).

Rules that follow:

- Check and return errors. Do not discard them with `_`
  ([Code Review Comments: Handle Errors](https://go.dev/wiki/CodeReviewComments#handle-errors)).
- Wrap with context at the boundary where the context is available, using `%w`
  when callers need `errors.Is`/`errors.As` to keep working.
- Do not both log and return an error. Pick one; libraries should generally
  return and let the caller decide.
- Do not panic on malformed user input. Return an error that says what was wrong.
- If you provide `MustParse`, it should panic only for errors that indicate a
  programming mistake, such as a constant that failed to compile-time validate.
- Recover only at boundaries where continuing is meaningful (a goroutine
  boundary, a plugin call, a server request); otherwise let the panic crash.

```go
// Parse reports invalid input as an error.
func Parse(input []byte) (*Value, error)

// MustParse is for static initialization and tests. It panics on invalid input.
func MustParse(input []byte) *Value
```

Error design is deep enough to have its own chapter: see [Errors](04-errors.md).

## 1.6 Concurrency is part of the API

"Safe for concurrent use by multiple goroutines" is a promise, not a comment you
add at the end. If a type is safe, say so and test it under `-race`. If it is
not, say that too. The Go memory model defines what safety means
([The Go Memory Model](https://go.dev/ref/mem)).

For libraries:

- **Prefer synchronous functions.** A function that returns its result directly
  is easier to test, reason about, and compose than one that returns a channel
  or spawns a goroutine
  ([Code Review Comments: Synchronous Functions](https://go.dev/wiki/CodeReviewComments#synchronous-functions)).
- **Every goroutine needs an owner, a stop condition, and a wait.** Do not start
  one in a constructor and hope the caller finds the shutdown method.
- **Document goroutine lifetimes.** If a goroutine can outlive the call, explain
  when and why it exits
  ([Code Review Comments: Goroutine Lifetimes](https://go.dev/wiki/CodeReviewComments#goroutine-lifetimes)).
- **Context is the first parameter** of functions that do request-scoped work,
  and is not stored in a struct
  ([Code Review Comments: Contexts](https://go.dev/wiki/CodeReviewComments#contexts)).
- **Do not return a channel unless the ownership and close semantics are
  obvious.** An iterator (`iter.Seq`) or a callback is often a better API.

A stateless function like `recipe.Scrape` is naturally safe for concurrent use.
A caching client is not; it needs a mutex (or another synchronization strategy)
and a doc comment that says so. See [Concurrency](05-concurrency.md).

## 1.7 Compatibility is a feature

Semantic versioning is the user-facing contract:

- `v0.x` makes no stability promise. Use it while the API is still moving, but
  still avoid gratuitous breakage.
- `v1.x` promises backward compatibility within the major version.
- A new major version (`v2+`) is required for breaking changes, and the module
  path gains a `/v2` suffix
  ([Module version numbering](https://go.dev/doc/modules/version-numbers)).

The `go` line in `go.mod` is also a compatibility decision. Since Go 1.21 it is
a hard minimum: a module that says `go 1.27.0` cannot be used by a Go 1.26
toolchain. Raising it forces users to upgrade. Do it deliberately, document it
in the release notes, and test the oldest version you claim to support
([Go Toolchains](https://go.dev/doc/toolchain#intro)).

Compatibility is not only about compilation. A user who depends on a bug, an
error string, a default, or an undocumented ordering is still a user you can
break. The Go team's own policy reserves the right to fix bugs and security
issues, and so should yours; the difference is that you must communicate it.
See [Compatibility and releases](03-compatibility.md).

## 1.8 Performance is a feature, but measured

Performance is part of the user experience, especially for parsers, encoders,
proxies, and anything on a request path. But "performance" without measurement
is folklore.

- Benchmark the public API, not a private helper that the compiler may optimize
  differently in context.
- Use `testing.B.Loop` (Go 1.24+) for new benchmarks; it manages the timer and
  keeps the loop body alive.
- Use `benchstat` to compare runs; a single benchmark number is not evidence.
- Profile before changing algorithms or adding pooling.
- Document complexity and any hard limits if they affect callers.

Do not trade a clear API for an unmeasured allocation win. Conversely, do not
lock the API into a shape that makes future optimization impossible: returning
an internal map by reference, forcing a copy on every call, or hiding a
per-call allocation behind an interface can all be permanent costs.

See [Performance](09-performance.md) and the [Go GC guide](https://go.dev/doc/gc-guide).

## 1.9 Security and robustness by default

A library that accepts bytes, paths, URLs, or network data is a security
boundary, whether or not it says so. The default should be the safe behavior:

- Enforce limits on input size, nesting depth, and output size.
- Reject invalid UTF-8 where the format requires UTF-8; do not silently replace
  it unless the API documents that choice.
- Use `crypto/rand`, not `math/rand`, for anything security-sensitive.
- Use `os.Root` (Go 1.24+) or equivalent containment for filesystem paths.
- Set TLS minimum versions and never disable verification silently.
- Keep the dependency tree small; every dependency is attack surface.
- Fuzz untrusted-input parsers.

Security fixes can justify behavior changes that would otherwise be breaking.
Say so in the release notes and, when possible, provide a safe migration path.
See [Security](10-security.md) and the [Go security policy](https://go.dev/security).

## 1.10 Documentation is part of the API

If it is not documented, it is not promised. Users read `pkg.go.dev`, not your
source. Package comments, exported identifier comments, examples, and README
content are all part of the product.

Document the things a user cannot infer from the signature:

- What the function does, and what it does not do.
- Error contracts: which errors, whether wrapped, what `errors.Is` finds.
- Ownership: whether the caller may mutate a returned slice or map.
- Concurrency: whether the type is safe, and what the caller must synchronize.
- Limits: maximum sizes, timeouts, and resource usage.
- Side effects: files, network, goroutines, logging.
- Minimum Go version, if the package uses newer features.

Go doc comments have a defined syntax: complete sentences, package comments
beginning with "Package", deprecation markers, doc links, and code blocks
([Go Doc Comments](https://go.dev/doc/comment)). Examples are executable
documentation and are run by `go test`.

See [Documentation](11-documentation.md).

## 1.11 Boring is good

The best library dependency is often the one you do not add. The standard
library is the baseline: it is maintained, audited, documented, and already in
your users' builds. Reach for it first.

- Prefer `net/http` over a framework unless the framework provides something
  substantial you cannot reasonably build.
- Prefer `encoding/json` or `encoding/json/v2` over a bespoke format.
- Prefer `log/slog` over a logging framework.
- Prefer `crypto/*` over a third-party primitive.
- Prefer a small, focused dependency over a large framework that happens to
  include what you need.

Every dependency adds version constraints, security surface, license
obligations, and failure modes. The Go 1 compatibility promise does not extend
to third-party modules, so you own their breakage. "A little copying is better
than a little dependency" is a warning about this cost, not a ban on all
dependencies.

Boring also means familiar. A library that uses the same patterns as the
standard library is easier to learn. A novel abstraction may be intellectually
satisfying and still be the wrong choice for users who have to maintain the call
site for years.

## 1.12 When principles conflict

Principles collide. A security fix may break compatibility. A performance
optimization may hurt clarity. A flexible API may be harder to learn. Use this
order as a starting point:

1. **Correctness.** A wrong answer is worse than a slow or inconvenient one.
2. **Security.** Safe defaults and containment beat convenience.
3. **Compatibility.** Do not break users without a major version, unless 1 or 2
   requires it.
4. **Clarity.** The API and implementation should be understandable.
5. **Performance.** Optimize when measured and when it matters.
6. **Convenience and flexibility.** Nice when free; not worth the other costs.

This is a heuristic, not a formula. Document the exceptions. If a security fix
changes behavior in a minor release, say so prominently. If a performance
optimization makes the code harder to maintain, leave a comment explaining why.
If two designs are otherwise equal, choose the one consistent with the rest of
the package; consistency is the tie-breaker
([Google Go Style Guide: Consistency](https://google.github.io/styleguide/go/guide#consistency)).

## 1.13 Review like a user

Before shipping an API, use it:

1. Write the README example and two real call sites.
2. Read the generated `pkg.go.dev` page as a user would.
3. Ask what happens with `nil`, the zero value, an empty slice, a huge input,
   a canceled context, and concurrent calls.
4. Try to misuse it. If the misuse compiles and fails silently, redesign.
5. Check the error path. Can the caller tell what went wrong and what to do?
6. Run the [review checklist](14-checklist.md).

The API is the product. The implementation can change; the promise cannot.
