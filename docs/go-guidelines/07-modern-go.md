# 7. Modern Go reference: 1.21 through 1.27

Go changed substantially between 1.21 and 1.27. This chapter is the reference for
what changed, when to adopt it, and what it costs. It is organized by release,
then by the decisions a library author actually makes.

## Rules at a glance

- Declare the oldest `go` line you test. Since Go 1.21 it is a hard minimum.
- The `go` line gates **language** features, not standard-library symbols. The
  compiler will happily let you call a 1.27 API from a `go 1.25` module; `go vet`
  and `go test` will not.
- Prefer stable language features inside implementations; be conservative in
  exported APIs.
- Adopt `log/slog` for logging, `slices`/`maps`/`cmp` for generic operations,
  and `errors.AsType` for typed error extraction.
- Use `iter.Seq` for lazy sequences, `unique` for bounded interning, `weak` for
  caches, and `os.Root` for untrusted paths.
- Treat `encoding/json/v2` as a new wire format, not a drop-in performance
  upgrade.
- Use `testing/synctest` for time, `B.Loop` for benchmarks, and `T.Context` for
  test lifetimes.
- Run `go fix` on a branch; review every change. Run `go vet`/`go test` so
  `stdversion` catches too-new standard-library symbols.
- Keep `toolchain`, `godebug`, and `//go:debug` out of libraries; they are
  main-module-only and ignored by consumers.
- Only `simd`, `simd/archsimd`, and `runtime/secret` still require
  `GOEXPERIMENT` to enable in Go 1.27. Everything else in this chapter is stable
  or built in by default; the `nojsonv2`, `nogreenteagc`, and
  `nosizespecializedmalloc` settings are opt-outs, not feature gates.

## 7.1 How version gates actually work

Four different things are often conflated:

1. **The `go` line is a hard minimum toolchain requirement.** A Go 1.26
   toolchain refuses to load a module that says `go 1.27.0`.
2. **The `go` line selects the language version.** Syntax and language features
   are gated by it: `range` over an integer requires `go 1.22`; `new(expr)`
   requires `go 1.26`; generic methods require `go 1.27`.
3. **The `go` line selects GODEBUG defaults for the main module.** It does not
   change a dependency's behavior based on the dependency's own line.
4. **The `go` line does not gate standard-library symbols.** The package API is
   selected by the toolchain that builds the code. `errors.AsType` (Go 1.26)
   compiles in a module declaring `go 1.25`; only the `stdversion` analysis
   reports it.

That last asymmetry is the main source of accidental minimum-version inflation.
`go vet` has shipped `stdversion` since Go 1.23, and Go 1.27's `go test` runs it
by default. It skips modules declaring a `go` line below 1.21, so an old line
removes the protection entirely.

A build constraint can raise the language version for one file without raising
the module minimum:

```go
//go:build go1.27

package recipe
```

The file is compiled only by Go 1.27+, and it may use 1.27 language features and
APIs. Older toolchains skip it. The exported API must remain identical on both
paths, and both paths must be tested. This is the clean way to offer a 1.26
minimum while using a 1.27-only optimization internally.

## 7.2 Release-by-release

### Go 1.21: the compatibility reset

The hinge release. The `go` line became a hard minimum, GODEBUG defaults became
keyed to it, toolchain switching arrived, and PGO went GA.

Language and library additions:

- `min`, `max`, and `clear` built-ins.
- `log/slog` and `testing/slogtest`.
- Standard `slices`, `maps`, and `cmp`, including `cmp.Ordered`.
- `sync.OnceFunc`, `OnceValue`, `OnceValues`.
- `context.WithoutCancel`, `AfterFunc`, `WithDeadlineCause`, `WithTimeoutCause`.
- `errors.ErrUnsupported`.
- A preview of per-iteration loop variables (default in 1.22).
- `panic(nil)` now produces `*runtime.PanicNilError`, so `recover()` is never
  nil.

