# 4. Errors

Errors are values. They are also part of the public API: callers inspect them with
`errors.Is`, `errors.As`, and `errors.AsType`, branch on them for control flow,
and show them to users. A library that treats errors as an afterthought makes
every caller's error handling worse.

## Rules at a glance

- Return errors for expected failures. Panic only for programmer errors.
- Handle each error once: either return it (with context) or log it, not both.
- Wrap with `%w` when callers need to inspect the cause; use `%v` when they do
  not.
- Export sentinel errors or error types only when callers need to branch on them.
- Return sentinels wrapped, not bare, unless `==` is deliberately part of the
  contract (the `io.EOF` exception).
- Keep error strings lowercase and without trailing punctuation. Avoid a
  redundant `error:` prefix as a style choice, not a language rule.
- Do not match on error strings; match on identity or type.
- Document the error contract: which errors, what wraps, and whether a partial
  result is returned.
- Never panic on malformed user input.
- Do not log from a library unless the caller explicitly opted in.

## 4.1 Errors are values

The `error` interface is deliberately small:

```go
type error interface {
    Error() string
}
```

Everything else — codes, causes, retry hints, field names — is carried by a
concrete type or by wrapping. The official introductions are
[Error handling and Go](https://go.dev/blog/error-handling-and-go) and
[Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors). The latter
introduced `%w`, `errors.Is`, `errors.As`, and `Unwrap`; later releases added
`errors.Join` (Go 1.20) and `errors.AsType` (Go 1.26).

The most important rule is not syntactic: **an error should tell the caller what
went wrong and what they can do about it.** A stack trace is not a substitute for
context. `open /etc/config: permission denied` is useful; `failed` is not.

## 4.2 The error taxonomy

There are four common shapes. They are not mutually exclusive, but each has a
job.

| Shape | Example | Use when | Caller checks with |
|---|---|---|---|
| Sentinel | `var ErrNotFound = errors.New("recipe: not found")` | A specific, documented condition the caller may branch on | `errors.Is` |
| Typed error | `type IncompleteError struct { Missing []Field }` | You need structured details, not just identity | `errors.As` / `errors.AsType` |
| Opaque error | `fmt.Errorf("decode header: %w", err)` | The caller should see context but not depend on the concrete type | Usually none; maybe `errors.Is` on a wrapped sentinel |
| Joined error | `errors.Join(err1, err2)` | Multiple independent failures happened at once | `errors.Is`/`As` traverse all children |

### Sentinel errors

A sentinel is a package-level error value:

```go
var (
    ErrNotFound        = errors.New("recipe: no recipe found")
    ErrUnsupportedSite = errors.New("recipe: unsupported site")
)
```

Use a sentinel when the condition is part of the contract and callers may want to
branch on it. Name it `ErrX`, prefix the message with the package or operation,
and document exactly when it is returned.

```go
if errors.Is(err, recipe.ErrNotFound) {
    // The page had no recipe-shaped data.
}
```

Do not create a sentinel for every possible failure. A sentinel that nobody can
act on is noise. Also do not return a sentinel for an error that has a cause the
caller needs; wrap the sentinel with `%w` or use a typed error.

**Return sentinels wrapped by default.** If you return a bare sentinel, callers
can use `==`, and adding context later becomes a breaking change. Wrapping from
day one forces `errors.Is` and leaves room to grow:

```go
return fmt.Errorf("lookup %q: %w", name, ErrNotFound)
```

The documented exception is `io.EOF`, which callers are explicitly required to
compare with `==` ([io.EOF](https://pkg.go.dev/io#EOF)). If your sentinel has a
similar special contract, say so and never wrap it. Otherwise, wrap it and
document "returns an error wrapping ErrX."

### Typed errors

A typed error carries data:

```go
type IncompleteError struct {
    Missing []Field
}

func (e *IncompleteError) Error() string {
    if e == nil || len(e.Missing) == 0 {
        return ErrIncomplete.Error()
    }
    fields := make([]string, len(e.Missing))
    for i, field := range e.Missing {
        fields[i] = string(field)
    }
    return fmt.Sprintf("%s: missing %s", ErrIncomplete, strings.Join(fields, ", "))
}

func (e *IncompleteError) Unwrap() error { return ErrIncomplete }
```

Callers can use either identity or data:

```go
var incomplete *recipe.IncompleteError
if errors.As(err, &incomplete) {
    for _, field := range incomplete.Missing {
        // ...
    }
}

// Go 1.26+:
if incomplete, ok := errors.AsType[*recipe.IncompleteError](err); ok {
    // ...
}
```

Typed errors should:

- Use one receiver kind for all methods. Pointer vs value decides which type
  implements `error`, and therefore what `errors.As`/`AsType` matches. A
  `*ParseError` target does not match a stored `ParseError`.
- Use a pointer receiver if the type is mutable, large, or should not be copied.
- Implement `Error() string` without panicking on a nil receiver or a nil cause.
- Implement `Unwrap() error` when they wrap a sentinel or cause.
- Implement `Is` or `As` only when the default traversal is insufficient.
- Keep fields either immutable or documented as read-only.
- Avoid exposing fields that must maintain an invariant; use accessors or
  validation.
- Treat exported fields as API: adding a field breaks unkeyed literals, and
  changing a field's meaning is a behavior change.

**Return `error`, not the concrete type.** A nil `*ParseError` stored in an
`error` interface is non-nil, so `err != nil` is true and `errors.As` may still
match. Return the concrete type only inside the package.

### Opaque errors

Most internal errors should stay opaque. Return them as `error`, wrap them with
context, and do not export their types. Callers can still print them and can
still use `errors.Is`/`As` on any sentinels or types you deliberately expose.

```go
func (d *decoder) decodeHeader(r io.Reader) error {
    if err := d.readMagic(r); err != nil {
        return fmt.Errorf("decode header: %w", err)
    }
    return nil
}
```

"Opaque" does not mean "unwrapped." Wrapping preserves the chain for diagnostics
and for any sentinel you do expose. It means the caller should not need to know
the concrete type.

### Joined errors

`errors.Join` (Go 1.20) combines independent errors:

```go
func validate(v *Value) error {
    var errs []error
    if v.Name == "" {
        errs = append(errs, errors.New("name is required"))
    }
    if v.Count < 0 {
        errs = append(errs, errors.New("count must be non-negative"))
    }
    return errors.Join(errs...)
}
```

`errors.Join` returns `nil` if all arguments are `nil`. The result implements
`Unwrap() []error`, and `errors.Is`/`errors.As` traverse every child. Use it for
independent validation failures; do not use it to hide a single error.

`fmt.Errorf` also supports multiple `%w` verbs since Go 1.20:

```go
return fmt.Errorf("read config: %w: %w", ErrInvalidConfig, err)
```

That creates a tree containing both errors. This is powerful and easy to
misuse: `errors.Is(err, ErrInvalidConfig)` is now true even if the underlying
cause is an I/O error. Only wrap multiple errors when both identities are
genuinely part of the contract.

## 4.3 Wrapping

Wrapping adds context while preserving the cause:

```go
if err := f(); err != nil {
    return fmt.Errorf("open %q: %w", path, err)
}
```

`%w` and `%v` format the error identically; the only difference is identity.
`%w` makes the result implement `Unwrap() error`, so `errors.Is` and `errors.As`
can find the cause. `%v` formats the error as a string and does **not** preserve
identity.

Guidelines:

- **Wrap once, at the boundary where you have useful context.** Avoid wrapping
  the same error at every layer; the message becomes a paragraph and the chain
  becomes noisy. `fmt.Errorf("failed: %v", err)` adds no information and loses
  identity; return the error or wrap it with the operation.
- **Do not wrap `nil`.** `fmt.Errorf("...: %w", nil)` produces a non-nil error
  with `%!w(<nil>)`; check first.
- **Do not use `%w` for errors callers should not inspect.** If the cause is an
  implementation detail, `%v` is appropriate. Wrapping a dependency's error
  permanently exposes that dependency, so a database swap can become a breaking
  change.
- **Do not wrap a sentinel and then also return the sentinel directly** in
  different paths without documenting the difference. Callers should be able to
  use `errors.Is` uniformly.
- **Preserve the original cause** when translating between layers. If you must
  replace it, document why and consider a typed error with an `Unwrap` method.
- **Avoid wrapping a pointer whose element implements `error`.** Go 1.27's vet
  flags `fmt.Errorf("...: %w", p)` when `p` is `*E` and `E` implements `error`;
  callers asserting for `E` will usually fail.

`errors.Is` compares by identity, then by an `Is(error) bool` method, then by
unwrapping. `errors.As` looks for a type, then an `As(any) bool` method, then
unwraps. `errors.AsType` is the type-safe generic form added in Go 1.26:

```go
if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
    // use pathErr
}
```

It is usually clearer than the `var target *T; errors.As(err, &target)` form and
avoids the common mistake of passing a non-pointer target.

### Custom `Is` and `As`

Implement `Is` when equality is semantic rather than representational:

```go
type CodeError struct {
    Code int
}

func (e *CodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

func (e *CodeError) Is(target error) bool {
    t, ok := target.(*CodeError)
    return ok && t.Code == e.Code
}
```

A custom `Is` must compare `err` and `target` shallowly and must not call
`Unwrap` on either; the `errors` package already traverses the tree. It must not
panic on a wrong target type. Implement `As` only when a wrapper should expose a
different view of itself; it receives a non-nil pointer target and sets it only
on a match. Prefer `Unwrap` when the cause is simply nested.

If you implement `Unwrap() []error`, the slice must not contain nils.
`errors.Unwrap` returns nil for a multi-error, so never write a manual unwrap
loop; use `errors.Is`/`As`/`AsType`. `errors.Join(err)` is not equal to `err`,
even for one non-nil error, so do not use `Join` as a formatting wrapper.

## 4.4 Error strings and names

The official style rules are simple:

- Error strings should not be capitalized unless they begin with a proper noun
  or acronym.
- They should not end with punctuation.
- They should identify their origin when useful, often with a package or
  operation prefix.

Avoiding a redundant `error:` prefix and stop phrases like "failed to" or
"unable to" is a style convention, not a Go-team rule; the official pages are
silent on both. The goal is that `log.Printf("reading %s: %v", path, err)` reads
naturally and does not repeat context.

```go
// Good
errors.New("recipe: no recipe found")
fmt.Errorf("parse %q: %w", name, err)

// Avoid
errors.New("Something bad happened.")
```

These rules exist because errors are often printed after other context:
`log.Printf("reading %s: %v", path, err)` should not produce a spurious capital
letter or a doubled period
([Code Review Comments: Error Strings](https://go.dev/wiki/CodeReviewComments#error-strings)).

Error strings are not API. Do not write code that matches on them. If callers
need to distinguish conditions, expose a sentinel or type. If you change an
error message in a minor release, users who ignored this rule may break; that is
their bug, but it is still worth mentioning in release notes when the message is
prominent.

`Error()` must be side-effect free, deterministic, cheap, and panic-free. Do not
do I/O, take locks that can block, or build a stack trace inside it. Error text is
for humans; it is not covered by the Go compatibility promise and should not be
treated as stable.

Do not put secrets, tokens, passwords, or personal data in error messages. Error
strings end up in logs, crash reports, and monitoring systems.

## 4.5 Panic and recover

Go's conventional rule: **return errors; do not panic for expected failures**
([Code Review Comments: Don't Panic](https://go.dev/wiki/CodeReviewComments#dont-panic)).
Panics are for programmer errors and impossible states, not for bad user input.

Acceptable panics:

- `MustParse`-style helpers for static data and tests, where the input is a
  compile-time constant and a failure is a programming mistake.
- Invariant violations that indicate a bug in the library or its caller.
- A truly unrecoverable initialization failure, before any caller can handle it.

Unacceptable panics:

- Invalid UTF-8, malformed JSON, a missing field, a bad URL, a timeout, or any
  other input-dependent failure.
- A nil receiver that could be checked.
- A closed channel or a nil map write that the API could have prevented.

Recover only where continuing is meaningful:

- At a goroutine boundary, so one bad task does not crash the process.
- Around a plugin or callback whose behavior you do not control.
- In a server's per-request handler, where the framework can return a 500.

`recover` only works when called directly by a deferred function on the
panicking goroutine. A panic in a goroutine the library spawned crashes the
process unless that goroutine recovers it. If you recover, surface the panic
value and a stack trace; re-panic if you cannot handle it. Do not swallow it.

Never call `log.Fatal` or `os.Exit` in a library. They kill the host process,
skip defers, and give the caller no chance to handle the failure. `slog` has no
`Fatal` for this reason. `Must` helpers belong at startup or in tests, never in
a request handler where a bad input can crash the process.

A panic during `init` is a legitimate last resort when the package truly cannot
function and no caller can handle the failure, but it also makes the package
hostile to tests and tools. Prefer an explicit constructor with an error.

`debug.Stack()` captures the calling goroutine's stack; in a deferred recover it
captures the panicking stack. Treat it as potentially large and sensitive, and
keep it out of `Error()`.

A subtlety: since Go 1.21, `panic(nil)` produces a `*runtime.PanicNilError`
instead of a nil panic value, so `recover() != nil` is true. Do not rely on
`panic(nil)` as a control-flow signal; it was never a good idea.

## 4.6 Partial results and multi-errors

A function may return a value and an error at the same time. This is common and
useful, but it must be documented:

```go
// Parse returns the fields it could decode and an error describing the rest.
// The returned value is always non-nil, even when err is non-nil.
func Parse(input []byte) (*Value, error)
```

Rules:

- State whether the value is usable when the error is non-nil. The default is
  that a non-nil error makes the result unusable; partial results are an
  exception that must be documented.
- Do not return a value that looks complete but is missing data without marking
  it. The `recipe.Recipe` type uses `Missing []Field` and `Warnings []string` for
  this reason.
- If multiple independent errors occurred, use `errors.Join` or a typed
  aggregate with a slice of errors.
- If the caller must choose between the value and the error, make that explicit
  in the docs and tests.

The standard library shows the accepted shapes:

- `io.Reader` returns `n > 0` with an error, and callers must process the bytes
  before considering the error.
- `io.ReadAll` returns the data it read even when it returns an error.
- `json.Unmarshal` skips a field it cannot decode and completes as much as it
  can, returning the earliest `UnmarshalTypeError`.
- `bufio.Scanner` reports a terminal error once through `Err()`.

For validation, a `ValidationError` with `[]FieldError` is clearer than a joined
blob because callers can iterate the fields. Implement `Unwrap() []error` only
if each field error is independently meaningful to `errors.Is`; otherwise expose
`Fields()` and do not unwrap, because `Is` would traverse non-causal children.

`Close` is a special case. A `Close` that returns an error should document:

- Whether it is idempotent.
- Whether the error is the first error or a join of flush and close errors.
- Whether the caller may retry.
- Whether the resource is released even when `Close` fails.

## 4.7 Libraries and logging

Libraries should not log by default. Logging is an application policy: the
application decides the destination, format, level, sampling, and redaction. A
library that writes to `slog.Default()` or `log.Printf` imposes all of those
choices on its users and can leak data.

The `log/slog` package makes this explicit: the top-level functions use a
process-global default logger, and `slog.SetDefault` changes it for the whole
program ([log/slog docs](https://pkg.go.dev/log/slog)). A library that calls
`slog.Info` is therefore writing to a global chosen by someone else.

Preferred patterns:

- **Return errors and let the caller log them.**
- **Accept an optional `*slog.Logger`** in the constructor or as an option, and
  document that `nil` means "no logging."
- **Prefer `*slog.Logger` to `slog.Handler`.** Users "should not invoke Handler
  methods directly"; if you need to accept a handler, wrap it with
  `slog.New(handler)` internally.
- **Treat nil as discard.** `slog.New(slog.DiscardHandler)` (Go 1.24+) gives you
  a no-op logger. `slog.New(nil)` panics, so never pass a nil handler.
- **Expose a debug callback** for diagnostic events rather than logging them
  directly.
- **Never call `slog.SetDefault`, `log.SetOutput`, or `log.SetFlags`** from a
  library, and never capture `slog.Default()` in a package variable.

```go
type Option func(*config)

func WithLogger(l *slog.Logger) Option {
    return func(c *config) { c.logger = l }
}

func New(opts ...Option) *Client {
    cfg := config{logger: slog.New(slog.DiscardHandler)}
    for _, opt := range opts {
        opt(&cfg)
    }
    return &Client{log: cfg.logger}
}
```

If you do log:

- Use structured attributes, not formatted strings. `slog.Info(fmt.Sprintf(...))`
  defeats the point.
- Gate expensive attributes with `Enabled`. Arguments are evaluated even when
  the record is discarded.
- Prefer `LogAttrs` with typed `slog.Attr` values, `With` for common attributes,
  and `WithGroup` for namespaces.
- Pass `Context` to `InfoContext`/`DebugContext`/`LogAttrs` so handlers can
  extract trace IDs. Cancellation must not suppress a record.
- Do not store a logger in `context.Context`. The slog team removed that design
  because it created an implicit dependency.
- Use `slog.LogValuer` for expensive or sensitive values; redact secrets and
  personal data at the source.
- Do not log the same error you return; pick one.
- Test handlers with `testing/slogtest` (Go 1.21+), and assert decoded
  attributes rather than exact messages.
- Use `slog.NewMultiHandler` (Go 1.26+) when a library genuinely needs to fan
  out to multiple handlers; it joins child errors. It is not a reason to add a
  global logger.

Logging guidance for libraries is largely community convention rather than a
Go-team mandate. The design rationale is official: the slog team removed loggers
from `context.Context` because it created an implicit dependency and made code
harder to understand
([Structured Logging with slog](https://go.dev/blog/slog#the-design-process)).
The same reasoning applies to a global logger.

## 4.8 Error observability

Errors are a signal. If you want metrics, classify by type or code, not by
string:

```go
switch {
case errors.Is(err, ErrNotFound):
    notFound.Add(1)
case errors.Is(err, context.Canceled):
    canceled.Add(1)
default:
    failed.Add(1)
}
```

Do not wrap an error so aggressively that the classification is lost. If a
caller needs to distinguish "invalid input" from "internal failure," expose a
typed error or a sentinel for each. If a caller only needs the message, an
opaque wrapped error is enough.

`errors.AsType` makes classification cheaper and safer:

```go
if e, ok := errors.AsType[*HTTPError](err); ok && e.StatusCode == 429 {
    // retry with backoff
}
```

Do not expose a `Code() int` method on every error type "just in case." A
narrow, documented taxonomy is more useful than a generic integer that every
layer interprets differently.

For metrics, use a bounded label set such as `not_found`, `invalid`, `canceled`,
and `internal`. Never use `err.Error()` as a label: it has unbounded cardinality,
may contain personal data, and changes with wording. At process boundaries,
translate internal errors into stable codes; keep the mapping in one place and
document that codes are stable while text is not. Logs carry the human
narrative; metrics carry the counts and durations
([Logging v. instrumentation](https://peter.bourgon.org/blog/2016/02/07/logging-v-instrumentation.html),
community).

Use `errors.Is` for expected conditions (`fs.ErrNotExist`, `context.Canceled`,
`ErrNotFound`) and `errors.AsType` for structured details. Do not match on
`Error()` with strings or regular expressions, and do not compare against a fresh
`errors.New` value; it will never match.

## 4.9 Documenting the error contract

Every exported function that can fail should document:

- The sentinel errors it returns, and when.
- The error types it returns, and what fields are meaningful.
- Whether errors wrap, and whether `errors.Is`/`errors.As`/`AsType` work.
- Whether `==` is supported (it usually is not; `io.EOF` is the exception).
- Whether multiple errors can match, and the order in which they are visited.
- Whether `context.Canceled`/`context.DeadlineExceeded` can appear.
- Whether a partial result is returned, and whether it is usable.
- Whether the caller can retry, and under what conditions.
- That error text is for humans and is not stable.

Example:

```go
// Scrape extracts a recipe from UTF-8 HTML.
//
// It returns ErrInvalidURL if sourceURL is present but unparsable, and
// ErrUnsupportedSite if supported-only mode is enabled and the host is not
// registered. If no recipe-shaped data exists, it returns ErrNotFound.
//
// With WithRequireComplete, a partial *Recipe is returned together with an
// *IncompleteError that unwraps to ErrIncomplete. Otherwise a partial result
// is returned with no error and Missing records the absent fields.
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error)
```

The exact contract belongs in the doc comment, not only in a design document.
Users read `pkg.go.dev`, and the doc comment is the API.

## 4.10 Testing errors

Test the contract, not the prose:

```go
func TestScrapeNotFound(t *testing.T) {
    _, err := recipe.Scrape([]byte("<html></html>"), "")
    if !errors.Is(err, recipe.ErrNotFound) {
        t.Fatalf("err = %v, want ErrNotFound", err)
    }
}

func TestIncompleteError(t *testing.T) {
    _, err := recipe.Scrape(html, "", recipe.WithRequireComplete())
    var incomplete *recipe.IncompleteError
    if !errors.As(err, &incomplete) {
        t.Fatalf("err = %v, want *IncompleteError", err)
    }
    if !errors.Is(err, recipe.ErrIncomplete) {
        t.Fatalf("err = %v, want ErrIncomplete", err)
    }
}
```

Test:

- The sentinel is found through wrapping.
- The typed error is found through wrapping.
- `errors.AsType` and `errors.As` agree.
- Joined errors match every child.
- A nil error is not matched by anything.
- The error message is useful, but do not assert its exact text unless it is a
  stable contract.

See [Testing](08-testing.md) for table tests and fuzzing error paths.

## 4.11 Checklist

- [ ] Expected failures return errors, not panics.
- [ ] Each error is handled once (returned with context, or logged, not both).
- [ ] Sentinels are exported only when callers need them, and are returned
      wrapped unless `==` is contractual.
- [ ] Error types carry useful data, use one receiver kind, and unwrap correctly.
- [ ] `%w` is used deliberately; multiple `%w` only when both identities matter.
- [ ] Custom `Is` is shallow and never calls `Unwrap`; `Unwrap() []error` has no
      nils.
- [ ] No typed nil pointer is returned as `error`.
- [ ] Error strings are lowercase, unpunctuated, and free of secrets.
- [ ] Partial-result semantics are documented and tested.
- [ ] The library does not write to the global logger and never calls
      `log.Fatal`/`os.Exit`.
- [ ] If logging is supported, it accepts `*slog.Logger`, treats nil as discard,
      and gates expensive attributes with `Enabled`.
- [ ] `errors.Is`/`As`/`AsType` behavior is tested through wrapping.
- [ ] The doc comment states the error contract, including whether `==` works.
