# 8. Testing and fuzzing

Tests are how a library keeps its promises. For a library, they do double duty:
they protect the implementation and they document the contract. This chapter
covers the testing tools a library author actually needs: table tests, subtests,
fuzzing, benchmarks, `synctest`, the race detector, coverage, golden files, and
CI.

## Rules at a glance

- Test the public API from an external `_test` package; keep white-box tests for
  internals.
- Prefer table tests with precise failure messages; do not add an assertion
  library.
- Compare full structures, not individual fields; use `cmp.Diff` for readable
  diffs.
- Use `t.Cleanup` for shared resources; it runs LIFO after the test and all
  subtests.
- Never use `time.Sleep` to synchronize; use channels or `testing/synctest`.
- Fuzz every parser and decoder; keep the minimized failures as regression
  seeds.
- Benchmark with `B.Loop`; report allocations; compare with `benchstat`.
- Run `-race` on one CI leg; it only finds races that execute.
- Treat coverage as a diagnostic, not a target.
- Gate integration tests with build tags or `testing.Short()`.
- Design for testability with injected time, randomness, filesystem, and HTTP
  dependencies; never add test-only public APIs.

## 8.1 Tests are the API contract

The official testing philosophy is minimal: `TestXxx` functions in `_test.go`,
table-driven cases, precise failure messages, and no assertion library. The FAQ
is explicit: "Go doesn't provide assertions"
([Go FAQ](https://go.dev/doc/faq#assertions)). The standard library has no
mocking framework, and idiomatic Go tests do not need one.

The most important structural choice is **external vs internal tests**:

- `package foo_test` uses only exported identifiers. It is a compile-time check
  that the public API is usable, and it fails when an export disappears.
- `package foo` can reach internals. Use it for implementation details, not for
  testing the public contract.

Most libraries should default to `foo_test` for the exported API and use a small
`export_test.go` bridge when an internal test needs access:

```go
// export_test.go
package foo

var ParseInternal = parse
```

`export_test.go` is compiled only for tests; it adds no public API to the
shipped package.

Examples are also tests. An example with a `// Output:` comment runs during
`go test` and is rendered on pkg.go.dev. An example without output compiles but
does not run; it can rot silently. See [Documentation](11-documentation.md).

## 8.2 Organization and lifecycle

- `TestXxx(t *testing.T)`, `BenchmarkXxx(b *testing.B)`, and
  `FuzzXxx(f *testing.F)` live in `_test.go` files.
- `TestMain(m *testing.M)` runs on the main goroutine, must call `m.Run`, and
  must call `os.Exit` with its result if it does not return. `flag.Parse` has not
  run before `TestMain`, so parse flags yourself if needed.
- `t.Helper()` points failures at the caller. Use it in helpers, not to build an
  assertion framework.
- `t.Cleanup(f)` is LIFO and runs after the test **and all its subtests**,
  including after `t.Fatal`. A parent `defer` runs before parallel subtests
  finish, so use `t.Cleanup` for shared resources.
- `t.TempDir()` returns a unique directory removed with the test. It honors
  `GOTMPDIR`.
- `t.Setenv(k, v)` restores the environment via cleanup, but panics if the test
  or an ancestor called `t.Parallel`.
- `t.Chdir(dir)` (Go 1.24) changes and restores the working directory; it has the
  same parallel restriction and sets `PWD` on Unix.
- `t.Context()` (Go 1.24) is canceled just before cleanup. Subtest contexts are
  independent of the parent's; treat `t.Context` as test-scoped.
- `t.Deadline()` reports the binary-wide deadline from `-timeout`.
- `t.ArtifactDir()` (Go 1.26) returns a per-test artifact directory under
  `go test -artifacts`; otherwise it is a temporary directory removed after the
  test.
- `t.Log` prints only on failure or `-v`; logging after the test returns is an
  error.
- `t.Error` logs and marks failure but continues. `t.Fatal` logs and calls
  `runtime.Goexit`, stopping the current goroutine. Prefer `t.Error`; reserve
  `t.Fatal` for setup failures.

`t.FailNow` must run on the test goroutine. Do not call `t.Fatal` from a
goroutine you started; send the error back to the test goroutine and fail there.

## 8.3 Table tests and subtests

Table tests keep the shared logic in one place and the case data visible:

```go
func TestParse(t *testing.T) {
    t.Parallel()
    for _, tt := range []struct {
        name string
        in   string
        want string
    }{
        {"empty", "", ""},
        {"nested", "a/b", "b"},
    } {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            if got := Parse(tt.in); got != tt.want {
                t.Errorf("Parse(%q) = %q, want %q", tt.in, got, tt.want)
            }
        })
    }
}
```

Rules:

- `t.Run` runs the subtest in a new goroutine and blocks until it returns or
  calls `t.Parallel`.
- A `t.Fatal` in a subtest ends only that subtest; the parent and later subtests
  continue.
- Per-iteration loop variables apply to modules declaring `go 1.22` or later. In
  older modules, add `tt := tt` before `t.Run`.
- Parallel subtests run only with other parallel tests, at most `-parallel`. A
  parent does not return from `t.Run` until its parallel subtests finish.
- Give each parallel subtest its own input copy and buffers. Shared slices, maps,
  and table entries race.
- Names are sanitized (spaces become `_`), and `/` creates a hierarchy that
  `-run` can select.
- Subtests run in source order unless parallel. Map-based tables randomize order.
- `-shuffle=on` shuffles top-level tests and prints the seed. It is not
  cacheable; use it to expose order dependence.

Compare full structures, not individual fields, and use `cmp.Diff` for readable
output. Avoid `reflect.DeepEqual` on structs with unexported fields. Test error
identity with `errors.Is`/`As`, not error strings.

## 8.4 Fuzzing

Native fuzzing (Go 1.18) is the right tool for parsers, decoders, and any code
that accepts untrusted bytes.

```go
func FuzzParse(f *testing.F) {
    f.Add("")
    f.Add("<html></html>")
    f.Add(`{"@type":"Recipe"}`)

    f.Fuzz(func(t *testing.T, html []byte) {
        r, err := Parse(html)
        if err != nil {
            return
        }
        if r == nil {
            t.Fatal("nil recipe with nil error")
        }
    })
}
```

Rules:

- `func FuzzXxx(f *testing.F)` lives in `_test.go` and has exactly one
  `f.Fuzz` target taking `*testing.T` plus values.
- Allowed argument types: `[]byte`, `string`, `bool`, `byte`, `rune`,
  `float32/64`, and all integer types. No structs, maps, pointers, or other
  slices.
- Seed with `f.Add(...)` and/or `testdata/fuzz/FuzzXxx/` files. Types must match
  exactly and in order. `f.Add` is a no-op after `f.Fuzz`.
- Plain `go test` runs the seed corpus as subtests. That is why seeds belong in
  CI.
- `go test -fuzz=FuzzXxx` runs one target in one package. Other tests run first
  unless `-run=^$`.
- `-fuzztime` defaults to forever; set a bound in CI. `-fuzzminimizetime`
  defaults to 60s. `-parallel` controls simultaneous subprocesses; `-cpu` has no
  effect while fuzzing.
- On failure, the engine minimizes and writes
  `testdata/fuzz/FuzzXxx/<hash>`. Rerun with `go test -run=FuzzXxx/<hash>`, fix,
  and commit the file as a regression seed. Never delete it.
- The fuzz target must be fast and deterministic: no I/O, sleeps, external
  services, global mutable state, or retained/mutated inputs. One execution is
  killed after one second.
- Use `t.Skip` for inputs that are invalid by contract and `t.Fatalf` for
  violations. Do not call `*F` methods other than `F.Failed`/`F.Name` inside the
  target.
- Coverage-guided fuzzing is currently supported on amd64 and arm64. Other
  platforms run unguided.
- Generated corpus lives in `$GOCACHE/fuzz`; `go clean -fuzzcache` removes it but
  not `testdata`.

For continuous fuzzing, OSS-Fuzz supports native Go fuzzers. It uses only
`F.Fuzz` (it ignores `F.Add`) and expects an external seed corpus.

## 8.5 Benchmarks

Use `B.Loop` for new benchmarks (Go 1.24+):

```go
func BenchmarkParse(b *testing.B) {
    data := loadFixture(b)
    b.SetBytes(int64(len(data)))
    b.ReportAllocs()

    for b.Loop() {
        if _, err := Parse(data); err != nil {
            b.Fatal(err)
        }
    }
}
```

`B.Loop` resets the timer and allocation counters on the first call, stops them
when it returns false, and calls the benchmark function once per `-count`.
Setup before the loop and cleanup after it are excluded. Arguments, results, and
assigned variables inside the loop are kept alive, preventing dead-code
elimination. The condition must be written exactly as `for b.Loop()`.

Do not mix `B.Loop` and a `for i := 0; i < b.N; i++` loop in the same benchmark.
`b.N`-style benchmarks re-run the function with a growing `N`; use them only for
legacy code or `B.RunParallel`. `b.ResetTimer()` resets the timer after setup in
`b.N` style.

Useful benchmark methods:

- `b.ReportAllocs()` reports `B/op` and `allocs/op`; `-benchmem` does it for all
  benchmarks.
- `b.SetBytes(n)` adds throughput in MB/s.
- `b.ReportMetric(n, "unit/op")` adds or overrides a metric. Empty or spaced
  units panic; `ns/op=0` suppresses the default.
- `b.Run(name, f)` creates sub-benchmarks. A benchmark that calls `b.Run` is not
  measured itself.
- `b.RunParallel(body)` creates `GOMAXPROCS` goroutines times
  `SetParallelism`; it reports wall time. Do not use timer methods or `b.Run` in
  the body. There is no `B.Loop` form for parallel throughput.
- `b.Context()` (Go 1.24) is canceled before cleanup; `b.TempDir()` mirrors
  `t.TempDir`.
- `b.StopTimer()`/`b.StartTimer()` exclude per-iteration setup from the
  measurement.

Pitfalls: setup inside the loop is measured and inflates `B/op`; a discarded
result lets the compiler eliminate the work; `b.N` inside `B.Loop` is meaningless
before the loop ends.

Compare runs with `benchstat`:

```sh
go test -run='^$' -bench=. -count=10 > old.txt
# change code
go test -run='^$' -bench=. -count=10 > new.txt
benchstat old.txt new.txt
```

Interleave the runs, keep `-count` fixed, and do not rerun until the result looks
significant.

## 8.6 `testing/synctest`

`testing/synctest` (GA in Go 1.25) runs a test in a bubble with a virtual clock:

```go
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

- The fake clock starts at midnight UTC 2000-01-01.
- Time advances only when every goroutine in the bubble is durably blocked.
- `synctest.Wait()` blocks until every other bubble goroutine is durably blocked.
- `synctest.Sleep(d)` (Go 1.27) is `time.Sleep(d)` plus `synctest.Wait()`.
- If all goroutines are durably blocked and no timer can fire, the test panics
  rather than hanging.

Durably blocking includes channel send/receive on bubble channels, a `select`
over them, `sync.Cond.Wait`, `sync.WaitGroup.Wait` when `Add` was called in the
bubble, and `time.Sleep`. Mutexes, network I/O, and syscalls are not durably
blocking because an outside event could unblock them.

Keep tests self-contained: no goroutines started outside the bubble, no real
network, no external processes, no leaked background work. `T.Run`,
`T.Parallel`, and `T.Deadline` must not be called inside the bubble.

For HTTP, `httptest.NewTestServer(t, handler)` (Go 1.27) uses an in-memory
network, needs no port, registers cleanup shutdown, and works with `synctest`.
`httptest.NewServer` still uses a real loopback listener.

## 8.7 Race detector

`go test -race` instruments memory accesses and reports unsynchronized
read/write pairs with stacks. It detects a race only when the racy code runs, so
coverage matters and a clean run is not proof.

- Cost: typically 2–20× CPU and 5–10× memory.
- Requires cgo and a C compiler off Darwin.
- Supported platforms include linux/amd64, arm64, ppc64le, s390x, loong64;
  freebsd/amd64; netbsd/amd64; darwin/amd64 and arm64; windows/amd64.
- `-race` defines the `race` build tag; `//go:build !race` can exclude known
  problematic tests, sparingly.
- `GORACE` options include `log_path`, `exitcode` (66), `halt_on_error`,
  `history_size`, and `atexit_sleep_ms`. CI often sets `halt_on_error=1`.
- `-race` changes the default coverage mode to `atomic`.

Run race tests on one CI leg, not every OS/architecture combination.

## 8.8 Coverage

Coverage is statement execution, not quality:

```sh
go test -coverprofile=cover.out ./...
go tool cover -func=cover.out
go tool cover -html=cover.out
```

- Modes: `set` (ran?), `count` (how often), `atomic` (accurate under
  concurrency). The default is `set`; `-race` implies `atomic`.
- `-coverpkg=p1,p2` instruments additional packages, for example
  `go test -coverpkg=./... ./...` to see how much of internal packages the public
  API exercises. It increases cost.
- Examples and fuzz seeds count: they run in the test binary.
- Integration coverage: `go build -cover`, run with `GOCOVERDIR=dir`, then
  `go tool covdata percent`, `textfmt`, `merge`, or `func`. Data is written at
  normal exit and lost on panic.
- Coverage rewrites source before compilation, so failure line numbers can be
  wrong with `-cover`.

No official coverage target exists. Chasing 100% rewards assertion-free tests.
Track a floor and a trend, and use coverage to find unexercised branches and
error paths.

## 8.9 Golden tests

`testdata` is ignored by the go tool, and test binaries run from the package
source directory, so `os.ReadFile("testdata/foo.golden")` is stable.

- Read-only caveat: tests may run from a read-only, checksum-verified module
  cache. Do not write there except when explicitly requested; the fuzzer is the
  documented exception.
- `-update` is a convention: a package-level `flag.Bool("update", false, ...)`
  regenerates goldens. A human reviews the diff; CI never enables it.
- `cmp.Diff(want, got)` is the Go-team-recommended diff tool (`google/go-cmp`,
  not stdlib). Print it with a direction key and a leading newline.
- Normalize paths with `filepath.ToSlash`, strip absolute work/temp directories,
  convert `\r\n` to `\n`, and avoid timestamps, map order, and pointer addresses.
  Windows error strings and file modes differ; assert with `errors.Is` and mode
  bits.
- Large goldens belong in `testdata`, generated with `-update` and reviewed as
  diffs. Prefer semantic comparisons when the format is not stable.
- Editing a golden invalidates the test cache.

## 8.10 Test doubles and fakes

Prefer real, in-memory standard-library implementations over hand-rolled mocks:

- `httptest.NewRecorder` for handler units; `httptest.NewServer` for loopback;
  `httptest.NewTestServer` (Go 1.27) for in-memory HTTP.
- `fstest.MapFS` and `fstest.TestFS` for `fs.FS`.
- `iotest` and `iotest.TestReader` for `io.Reader`.
- `testing/slogtest` for `slog.Handler` implementations.
- `testing/cryptotest.SetGlobalRandom` (Go 1.26) for deterministic crypto
  randomness. It is process-wide, not parallel-safe, and outputs are not
  promised stable.
- `net.Pipe()` for a synchronous in-memory `net.Conn`.

Interfaces belong on the consumer side. A producer should not export an
interface "for mocking"; consumers can define the narrow interface they need.
For time, use `synctest` when code calls `time` directly; otherwise inject a
small clock (`Now`, `After`, `NewTimer`) or a `now func() time.Time`.

Fake nondeterminism and process boundaries (time, randomness, network, files).
Use real implementations for pure functions and in-memory standard-library types.

## 8.11 Integration tests

- Build tags are the official mechanism:

  ```go
  //go:build integration

  package foo_test
  ```

  Run with `go test -tags=integration ./...`. `go vet ./...` without the tag
  does not see those files.

- `testing.Short()` plus `-short` is the official switch. The pattern is
  `if testing.Short() { t.Skip("integration test") }`.
- Env-gated tests for external services (`TEST_DATABASE_URL`, skip if empty) are
  convention. The test cache tracks `os.Getenv` reads, so changes invalidate
  results.
- Nested modules keep heavy fixtures and dependencies out of the library module.
  A subdirectory with its own `go.mod` is excluded from the parent zip and
  `./...`.
- Bind `127.0.0.1:0` and read the address, or use `httptest`; prefer
  `NewTestServer` for HTTP.
- `-timeout` is per binary (default 10m) and panics with a goroutine dump. Set an
  explicit CI timeout; use `t.Deadline` or contexts for finer bounds.
- `t.Cleanup` closes servers, containers, and temp resources.
- `-failfast` stops starting new tests only in that binary.

## 8.12 Flakiness

- **Time:** never `time.Sleep` to wait for a goroutine; use channels or
  `synctest.Wait`/`synctest.Sleep`.
- **Randomness:** use an explicitly seeded `math/rand/v2`; log the seed on
  failure; do not assert behavior from the global source.
- **Concurrency:** synchronize with channels or `sync`; run `-race`; never call
  `t.Log` from a goroutine that may outlive the test.
- **Ordering:** package-level mutable state, `init` registration, and map order
  are the usual causes; `-shuffle=on` and `-count=2` expose them.
- **Network/filesystem:** use port 0 or in-memory transports; macOS and Windows
  filesystems may be case-insensitive; use `t.TempDir`, never fixed temp names;
  avoid exact OS error strings.
- **Parallel interactions:** `t.Setenv`, `t.Chdir`, and
  `cryptotest.SetGlobalRandom` panic with parallel ancestors by design.
- **`os.Exit`:** inside a test it kills the binary, skips tests and cleanups, and
  can lose coverage/profile data. `t.FailNow` uses `runtime.Goexit`, so defers
  run. In `TestMain`, tear down before `os.Exit(m.Run())`.

## 8.13 Testable API design

- Accept interfaces, return concrete types. A consumer defines the narrow
  interface it needs.
- Inject the four nondeterminism sources: clock (`now func() time.Time` or a
  `Clock`), randomness (`*rand.Rand`/`io.Reader`), filesystem (`fs.FS`), and
  network (`*http.Client`/dialer). Keep production defaults (`time.Now`,
  `crypto/rand`, `os.DirFS`, `http.DefaultClient`).
- Put `context.Context` first on request-scoped methods, never in a struct.
- Prefer synchronous APIs; callers add goroutines when they need them.
- Avoid global mutable state: registries, default clients, and caches make
  parallel tests order-dependent. Make defaults replaceable through options.
- Avoid test-only APIs (`SetFooForTest`, `ResetForTest`). Use `export_test.go`
  and real seams.
- Use `io.Reader`/`io.Writer` and `fs.FS` instead of `[]byte`/paths where
  streaming or injection matters.
- Add compile-time assertions such as `var _ io.Reader = (*Decoder)(nil)`.

## 8.14 `go test` flags worth knowing

| Flag | Default | Effect |
|---|---|---|
| `-run regexp` | none | Unanchored, slash-split selector; `^$` skips tests |
| `-skip regexp` | none | Inverse selector (Go 1.20+) |
| `-bench regexp` | none | Run benchmarks; `-bench .` for all |
| `-benchtime t` | `1s` | Duration or `Nx` iterations |
| `-benchmem` | off | Report `B/op` and `allocs/op` |
| `-count n` | `1` | Repeat runs; `-count=1` disables the cache |
| `-cpu 1,2,4` | `GOMAXPROCS` | Rerun per value; not for `-fuzz` |
| `-parallel n` | `GOMAXPROCS` | Max parallel tests or fuzz subprocesses |
| `-shuffle off,on,N` | `off` | Shuffle top-level tests; prints the seed |
| `-short` | off | Sets `testing.Short()` |
| `-timeout d` | `10m` | Per binary; `0` disables; panics with dump |
| `-json` | off | Events for `test2json` |
| `-cover` | off | Statement coverage summary |
| `-covermode` | `set` (`atomic` with `-race`) | `set`, `count`, or `atomic` |
| `-coverprofile file` | none | Write a profile; sets `-cover` |
| `-coverpkg p1,p2` | tested package | Instrument extra packages |
| `-fuzz regexp` | none | Fuzz one target |
| `-fuzztime t` | forever | Bound it in CI |
| `-race` | off | Race detector; implies atomic coverage |
| `-failfast` | off | Stop starting new tests after a failure |

## 8.15 CI

Official checks: `go test ./...`, `-race`, `-coverprofile` with `go tool cover`,
`go build -cover` + `GOCOVERDIR` + `covdata`, `-shuffle`, `-count`, `-failfast`,
`-json`/`test2json`, `-timeout`, and the `go vet` subset inside `go test`.

A practical library CI:

- Test the oldest Go version allowed by the `go` line and the newest supported
  release. A `go 1.27.0` module cannot be built by Go 1.26.
- Run `go test ./...` on Linux, macOS, and Windows.
- Run `go test -race -shuffle=on ./...` on one Linux leg.
- Run a short fuzz job per parser, scheduled or on a longer cadence.
- Run `govulncheck ./...` on every push.
- Run `staticcheck`/`golangci-lint` with pinned versions.
- Run `gorelease -base=latest` on the release PR.

Community tools such as `gotestsum` are fine, but pin them. The official
mechanisms are the ones in `go help testflag` and the `testing` package docs.

## 8.16 Checklist

- [ ] Exported API tests live in an external `_test` package.
- [ ] Table tests have useful failure messages with input, got, and want.
- [ ] Subtests use `t.Run`; parallel tests use `t.Parallel` correctly.
- [ ] Helpers call `t.Helper`; cleanup uses `t.Cleanup`; temp files use
      `t.TempDir`.
- [ ] Environment mutation uses `t.Setenv`; directory changes use `t.Chdir`;
      contexts come from `t.Context`.
- [ ] Fuzz targets cover every untrusted-input parser; seeds are committed;
      crashes become regression tests.
- [ ] Benchmarks use `B.Loop`, report allocations, and are compared with
      `benchstat`.
- [ ] Examples have `// Output:` and are run by `go test`.
- [ ] Golden files live in `testdata` and have an `-update` path.
- [ ] Race detector runs in CI; `synctest` covers time-dependent concurrency.
- [ ] Integration tests are behind build tags or `testing.Short()`.
- [ ] Coverage is tracked but not treated as the goal.
- [ ] `go test -shuffle=on -count=2` has been run to catch order dependence.