For libraries: adopt `slog` as an injected dependency, not a global; use
`slices`/`maps`/`cmp` instead of reflection-based sorting; use `OnceValue` instead
of hand-rolled lazy initialization.

### Go 1.22: loop variables and routing

- Per-iteration loop variables by default (for modules declaring `go 1.22`+).
- `for i := range 10` and `for range n`.
- `math/rand/v2` (ChaCha8/PCG, `IntN`/`UintN`, generic `N`).
- Enhanced `net/http` routing: `"GET /posts/{id}"`, `"{path...}"`, `"{$}"`,
  `PathValue`, automatic 405 with `Allow`.
- `go/version` for comparing and parsing toolchain versions.
- `cmp.Or`.

For libraries: the loop-variable change removes a whole class of bugs, but it is
gated by the module's `go` line. A module still at `go 1.21` keeps the old
semantics. If you support older lines, keep `v := v` in closures.

### Go 1.23: iterators and unique values

- Range-over-func and the `iter` package (`iter.Seq`, `Seq2`, `Pull`).
- Iterator helpers in `slices` and `maps`: `All`, `Values`, `Backward`,
  `Collect`, `AppendSeq`, `Sorted`, `Chunk`, `Keys`, `Collect`, `Insert`.
- `unique.Make` for interning comparable values.
- `structs.HostLayout` for cgo-facing host-ABI structs.
- `os.CopyFS`.
- Timer and ticker overhaul: unbuffered channels, GC-able unstopped timers.
- `godebug` directive and opt-in telemetry.
- `sync.Map.Clear`.

For libraries: `iter.Seq` is the standard way to expose lazy sequences. It is
single-use; document that, cleanup inside the iterator, and choose an error
contract deliberately. `unique` is for bounded, repeated values such as labels
and MIME types; it retains values, so never use it for unbounded user input.

### Go 1.24: files, weak pointers, and better tests

- Generic type aliases are fully supported.
- `weak.Make` and `weak.Pointer`.
- `runtime.AddCleanup` (prefer it to `SetFinalizer`).
- `os.Root` for directory-limited filesystem access.
- `testing.B.Loop` for benchmarks.
- `T.Context`, `B.Context`, `T.Chdir`, `B.Chdir`.
- `testing/synctest` as an experiment.
- `log/slog.DiscardHandler`.
- `encoding/json`'s `omitzero` tag.
- `crypto/mlkem`, `crypto/hkdf`, `crypto/pbkdf2`, `crypto/sha3`,
  `crypto/rand.Text`.
- The `tool` directive for executable dependencies.
- `net/http.Server.Protocols` and `Transport.Protocols`.

For libraries: `os.Root` is the right default for extractors, plugin loaders,
and static servers that take untrusted paths. It rejects escapes, including
symlink escapes, but it is not a sandbox: bind mounts, `/proc`, device files,
and `GOOS=js` TOCTOU are outside its guarantees. `AddCleanup` is for resource
release, never correctness.

### Go 1.25: synctest, WaitGroup.Go, and container-aware GOMAXPROCS

- `testing/synctest` is GA: `synctest.Test` and `synctest.Wait` with a virtual
  clock.
- `sync.WaitGroup.Go`, plus the `waitgroup` vet check.
- `encoding/json/v2` as an experiment (with `jsontext`).
- Green Tea GC as an experiment.
- Container-aware `GOMAXPROCS` on Linux, updating periodically.
- `runtime/trace.FlightRecorder`.
- `go.mod` `ignore` directive.
- No automatic `toolchain` line when `go get` bumps `go`.
- `http.CrossOriginProtection`, `slog.GroupAttrs`, `T.Attr`/`B.Attr`/`F.Attr`.

For libraries: `synctest` is the best way to test timeouts, retries, and tickers.
`WaitGroup.Go` requires a function that does not panic; recover inside it if
panics are possible. Do not size pools from `runtime.NumCPU()`; use
`runtime.GOMAXPROCS(0)`, which now respects cgroup CPU limits.

