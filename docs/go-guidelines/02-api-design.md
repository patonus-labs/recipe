# 2. API design

The public API is the part of the library users cannot avoid. It should be small,
predictable, and hard to misuse. This chapter covers the decisions that are
expensive to change later: names, constructors, options, interfaces, ownership,
context, and the shape of generic APIs.

## Rules at a glance

- Design from real call sites; write the example before the signature.
- Export less. Every exported name is a compatibility commitment.
- Return concrete types; accept interfaces at the consumer's boundary. The
  exception is when the interface itself is the product.
- Make the zero value useful, or make it clearly invalid.
- Prefer a constructor over a partially initialized value.
- Never add configuration by changing an existing signature; even adding a
  variadic parameter breaks function-type assignments.
- Keep interfaces small and define them where they are used.
- Choose the configuration shape deliberately: functional options when most
  callers pass nothing, an options struct when most callers set several fields,
  and option values when options must merge across packages.
- Document ownership of every slice, map, pointer, and channel.
- Put `context.Context` first when a function is request-scoped; do not store it
  in a struct, and never pass nil.
- Add generics when they remove real duplication or `any`, not to look modern.
- Treat error contracts as part of the API.

## 2.1 Start from call sites

Write the call sites first. This exposes awkward argument order, unnecessary
setup, and ambiguous names before they become permanent.

```go
// The common case should read like this.
r, err := recipe.Scrape(html, sourceURL)
if err != nil {
    return err
}

// Not like this.
cfg := recipe.NewConfig()
cfg.SourceURL = sourceURL
cfg.SupportedOnly = true
p := recipe.NewParser(cfg)
r, err := p.Parse(html)
```

The first version is not automatically better because it is shorter. It is
better because the caller's intent is visible and the default behavior is
obvious. A more complex API can be added alongside it if real users need it.

A useful exercise is to write the godoc page before the implementation. If the
first paragraph needs three paragraphs of caveats, the API is probably too
clever or too broad.

## 2.2 Names

Names are the densest documentation you will write. Go's conventions are
unusually consistent:

- **Package names** are short, lowercase, singular, and descriptive. Avoid
  `util`, `common`, `misc`, `api`, `types`, and `interfaces`
  ([Code Review Comments: Package Names](https://go.dev/wiki/CodeReviewComments#package-names)).
  The package name is part of every call site, so `chubby.File` is better than
  `chubby.ChubbyFile`.
- **Exported identifiers** should not repeat the package name. `http.Client`,
  not `http.HTTPClient`.
- **Initialisms** keep a consistent case: `URL`, `ID`, `HTTP`, `JSON`, `SQL`.
  Write `ServeHTTP`, not `ServeHttp`; `appID`, not `appId`
  ([Code Review Comments: Initialisms](https://go.dev/wiki/CodeReviewComments#initialisms)).
- **Receivers** are short and consistent: `c` for `Client`, `s` for `Server`.
  Do not use `this` or `self`
  ([Code Review Comments: Receiver Names](https://go.dev/wiki/CodeReviewComments#receiver-names)).
- **Constructors** are usually `New`, `NewX`, `Open`, or `Parse`. `New`
  returning `*T` is idiomatic when initialization is required. `Open` implies
  I/O and usually a `Close`; `Parse` implies input validation; `MustParse`
  implies a panic on invalid static input.
- **Error sentinels** start with `Err`: `ErrNotFound`, `ErrInvalidURL`.
  **Error types** end with `Error`: `IncompleteError`, `PathError`.
- Avoid suffixes that describe the implementation rather than the concept:
  `Interface`, `Impl`, `Base`, `Abstract`, `Manager`, `Helper`. They add
  syllables without adding meaning.

Names should be predictable. A user who knows the package should be able to
guess the name of the next function. Consistency within the package matters more
than personal taste; if an existing name is imperfect but established, do not
rename it without a major version.

## 2.3 Constructors and zero values

Go's zero values are a feature. When a type can work without a constructor, make
it work:

```go
var buf bytes.Buffer // ready to use
var mu sync.Mutex    // ready to use
```

Document the zero value explicitly. If it is not usable, say so and return an
error or panic with a clear message on first use, rather than failing later in a
confusing place.

```go
// Client is safe for concurrent use. The zero value is not usable; call New.
type Client struct {
    transport *http.Transport
}

func New(transport *http.Transport) *Client
```

Constructors are for invariants that the zero value cannot express:

- Required dependencies.
- Validated configuration.
- Resources that need cleanup.
- Caches or indexes that are expensive to build.

Constructor rules:

- **Return a concrete type**, usually `*T`. Returning an interface hides methods
  and makes the implementation harder to extend
  ([Code Review Comments: Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces)).
  The exception is a type that exists only to implement an interface and whose
  concrete identity is irrelevant; there, returning the interface is deliberate
  and Effective Go endorses it
  ([Effective Go: Generality](https://go.dev/doc/effective_go#generality)).
  `crc32.NewIEEE` returns `hash.Hash32`; `cipher.NewCTR` returns `cipher.Stream`.
- **Name the constructor for the operation.** `New` builds from in-memory
  inputs; `Open` acquires an external resource by name and usually implies
  `Close`; `Dial` establishes a connection; `Parse` validates input. Go has no
  official prose for this distinction, but the standard library is consistent
  (`os.Open`, `sql.Open`, `zip.OpenReader` vs `bufio.NewReader`,
  `http.NewRequest`).
- **Validate eagerly.** Return an error for invalid configuration instead of
  discovering it on the first request.
- **Do not start goroutines, open network connections, or read the environment**
  unless the constructor's name says so (`Open`, `Dial`, `Listen`). A
  constructor that does I/O is hard to test and hard to cancel.
- **Do not return `nil, nil`.** If construction can fail, return an error. A
  bare `nil` result is acceptable only when it is documented and meaningful, as
  with `os.NewFile`, which returns nil for an invalid file descriptor.
- **Use `MustX` only for programmer errors** — static data, generated tables, and
  tests. `regexp.MustCompile` is the model. A `Must` helper in a request handler
  turns a bad input into a crashed process.
- **A panic in a constructor is acceptable only when the failure is API misuse**
  that the caller cannot reasonably handle, such as `slog.New(nil)`. Document it.
- **Document whether the caller owns the result** and whether it must call
  `Close`.

A useful zero value is not mandatory, but silence is the wrong choice. `netip.Addr`
documents that its zero value is not a valid IP address and provides `IsValid`;
`sql.DB` must be created with `sql.Open`. Both are good designs because the
contract is explicit. Pick one and say so in the doc comment.

Pointer vs value constructors:

- Return `*T` for mutable types, types containing locks, large structs, and types
  with a `Close` method.
- Return `T` for small, immutable value types where copying is expected.
- Be consistent across the type's methods. Mixing pointer and value receivers
  makes the method set confusing
  ([Code Review Comments: Receiver Type](https://go.dev/wiki/CodeReviewComments#receiver-type)).

## 2.4 Configuration: options, config structs, builders

There is no single official Go configuration pattern. The standard library uses
several: `http.Server` is a struct with fields and sane zero values;
`http.Client` has a `Transport` field; `log/slog` uses a handler and options
struct; `flag` uses a `FlagSet`. The right choice depends on how the API will
grow.

One rule cuts across all of them: **you cannot add configuration by changing an
existing signature.** Adding even a variadic parameter changes the function's
type, so `var f func(string) = pkg.Run` stops compiling when `Run` becomes
`func(string, ...int)`
([Go Modules: v2 and Beyond](https://go.dev/blog/module-compatibility#adding-to-a-function)).
If you expect options later, design the variadic seam now, or add a new function
alongside the old one.

### Decision table

| Pattern | Best for | Strengths | Costs |
|---|---|---|---|
| Defaults plus a config struct | Small, data-like configuration; users may want to inspect or copy it | Simple, discoverable, easy to serialize; adding fields is compatible for keyed literals | Zero values need meaning; cannot enforce required fields without validation; callers can construct invalid combinations; adding a non-comparable field breaks `==` |
| Functional options (`...Option`) | Open-ended, additive behavior; many optional knobs; defaults matter | Additive; callers only name what they change; options can validate; reads well for a few options | Opaque; order can matter; hard to introspect; each option is usually a closure; external packages cannot implement a sealed option type |
| Option values (`Options` built by functions) | Options must merge across defaults, config, flags, or packages | Composable; inspectable; supports later-wins and `JoinOptions`/`GetOption`; no closure per option | A mini option language; more API surface; newer and less familiar |
| Builder | Complex construction with required steps and derived state | Can enforce ordering and invariants; good for generated or hierarchical config | Verbose; mutable intermediate state; easy to forget `Build`; overkill for most libraries |
| Plain parameters | One or two obvious values | Simplest; no allocation; no API surface | Becomes unreadable as the count grows; boolean parameters are especially opaque |

Go 1.27's `encoding/json/v2` is the standard-library example of option values:
`Options` is a value type built by functions such as `Deterministic(true)`,
combined with `JoinOptions`, and inspected with `GetOption`
([encoding/json/v2](https://pkg.go.dev/encoding/json/v2#Options)). Use this shape
when options need to be merged or inspected; functional options hide their
contents by design.

### Functional options

Functional options are a community pattern, popularized by Dave Cheney
([Functional options for friendly APIs](https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis))
and Rob Pike's self-referential functions talk. They are not mandated by the Go
team, but they are widely understood.

```go
type Option func(*config)

func WithTimeout(d time.Duration) Option {
    return func(c *config) { c.timeout = d }
}

func New(opts ...Option) *Client {
    cfg := config{timeout: 30 * time.Second}
    for _, opt := range opts {
        opt(&cfg)
    }
    return &Client{timeout: cfg.timeout}
}
```

Use them when:

- The default configuration is good for most callers.
- The set of knobs is expected to grow.
- You want each option to validate itself.
- Callers should not be able to construct an invalid partial config.

Avoid them when:

- The configuration is data that users need to inspect, compare, or serialize.
- There are only one or two parameters; a plain argument is clearer.
- Options would need to be applied in a specific order; that is a hidden
  contract.
- You need third parties to implement options. A function type whose parameter
  is unexported is a sealed set by design; that is often desirable, but document
  it.

Rules for options:

- **Options are additive.** Never change the meaning or default of an existing
  option in a minor release. Add a new option instead. This is a design rule
  rather than an official Go statement; it follows from the compatibility
  promise's "add, don't change" principle.
- **Document repeat semantics.** Does calling an option twice overwrite the
  previous value, accumulate values, or return an error? Google's own options
  document this explicitly: some "add additional" values, others "overwrite
  earlier values"
  ([Google Go Style Guide: Variadic options](https://google.github.io/styleguide/go/best-practices#variadic-options)).
  Pick one per option and test it.
- **Apply defaults first, then options in the order given.** Last writer wins for
  non-cumulative settings. Better: design options so order does not matter.
- **Decide what a nil option means.** Panic with a clear message, return an
  error, or ignore it; do not let a nil option cause a nil dereference later.
- **Take a value, not an enable-only flag.** `FailFast(bool)` composes when the
  caller computes options; `EnableFailFast()` does not let the caller turn it
  off. Prefer a typed value over a bare boolean when the setting may grow.
- **Options are not for required parameters.** Required dependencies belong in
  the constructor signature. An option that must be set is a required argument
  wearing a disguise.
- **Do not let options mutate global state.** Options configure the value being
  constructed, not the process.
- **Do not expose a mutable package-level `var DefaultOptions = []Option{...}`.**
  A caller can mutate the slice and change every future construction in the
  process. Keep defaults private or return a copy.
- **Keep the option type opaque.** `type Option func(*config)` prevents external
  implementations because `config` is unexported. That is a feature if you want
  a closed set; it is a limitation if you want plugins.

### Config structs

A config struct is often better for library APIs that wrap a data format or a
service:

```go
type Config struct {
    BaseURL string
    Timeout time.Duration
    Retries int
}

func New(cfg Config) (*Client, error)
```

Strengths: discoverable, inspectable, easy to build from JSON or flags, and
adding a field is usually compatible. Costs: zero values need defaults, and
callers can create combinations you never intended. Validate in `New` and
document which fields are required.

If you use a config struct, do not expose it as a mutable field on the client
and read it concurrently. Copy the values you need at construction time, or
document that the config must not be modified afterward.

### Builders

Builders are rare in idiomatic Go for a reason. They introduce mutable
intermediate state, and it is easy to forget the final `Build` call. Use them
only when construction has genuinely ordered steps or derived invariants that a
config struct cannot express. If you do, make the zero value useless and make
`Build` validate everything.

## 2.5 Interfaces

The official guidance is short and often misquoted:

> Go interfaces generally belong in the package that uses values of the
> interface type, not the package that implements those values. The implementing
> package should return concrete (usually pointer or struct) types.
>
> — [Code Review Comments: Interfaces](https://go.dev/wiki/CodeReviewComments#interfaces)

In practice:

- **Accept interfaces, return concrete types.** A function can accept a small
  interface to decouple from an implementation; it should return the concrete
  type so callers can use all its methods.
- **Define the interface where it is consumed.** If package `consumer` needs
  only `Read`, it can define `type Reader interface { Read([]byte) (int, error) }`
  and accept anything that satisfies it. The producer does not need to export a
  matching interface.
- **Do not export an interface "for mocking."** Design the API so the real
  implementation is testable, or let the consumer define the fake.
- **Do not define an interface before you have a use case.** Without a real
  caller, you cannot know the right method set.
- **Keep interfaces small.** `io.Reader`, `io.Writer`, and `http.Handler` are
  one-method interfaces. Small interfaces compose; large interfaces are hard to
  implement and hard to fake.
- **Avoid `any` in public signatures** unless the function is genuinely
  dynamic (formatting, reflection, JSON). Prefer a concrete type, a small
  interface, or a generic type parameter.

A producer-side interface that exists only to return it is a common anti-pattern:

```go
// Avoid: the interface adds nothing and hides the concrete type.
type Thinger interface { Thing() bool }
func NewThinger() Thinger

// Prefer: return the concrete type; consumers can define what they need.
type Thinger struct{ /* ... */ }
func (t *Thinger) Thing() bool
func NewThinger() *Thinger
```

Export an interface when one of these is true:

- **It is the product or protocol.** `io.Reader`, `http.Handler`,
  `database/sql/driver.Driver`, and `slog.Handler` exist so callers can
  implement or substitute behavior.
- **A factory chooses among implementations at runtime** and the choice is part
  of the API.
- **The interface breaks a dependency cycle.** That is usually a design smell,
  but it can be the least-bad option.
- **Hiding the concrete type protects an invariant** that callers could break by
  using the full method set. Document exactly what is hidden and why.

Otherwise, export the concrete type. If callers need a narrower view, they can
define it themselves.

Do not grow a published interface. Adding a method breaks every external
implementation. Instead, add a second, optional interface and detect it:

```go
if f, ok := w.(interface{ Flush() error }); ok {
    _ = f.Flush()
}
```

The standard library uses this pattern throughout `net/http`, and Go 1.20's
`http.ResponseController` generalizes it: it discovers optional methods and
returns `http.ErrNotSupported` when the underlying handler does not implement
them ([net/http.ResponseController](https://pkg.go.dev/net/http#NewResponseController)).

Interface embedding is useful for composition (`io.ReadWriter` is `Reader` plus
`Writer`), but it also promises that every implementer provides the whole union.
Adding a method to an embedded interface later breaks all of them. Prefer
composing small interfaces explicitly, and avoid embedding interfaces you do not
control in a public type.

## 2.6 Concrete types, methods, and embedding

### Pointer vs value receivers

The default is a pointer receiver when in doubt. Use a value receiver for small,
immutable values with no mutable fields and no pointers, such as `time.Time`.
Never mix receiver types for the same type unless you have a deliberate reason
([Code Review Comments: Receiver Type](https://go.dev/wiki/CodeReviewComments#receiver-type)).

Key rules:

- Mutating methods need pointer receivers.
- Types containing `sync.Mutex`, `sync.Once`, or other synchronization
  primitives must use pointer receivers to avoid copying the lock.
- Large structs and arrays should use pointer receivers.
- Maps, funcs, and channels should not be pointer receivers unless the method
  reassigns them.
- A slice receiver should be a pointer only if the method reslices or
  reallocates.

Do not copy a value of type `T` if its methods are on `*T`; the copy may alias
internal state
([Code Review Comments: Copying](https://go.dev/wiki/CodeReviewComments#copying)).

**Method sets are API.** The method set of `T` contains methods with receiver
`T`; the method set of `*T` contains methods with receiver `T` or `*T`
([Go spec: Method sets](https://go.dev/ref/spec#Method_sets)). Two consequences:

- Pointer methods require an addressable value. If `NewT` returns `T` and `Do`
  has a pointer receiver, `NewT().Do()` does not compile.
- Changing a method from a value receiver to a pointer receiver silently removes
  `T` from every interface it used to satisfy. The compiler will not warn your
  users. Choose receiver kinds once and treat a change as a breaking change.

### Embedding

Embedding is composition, not inheritance. It promotes methods and fields, which
can be convenient, but it also exposes them as part of your type's method set.
That can be a compatibility trap: a future method added to the embedded type
silently becomes part of your API and may conflict with another embedded type.

Use embedding when:

- You intentionally want to promote the full method set (for example, wrapping
  an `io.Reader` with extra behavior).
- The embedded type is an implementation detail and you control its evolution.
- The resulting API is still understandable in godoc.

Avoid embedding when:

- You only need a few methods; use a named field instead.
- The embedded type is from another module and may grow.
- You need to control the documentation or the method set.
- The embedded type is a concrete type in a public struct. It promotes every
  exported method, including methods added in future versions, and exposes the
  field by name. A named field plus forwarding methods is more work but keeps
  your API intentional.
- The embedded type is `sync.Mutex` or a similar synchronization primitive.
  Embedding exports `Lock` and `Unlock`, invites callers to copy the value, and
  makes the zero value look like a lock. Use an unexported `mu sync.Mutex`
  field.
- The embedded type is unexported. It still promotes its exported methods into
  your public API; the field name is hidden, but the methods are not.

The Go 1 compatibility document calls out a related trap: adding a method to a
non-interface type can break a user struct that embeds it alongside another type
with a method of the same name. That case is explicitly outside the compatibility
guarantee ([Go 1 and the Future of Go Programs](https://go.dev/doc/go1compat#expectations)).

Embedding an interface in a struct is a common way to build a decorator, but a
nil embedded interface panics on call. Document it or provide a constructor that
ensures it is set.

### Exported structs

Exported structs are convenient but hard to evolve. Adding a field breaks
unkeyed composite literals, which is why the Go 1 compatibility document
recommends keyed literals for types from other packages
([Go 1 and the Future of Go Programs](https://go.dev/doc/go1compat#expectations)).
If a struct is likely to grow, consider:

- Keeping fields unexported and providing accessors (verbose, but evolvable).
- Making the struct an opaque handle returned by a constructor.
- Documenting that users must use keyed literals and treat the struct as opaque.

There is no universal answer. A plain data struct is often the right choice for
a result type; a configuration or client type usually benefits from unexported
fields and constructors.

### Type aliases

A type alias (`type A = B`) exposes the identity of `B`. It is useful for
migration and for aliasing a type without changing its methods. It is a poor
tool for creating a new API: the alias has no distinct method set, and users can
use the underlying type interchangeably. Prefer a defined type
(`type A B`) when you want a new type with its own methods and documentation.

Generic type aliases are fully supported since Go 1.24 (the experiment was
removed in Go 1.25). They name an instantiation and are useful for migration:

```go
type StringSet = Set[string] // Go 1.24+
```

The standard library uses an alias-to-internal-type as a deliberate opacity
trick: `encoding/json/v2.Options` is an alias to an internal options type, so
callers can pass and combine it but cannot depend on its representation. That is
a legitimate exception to "don't expose unexported types"; document the
opacity and provide constructors and accessors.

## 2.7 Ownership and memory

Every slice, map, pointer, and channel crossing the API boundary needs an
ownership rule. Document it.

Common contracts:

- **Caller owns the input.** The library reads it during the call and does not
  retain it. This is the simplest and safest contract.
- **Library retains a copy.** The library copies the data and the caller may
  mutate the original afterward. Document the copy; it has a cost.
- **Library retains the reference.** The caller must not mutate the data until
  the library is done, and the library must not retain it longer than
  documented. This is fast but fragile; use sparingly.
- **Library returns a copy.** The caller may mutate the result freely. This is
  the safest output contract; `SupportedHosts` in this repository returns a
  sorted copy for exactly this reason.
- **Library returns internal state.** The caller must treat it as read-only.
  This is only acceptable if the type is immutable or if the documentation is
  unambiguous and the risk is understood.

The standard library is the best source of concrete wording:

- `io.Reader`: "Implementations must not retain p."
- `bytes.Buffer.Bytes`: valid "only until the next buffer modification"; changes
  to the slice affect future reads.
- `bufio.Scanner.Bytes`: the result "may point to data that will be overwritten
  by a subsequent call to Scan."
- `slog.Handler.WithAttrs`: "The Handler owns the slice: it may retain, modify or
  discard it."

The rule is **copy or document**, not "always copy." Copying a large buffer at
every boundary can dominate the profile; aliasing without a contract is a
lifetime bug waiting to happen. A `string` is immutable and safe to retain; a
`[]byte` is mutable and aliasable, so returning one from a getter leaks internal
state unless you copy. `strings.Clone`, `bytes.Clone`, `slices.Clone`, and
`maps.Clone` make the copy explicit.

Nil versus empty:

- A nil slice is a valid zero value and usually means "no items." Do not make
  callers distinguish nil from empty unless the distinction is meaningful
  ([Code Review Comments: Declaring Empty Slices](https://go.dev/wiki/CodeReviewComments#declaring-empty-slices)).
- JSON is the common exception: `nil` encodes as `null`, `[]T{}` encodes as
  `[]`. If your library serializes results, document which one users should
  expect.
- Returning `nil` for a slice is usually fine; returning a non-nil empty slice
  is also fine. Pick one and be consistent.

Retaining caller memory is a common source of leaks:

```go
// Bad: the result keeps the entire input buffer alive.
func Parse(b []byte) *Value {
    return &Value{raw: b[:10]}
}

// Better: copy what you need.
func Parse(b []byte) *Value {
    raw := string(b[:10])
    return &Value{raw: raw}
}
```

If you accept an `io.Reader`, do not retain it after the call unless the API
says so. If you accept a `[]byte`, do not stash it in a long-lived cache without
copying.

## 2.8 Context

`context.Context` carries cancellation, deadlines, and request-scoped values
across API boundaries. The official rules:

- Pass it as the **first parameter**, named `ctx`
  ([Code Review Comments: Contexts](https://go.dev/wiki/CodeReviewComments#contexts)).
- **Do not store it in a struct.** Add a `ctx` parameter to each method that
  needs it.
- **Do not create custom context types** or accept a narrower interface in
  function signatures.
- **Never pass a nil Context.** Use `context.TODO()` if you are unsure which
  context to use; a nil context causes a panic in most implementations.
- Use `context.Background()` at the top of the program, not inside a library
  that was called with a context.
- Do not use context values for required parameters. If a value is required,
  make it an explicit argument.

If an existing API lacks context, do not change its signature. Add a new method
with a `Context` suffix and let the old method delegate with
`context.Background()`; `database/sql` did this with `Query`/`QueryContext`.
The standard-library exception is `http.Request`, which stores its context
because `http.Client.Do` could not change signature; the field is unexported and
`http.NewRequestWithContext` documents the lifetime
([Contexts and structs](https://go.dev/blog/context-and-structs)).

When does a library need context?

- Network, filesystem, database, or other blocking I/O.
- Long CPU-bound work that should be cancellable.
- Operations that fan out to other services.
- Any API that may become blocking in the future.

A pure, fast, in-memory function often does not need context. Adding it
everywhere creates noise and encourages callers to pass `context.TODO()`. If you
add it, honor cancellation promptly: check `ctx.Err()` at entry and in long
loops, pass the context downstream, and make spawned goroutines observe it.
Cancellation is conventionally reported with `ctx.Err()`.

Use `context.WithCancelCause`/`Cause` (Go 1.20) when the reason for cancellation
matters, `context.WithoutCancel` (Go 1.21) to detach a background operation from
a request's cancellation while keeping its values, and `context.AfterFunc`
(Go 1.21) to run cleanup when a context is done.

```go
func (c *Client) Fetch(ctx context.Context, url string) (*Response, error) {
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }
    return c.do(req)
}
```

Do not start a goroutine that outlives `ctx` without a documented shutdown path.
The context is a lifetime signal, not a magic cancel button for goroutines you
forgot to own.

## 2.9 Generics in public APIs

Generics are a tool for type-safe reuse, not a goal. The official introduction
is at [Go Generics](https://go.dev/doc/tutorial/generics), the design rationale
is [When To Use Generics](https://go.dev/blog/when-generics), and the language
reference is the [Go spec](https://go.dev/ref/spec#Type_parameter_declarations).

The official criterion is narrow: use type parameters when you are "writing the
exact same code multiple times, where the only difference between the copies is
that the code uses different types." That usually means containers, algorithms,
and data structures whose method bodies are identical for every instantiation.

Use generics when:

- You are implementing a container or algorithm whose behavior is independent of
  the element type.
- You would otherwise use `any` and type assertions, losing compile-time safety.
- The type parameter appears in more than one place and carries real meaning.
- A standard generic function already exists (`slices.Sort`, `maps.Clone`,
  `cmp.Compare`); use it instead of reinventing it.

Avoid generics when:

- A small interface expresses the behavior more clearly. `ReadSome[T io.Reader]`
  is worse than `ReadSome(io.Reader)`: the interface is the abstraction, and
  type parameters add nothing.
- The implementations differ by type; write separate functions or use an
  interface.
- The type parameter appears only once; it adds ceremony without safety.
- The constraint would expose implementation details or force callers into a
  narrow set of types.
- You are building a generic `Result[T]`, `Option[T]`, or repository layer that
  fights Go's error and composition idioms.
- You need methods with type parameters on a type that must satisfy an
  interface. Go 1.27 allows generic methods, but interface methods still cannot
  have type parameters, and generic methods cannot implement interface methods
  ([Go 1.27 release notes](https://go.dev/doc/go1.27#language)). A generic method
  can never satisfy an interface, so use it for local conveniences, not for a
  type's core protocol.

Constraints are API. `func Clone[S ~[]E, E any](s S) S` accepts named slice types
because of the `~`; without it, a caller with `type IDs []int` must convert.
`cmp.Ordered` (Go 1.21) is the standard ordered constraint; prefer it to a
hand-written union. Prefer a function parameter to a method constraint when you
can: requiring a `Compare` method forces callers to define methods on basic
types, while `cmp func(T, T) int` accepts `cmp.Compare`.

Type parameters and constraints are part of the public API. Changing a
constraint can break callers; adding a type parameter changes the function's
identity. Start with concrete types and generalize only when a second real use
case appears. Generic type aliases (Go 1.24+) name an instantiation and share
the target's identity; use them for migration, not to create a new type.

For iteration, prefer a slice when the result is small and finite, and an
iterator (`iter.Seq[V]`) when the sequence may be large, streaming, or
expensive to materialize. See [Generics and iterators](06-generics.md).

## 2.10 Error contracts are API

Error values are part of the public surface. A caller may write:

```go
if errors.Is(err, recipe.ErrNotFound) { ... }
var incomplete *recipe.IncompleteError
if errors.As(err, &incomplete) { ... }
```

That only works if you document and preserve the contract. Decide:

- Which sentinel errors exist, and what they mean.
- Which errors wrap others, and whether `errors.Is`/`errors.As` traverse them.
- Whether an error is returned alongside a partial result.
- Whether `Close` can return an error, and whether it is idempotent.
- Whether errors are safe to compare by string (they should not be; strings are
  not a contract).

Do not expose internal error types just because they are convenient. Wrap them
in a public type or sentinel if callers need to inspect them.

Two rules that are easy to miss:

- **Wrapping is a promise.** The Go blog puts it directly: "Wrapping an error
  makes that error part of your API"
  ([Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors#whether-to-wrap)).
  If you wrap a caller-supplied reader's error, callers can inspect it forever.
  If you wrap a database driver's error, swapping the driver later becomes a
  breaking change.
- **Return `error`, not a concrete error type.** A typed nil pointer stored in
  an `error` interface is non-nil, which produces the classic `err != nil` bug.
  If the function always fails, return `error` and let `errors.Is`/`As` do the
  classification.

An `Is` method must compare shallowly and must not call `Unwrap`; the `errors`
package already handles traversal
([errors.Is](https://pkg.go.dev/errors#Is)). Use `errors.AsType` (Go 1.26) for
type-safe inspection. See [Errors](04-errors.md) for the full taxonomy.

## 2.11 Testability

A library that is hard to test is hard to use. Design for testability without
adding test-only API:

- **Accept the smallest standard interface that does the job.** `Save(w io.Writer)`
  is testable with `bytes.Buffer`; `Save(f *os.File)` is not. `fs.FS`
  (`os.DirFS`, `fstest.MapFS`), `http.RoundTripper`, and `driver.Connector` play
  the same role for files, HTTP, and databases.
- **Inject dependencies through constructors or options:** clock, random source,
  `http.Client`, `fs.FS`, `io.Reader`.
- **Prefer instance state to globals.** Package-level registries create
  order-dependent tests; one test's fake leaks into the next, especially with
  `t.Parallel` or `-run` filters. Pass the dependency explicitly.
- **Do not export test doubles or test-only back doors.** If a knob is useful in
  production, make it an option; otherwise keep the fake in `yourpkg_test`.
- **Use `internal` packages and `export_test.go` for white-box tests;** do not
  export a symbol just so an external test can reach it.
- **Provide examples as executable documentation;** they double as tests.

For time, `testing/synctest` (GA in Go 1.25) is often better than injecting a
clock. It runs a test in a bubble where `time` uses a fake clock that advances
when every goroutine is blocked, so tests that would sleep for seconds run
immediately ([testing/synctest](https://pkg.go.dev/testing/synctest)). Keep a
clock seam only when you need to control time across process boundaries or
outside the bubble.

For randomness, Go 1.26/1.27 moved deterministic crypto tests toward
`testing/cryptotest.SetGlobalRandom`, which replaces the old practice of adding
a production `Rand` field to `tls.Config` just for tests
([Go 1.27 release notes](https://go.dev/doc/go1.27)). Test-only global
control belongs in tests, not in the public API.

If a dependency is optional, make the zero value choose a sensible default
(`http.DefaultClient`, `time.Now`, `crypto/rand.Reader`) but allow injection.
Document the default.

## 2.12 API review checklist

Before freezing an API, ask:

- Does the common call site fit on one or two lines?
- Can a user guess the name of the function from the package docs?
- Is the zero value usable, or clearly invalid?
- Is every exported identifier documented with its ownership and concurrency
  semantics?
- Are errors identifiable with `errors.Is`/`errors.As` where it matters?
- Is the interface defined by the consumer, not the producer? If the producer
  exports one, is it the product or protocol?
- Does the API return concrete types, unless the interface is the product?
- Is `context.Context` in the right place, only where it belongs, and never nil?
- Are options additive, order-independent where possible, and documented for
  repeat/nil semantics?
- Is the configuration shape right: options for many optional knobs, a struct
  for data, option values for cross-package merging?
- Does adding a field to an exported struct remain safe for keyed literals, and
  does it keep `==` valid if users compare values?
- Are receiver kinds consistent, and would changing one break a method set?
- Is any exported type embedding a concrete type or a lock?
- Are aliases used only for migration or deliberate opacity, not as new types?
- Are errors returned as `error`, never as a typed nil pointer?
- Is the dependency tree small enough to justify?
- Would a new user know what to do after reading `pkg.go.dev`?

Use the [review checklist](14-checklist.md) for the full list.