### Go 1.26: new(expr), AsType, and modernized tooling

- `new(expr)` returns a pointer to an initialized copy; `new(nil)` is rejected.
- Self-referential generic constraints (`type Adder[A Adder[A]] interface{...}`).
- `go fix` rebuilt around modernizers and `//go:fix inline`.
- `errors.AsType`.
- `slog.NewMultiHandler`.
- `B.Loop` no longer inhibits inlining in the loop body.
- `T.ArtifactDir`, `B.ArtifactDir`, `F.ArtifactDir`.
- `testing/cryptotest.SetGlobalRandom`.
- `crypto/hpke` and `crypto/mlkem/mlkemtest`.
- Green Tea GC default; heap base randomization.
- `runtime/secret` and `simd/archsimd` as experiments.
- Crypto constructors stop accepting caller-provided randomness; use
  `testing/cryptotest` for deterministic tests.
- `ReverseProxy.Director` deprecated in favor of `Rewrite`.
- `url.Parse` rejects colons in the host.
- `signal.NotifyContext` cancels with a signal cause.
- `io.ReadAll` is about twice as fast; `fmt.Errorf` with no formatting allocates
  like `errors.New`.
- `reflect.Type.Fields`/`Methods`/`Ins`/`Outs` iterators.
- `HTTP2Config.StrictMaxConcurrentRequests`, `Transport.NewClientConn`.

For libraries: `errors.AsType` is the preferred typed extraction form;
`new(expr)` simplifies optional scalar fields; `go fix` is now a practical
migration tool, but review its output like any other code change.

### Go 1.27: generic methods, JSON v2, and post-quantum crypto

- Generic methods: a method may declare its own type parameters.
- Promoted-field keys in struct literals: `T{X: 1}` may name a promoted field.
  Dotted keys like `T{A.X: 1}` are still rejected.
- Generalized function type inference in assignments, conversions, and channel
  sends.
- `encoding/json/v2` and `encoding/json/jsontext` are stable; v1 is implemented
  on top of v2.
- `crypto/mldsa` (ML-DSA, FIPS 204) and `uuid` (RFC 9562).
- `simd` and `simd/archsimd` as experiments; `runtime/secret` still
  experimental.
- Goroutine-leak profile GA.
- Size-specialized allocation for small objects.
- `strings.CutLast`, `bytes.CutLast`, `net/url.URL.Clone`, `Values.Clone`.
- `testing/synctest.Sleep`.
- `http.Server.MaxHeaderValueCount` (default 500) and automatic `Response.Body`
  draining.
- `crypto/tls` ML-DSA signatures; ML-KEM-1024.
- `hash/maphash.Hasher`, `math/big.Int.Divide`, `go/types.Hasher`.
- Unicode 17.
- `go doc package@version` and `-ex`.
- `go test` runs `stdversion` by default.
- `go mod tidy` merges duplicate `require` blocks for modules at `go 1.27`+.
- `go fix` modernizers: `atomictypes`, `embedlit`, `slicesbackward`,
  `unsafefuncs`; `waitgroup` renamed to `waitgroupgo`.
- `asynctimerchan`, `gotypesalias`, and several TLS/x509 GODEBUGs removed.

For libraries: generic methods are for type-scoped conveniences, not interface
polymorphism. JSON v2 is a semantic change; do not switch a public wire format
silently. `uuid.NewV7` is the better default for time-ordered IDs. `mldsa` is
unavailable under FIPS module v1.0.0; use v1.26.0+ if you need it.

## 7.3 Master compatibility table

`Min Go` is the minimum a library should declare if it uses the feature: the
`go` line for language features, and the toolchain version for
standard-library symbols. The compiler enforces the language line; the toolchain
supplies standard-library symbols, and `stdversion` enforces the declaration.

| Feature | Introduced | Status in 1.27 | Min Go | Use when | Caveats |
|---|---|---|---|---|---|
| `min`/`max`/`clear` | 1.21 | stable | 1.21 | comparisons, resets | not reducers |
| per-iteration loop vars | 1.21 preview, 1.22 default | stable | 1.22 | closures | old semantics below 1.22 |
| `panic(nil)` → `PanicNilError` | 1.21 | stable | 1.21 | — | `panicnil` only pre-1.21 |
| `log/slog` | 1.21 | stable | 1.21 | structured logging | inject the logger |
| `testing/slogtest` | 1.21 (`Run` 1.22) | stable | 1.21/1.22 | handler tests | Info+ only |
| `slices`/`maps`/`cmp` | 1.21 | stable | 1.21 | generic operations | `slices.Sort` is unstable |
| `OnceFunc`/`OnceValue`/`OnceValues` | 1.21 | stable | 1.21 | lazy init | panics are cached |
| `context` helpers | 1.21 | stable | 1.21 | detach, cleanup, causes | `WithoutCancel` drops deadline |
| `errors.ErrUnsupported` | 1.21 | stable | 1.21 | unsupported operations | wrap, don't return bare |
| PGO | 1.20 preview, 1.21 GA | stable | 1.21 | hot binaries | main package only |
| `toolchain` directive | 1.21 | stable | 1.21 | pinning a toolchain | main module only |
| `range` over int | 1.22 | stable | 1.22 | counted loops | `n <= 0` runs zero times |
| `math/rand/v2` | 1.22 | stable | 1.22 | jitter, sampling | never for secrets |
| enhanced `ServeMux` | 1.22 | stable | 1.22 | method/wildcard routing | conflicts panic |
| `go/version` | 1.22 | stable | 1.22 | version parsing | toolchain syntax |
| range-over-func/`iter` | 1.23 | stable | 1.23 | lazy sequences | single-use |
| `slices`/`maps` iterators | 1.23 | stable | 1.23 | streaming | materialize for indexing |
| `unique` | 1.23 | stable | 1.23 | bounded interning | retains values |
| `structs.HostLayout` | 1.23 | stable | 1.23 | cgo ABI structs | marker only |
| unbuffered timers | 1.23 | stable, unconditional | 1.23 | timers/tickers | no `len`/`cap` polling |
| `os.CopyFS` | 1.23 | stable | 1.23 | copying an `fs.FS` | symlink behavior changed in 1.25 |
| generic type aliases | 1.23 exp, 1.24 | stable | 1.24 | API renames | not a new type |
| `weak` | 1.24 | stable | 1.24 | caches | `Value` may vanish |
| `os.Root` | 1.24 | stable | 1.24 | untrusted paths | not a sandbox |
| `runtime.AddCleanup` | 1.24 | stable | 1.24 | resource release | not guaranteed |
| `B.Loop` | 1.24 (fixed 1.26) | stable | 1.24 | benchmarks | exact loop condition |
| `T.Context`/`T.Chdir` | 1.24 | stable | 1.24 | test contexts/dirs | no parallel `Chdir` |
| `testing/synctest` | 1.24 exp, 1.25 GA | stable | 1.25 | time tests | no real network |
| `omitzero` | 1.24 | stable | 1.24 | optional structs | wire-format change |
| `mlkem`/`hkdf`/`pbkdf2`/`sha3` | 1.24 | stable | 1.24 | PQ KEM, KDFs, SHA-3 | prefer ML-KEM-768 |
| `crypto/rand.Text` | 1.24 | stable | 1.24 | tokens | length may grow |
| `tool` directive | 1.24 | stable | 1.24 | tool dependencies | enters the module graph |
| `Server.Protocols` | 1.24 | stable | 1.24 | HTTP/1, HTTP/2, h2c | no `Upgrade: h2c` |
| `WaitGroup.Go` | 1.25 | stable | 1.25 | goroutine groups | `f` must not panic |
| `encoding/json/v2` | 1.25 exp, 1.27 stable | stable | 1.27 | strict JSON | stricter defaults |
| `CrossOriginProtection` | 1.25 | stable | 1.25 | CSRF defense | browser requests only |
| `slog.GroupAttrs` | 1.25 | stable | 1.25 | handler attrs | `Attr` only |
| `trace.FlightRecorder` | 1.25 | stable | 1.25 | rare-event traces | ring-buffer sizing |
| cgroup `GOMAXPROCS` | 1.25 | default | 1.25 | containers | GODEBUG opt-outs |
| `go.mod` `ignore` | 1.25 | stable | 1.25 | excluding dirs | stays in module zips |
| `new(expr)` | 1.26 | stable | 1.26 | optional scalars | copies; no `nil` |
| self-referential constraints | 1.26 | stable | 1.26 toolchain | F-bounded APIs | not a language gate |
| `errors.AsType` | 1.26 | stable | 1.26 | typed extraction | `E` must be `error` |
| `slog.NewMultiHandler` | 1.26 | stable | 1.26 | fan-out logging | all handlers pay |
| `T.ArtifactDir` | 1.26 | stable | 1.26 | test artifacts | `-artifacts` |
| `cryptotest.SetGlobalRandom` | 1.26 | stable | 1.26 | deterministic crypto tests | serial only |
| `crypto/hpke` | 1.26 | stable | 1.26 | RFC 9180 | choose KEM/KDF/AEAD |
| `simd`/`simd/archsimd` | 1.26/1.27 | experimental | 1.26/1.27 | vector kernels | unstable API |
| `runtime/secret` | 1.26 | experimental | 1.26 | secret erasure | linux amd64/arm64 |
| Green Tea GC | 1.25 exp, 1.26 default | default | 1.25/1.26 | GC-heavy apps | `nogreenteagc` still works |
| goroutine-leak profile | 1.26 exp, 1.27 GA | stable | 1.26/1.27 | leak detection | reachability limits |
| generic methods | 1.27 | stable | 1.27 | type-scoped generics | no interfaces |
| promoted-field literal keys | 1.27 | stable | 1.27 | embedded construction | no dotted keys |
| generalized func inference | 1.27 | stable | 1.27 | generic values | ungated |
| `crypto/mldsa` | 1.27 | stable | 1.27 | PQ signatures | absent in FIPS v1.0.0 |
| `uuid` | 1.27 | stable | 1.27 | UUIDs | prefer `NewV7` |
| `CutLast`/`URL.Clone`/`synctest.Sleep` | 1.27 | stable | 1.27 | small tasks | — |
| `MaxHeaderValueCount`, body drain | 1.27 | stable | 1.27 | server hardening | auto-drain changes reuse |
| `hash/maphash.Hasher` | 1.27 | stable | 1.27 | hash tables | `Equal` must match `Hash` |
| `math/big.Int.Divide` | 1.27 | stable | 1.27 | Euclidean division | choose a rounding mode |
| `go test` stdversion | 1.27 | default | 1.21+ | catching too-new APIs | off below 1.21 |
| `go doc pkg@version`/`-ex` | 1.27 | stable | 1.27 | inspecting releases | downloads the module |
| `go mod tidy` require merge | 1.27 | stable | 1.27 | `go.mod` hygiene | only `go` >= 1.27 |

## 7.4 Features worth adopting, with code

### `min`, `max`, `clear` (1.21)

```go
lo := min(a, b)
hi := max(a, b, c)
clear(m)     // delete every map entry
clear(s)     // zero every element of a slice
```

Use them instead of local helpers or `math.Min`/`math.Max` (which are
float-only). `clear` is not a reducer; it does not shrink a slice's length.

### Loop variables and range-over-int (1.22)

For modules declaring `go 1.22` or later, each iteration gets a fresh variable:

```go
for _, v := range values {
    go func() { use(v) }() // safe in a go 1.22+ module
}
```

If you support `go 1.21` or earlier, keep `v := v`. This is one of the few
language changes that can silently change behavior based on a `go.mod` line.

Range-over-int is a cleaner counted loop:

```go
for i := range 10 { // 0..9
    // ...
}
```

`n <= 0` runs zero iterations, matching the three-clause loop.

### `new(expr)` (1.26)

```go
type Config struct {
    Timeout *time.Duration
}

cfg := Config{Timeout: new(30 * time.Second)}
```

`new` copies the expression's value and returns a pointer. `new(nil)` is
rejected. This replaces the `func ptr[T any](v T) *T { return &v }` helper for
optional scalar fields.

### `log/slog` (1.21)

```go
type Client struct {
    log *slog.Logger
}

func New(log *slog.Logger) *Client {
    if log == nil {
        log = slog.New(slog.DiscardHandler)
    }
    return &Client{log: log}
}
```

Accept a logger rather than using `slog.Default()`. Libraries should not call
`slog.SetDefault`. Use `With`, `WithGroup`, and `LogValuer` to keep attributes
structured and redact sensitive values. Test custom handlers with
`testing/slogtest`.

### `slices`, `maps`, `cmp` (1.21)

```go
slices.Sort(xs)
if slices.Contains(xs, target) { /* ... */ }
clone := maps.Clone(m)
if cmp.Compare(a, b) < 0 { /* ... */ }
```

These replace reflection-based sort/search and most `golang.org/x/exp` uses.
`slices.Sort` is not stable; use `slices.SortStableFunc` when equal elements
must retain order. `cmp.Compare` defines a total order for floats that places
NaN before other values.

### Errors: `Join`, `ErrUnsupported`, `AsType`

```go
if err := errors.Join(err1, err2); err != nil { /* ... */ }

if err := op(); err != nil {
    return fmt.Errorf("op: %w", errors.ErrUnsupported)
}

if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
    // ...
}
```

`errors.Join` (1.20) combines independent errors. `errors.ErrUnsupported`
(1.21) is the standard sentinel for unsupported operations; wrap it, do not
return it bare. `errors.AsType` (1.26) is the type-safe replacement for
`var target *T; errors.As(err, &target)`.

### Context and sync helpers

```go
ctx, cancel := context.WithTimeoutCause(parent, d, ErrSlow)
defer cancel()

// Detach from cancellation but keep values:
bg := context.WithoutCancel(ctx)

// Run cleanup when the context is done:
stop := context.AfterFunc(ctx, cleanup)
defer stop()

var wg sync.WaitGroup
wg.Go(func() { work() }) // Go 1.25; f must not panic
wg.Wait()
```

Use `context.WithCancelCause`/`Cause` (1.20) when the reason matters.
`WithoutCancel` is for post-request bookkeeping, not for extending a deadline.
`AfterFunc`'s `stop` does not wait for a running function.

### Iterators, `unique`, and `weak` (1.23/1.24)

```go
func (s Set[E]) All() iter.Seq[E] {
    return func(yield func(E) bool) {
        for v := range s {
            if !yield(v) {
                return
            }
        }
    }
}

id := unique.Make("application/json") // Handle[string]
cache := weak.Make(&entry)             // weak.Pointer[entry]
```

Use iterators for lazy or large sequences, `unique` for bounded repeated values,
and `weak` for caches where values may be collected. Do not use `unique` for
unbounded input, and do not rely on `weak` for correctness.

### Files and cleanup: `os.Root`, `AddCleanup` (1.24)

```go
root, err := os.OpenRoot(dir)
if err != nil {
    return err
}
defer root.Close()

f, err := root.Open(userPath) // rejects escapes from dir
```

`os.Root` is the default for untrusted paths. It rejects absolute symlinks and
paths that escape the root, but it does not stop bind mounts, `/proc`, device
files, or `GOOS=js` TOCTOU. For resource release, prefer
`runtime.AddCleanup(ptr, fn, arg)` to `SetFinalizer`; cleanups may run
concurrently and are not guaranteed.

### JSON v2 (1.25 experiment, 1.27 stable)

```go
import (
    "encoding/json"
    jsonv2 "encoding/json/v2"
)

// v1 behavior, implemented on v2:
out, err := json.Marshal(v)

// v2 strict behavior:
out, err = jsonv2.Marshal(v, jsonv2.DefaultOptionsV2())

// v1 semantics through the v2 API:
out, err = jsonv2.Marshal(v, json.DefaultOptionsV1())
```

v2 is stricter:

- Invalid UTF-8 in strings is an error.
- Duplicate object member names are an error.
- Nil slices and maps marshal as `[]` and `{}` by default.
- Field matching is case-sensitive by default.
- Map iteration order is not deterministic.
- Some structural type errors surface at run time instead of being ignored.

v1 preserves its historical behavior and error text may differ; it is
implemented on v2. `GOEXPERIMENT=nojsonv2` restores the old implementation
temporarily. Do not switch a library's public wire format in a minor release.
If you adopt v2, document the stricter semantics and offer
`encoding/json.DefaultOptionsV1()` for compatibility.

### Crypto and UUIDs (1.24–1.27)

- `crypto/mlkem` (1.24): ML-KEM-768/1024, FIPS 203.
- `crypto/hkdf`, `crypto/pbkdf2`, `crypto/sha3` (1.24).
- `crypto/rand.Text` (1.24): a base32 token with at least 128 bits of entropy.
- `crypto/hpke` (1.26): RFC 9180, including PQ hybrid KEMs.
- `crypto/mldsa` (1.27): ML-DSA-44/65/87, FIPS 204.
- `uuid` (1.27): `New`, `NewV4`, `NewV7`, `Parse`, `MustParse`.

Use `crypto/rand` and these packages instead of `golang.org/x/crypto` where the
standard library now covers the primitive. Do not use `math/rand` for secrets.
Crypto constructors no longer accept caller-provided randomness as of Go 1.26;
use `testing/cryptotest.SetGlobalRandom` in serial tests, not a production
`Rand` field.

### Testing additions (1.24–1.27)

```go
func BenchmarkParse(b *testing.B) {
    data := load()
    for b.Loop() {
        Parse(data)
    }
}

func TestRequest(t *testing.T) {
    ctx := t.Context() // canceled just before cleanup
    _ = ctx
}

func TestTimeout(t *testing.T) {
    synctest.Test(t, func(t *testing.T) {
        ctx, cancel := context.WithTimeout(t.Context(), time.Second)
        defer cancel()
        time.Sleep(time.Second)
        synctest.Wait()
        if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
            t.Fatal(context.Cause(ctx))
        }
    })
}
```

`B.Loop` manages the timer and keeps the loop body alive. `T.Context` is
canceled before cleanup; do not use it in cleanup functions to wait for
resources that shut down on `Done` (that is the intended use, but the cleanup
ordering matters). `synctest` gives deterministic time inside a bubble; do not
use real network or external processes.

`T.ArtifactDir` (1.26) returns a directory for test outputs under
`go test -artifacts`; otherwise it is a temporary directory removed after the
test.

### Tooling (1.21–1.27)

- **`go fix`** (rebuilt in 1.26) applies modernizers and `//go:fix inline`
  migrations. Run it on a branch and review the diff. It can rewrite `errors.As`
  to `errors.AsType`, three-clause loops to `range n`, and
  `Add`/`go`/`Done` to `WaitGroup.Go`.
- **`stdversion`** is run by `go vet` (1.23+) and by `go test` (1.27+). Keep it
  enabled; it is your only guard against using a standard-library symbol newer
  than your `go` line.
- **`go doc package@version`** (1.27) prints docs for a specific released
  version; `-ex` lists examples.
- **`go mod tidy`** merges duplicate `require` blocks for modules at `go 1.27`+.
- **`tool`** (1.24) records executable dependencies; **`ignore`** (1.25) excludes
  directories from package patterns.
- **PGO** is stable since 1.21: place `default.pgo` in the main package
  directory, or use `go build -pgo=auto`. Representative programs gained 2–7%
  in 1.21 and up to 2–14% in 1.22, depending on the workload.

## 7.5 Adoption policy

For a library, use this order:

1. **Implementation-only features are low risk.** `min`/`max`/`clear`, loop
   variables, `range` over ints, `new(expr)`, `slices`/`maps`/`cmp`, `slog`,
   `errors.AsType`, and `sync.OnceValue` do not change your exported API.
   Adopt them when they simplify the code, subject to your minimum Go version.
2. **API features are permanent.** Generic methods, generic aliases,
   self-referential constraints, promoted-field literal keys, iterators, and
   `encoding/json/v2` semantics are part of the contract. Treat them as API
   decisions, not implementation details.
3. **Testing features improve confidence.** `synctest`, `B.Loop`, `T.Context`,
   `T.Chdir`, `T.ArtifactDir`, `slogtest`, and `cryptotest` are low-risk and
   high-value.
4. **Experimental features are not for public APIs.** In Go 1.27, only `simd`,
   `simd/archsimd`, and `runtime/secret` require `GOEXPERIMENT` to enable. Do
   not make them required for the default build.
5. **Raise the `go` line only when the value is worth it.** The default for a
   new library in December 2026 is `go 1.26.0`; use `1.27.0` only for generic
   methods, JSON v2, UUIDs, ML-DSA, or another 1.27 feature.

## 7.6 Anti-patterns

- **Using a new standard-library symbol with an old `go` line.** It builds
  locally, then fails `stdversion` or breaks consumers on older toolchains.
- **Assuming the `go` line gates standard-library symbols.** It does not; the
  compiler only gates language features.
- **Polling `len(timer.C)` or `cap(timer.C)`.** Timer channels are unbuffered
  since 1.23 and unconditionally so in 1.27.
- **Setting removed GODEBUGs.** `asynctimerchan`, `gotypesalias`, and several
  TLS/x509 settings fail module loading in 1.27.
- **Putting `toolchain`/`godebug` in a library.** They are ignored by consumers.
- **Assuming `go mod init` writes N-1.** It did only in Go 1.26.0; the change was
  reverted in 1.26.1.
- **Designing an interface around a generic method.** It cannot implement one.
- **Using dotted struct-literal keys.** Only promoted bare names work in 1.27.
- **Switching a public wire format to JSON v2 defaults in a minor release.**
- **Interning unbounded user input with `unique`.**
- **Using `math/rand` for secrets.**
- **Calling `t.Chdir` in a parallel test, or `WaitGroup.Go` with a panicking
  function.**

## 7.7 Checklist

- [ ] The `go` line is the oldest version you test, and every used feature fits
      it.
- [ ] `stdversion` is enabled and clean on the minimum toolchain.
- [ ] Language features are used freely inside implementations; API-visible
      features are treated as permanent.
- [ ] `slog` is injected, not global; `errors.AsType` is preferred for typed
      extraction.
- [ ] Iterators are used for lazy data; slices remain for materialized results.
- [ ] `unique` is bounded; `weak` is not correctness-critical.
- [ ] `os.Root` is used for untrusted paths; `AddCleanup` is not relied on for
      correctness.
- [ ] JSON v2 is adopted only with a documented wire-format change and a v1
      compatibility path.
- [ ] `go fix` was run on a branch and the diff was reviewed.
- [ ] Experimental features are not required by the default build.
- [ ] The README states the minimum Go version and the supported releases.
