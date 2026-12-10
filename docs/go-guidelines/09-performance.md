# 9. Performance

Performance is a feature of a library only when it is measured against a real
workload. Otherwise it is folklore that hardens the API and makes the code
harder to maintain. This chapter is about the performance work a library author
should do: benchmark the public API, find the real cost, design ownership rules
that let callers avoid copies, and leave process-wide tuning to the application.

## Rules at a glance

- Write the performance goal before profiling: a number, a workload, and a
  budget.
- Benchmark the exported API, not a private helper.
- Use `B.Loop` (Go 1.24+); do not mix it with `b.N`.
- Use `-count=10` or more and compare with `benchstat`; one run is not a
  measurement.
- Never benchmark under `-race`, with `gctrace` on, or on a noisy shared runner.
- Profile before optimizing: CPU for busy-slow, heap/allocs for memory,
  block/mutex for idle CPUs, trace for latency spikes.
- Treat `GOGC`, `GOMEMLIMIT`, `GOMAXPROCS`, and `runtime.GC` as application
  policy. Libraries must not set them.
- Design for ownership: do not retain caller buffers, document aliasing, provide
  `Reset`, and accept `dst []byte` for append-style APIs.
- Do not promise nanoseconds, allocations, inlining, or "zero alloc" in the
  public contract.
- Date every number and tie it to a benchmark and a Go version.

## 9.1 Decide, measure, change one thing

Optimization starts with a question and a goal:

> `AppendEncode` on a 1 KiB payload: ≤800 ns/op and ≤1 alloc/op on linux/amd64,
> Go 1.27.

Without a goal, you cannot tell whether a change is an improvement, a regression,
or noise. The official diagnostics guide frames profilers as tools that answer a
specific question, and notes that they interfere with each other
([Diagnostics](https://go.dev/doc/diagnostics)).

A workable protocol:

1. Write the goal as a number plus a workload.
2. Capture a baseline with `-count=10` or `20`.
3. Change one thing.
4. Re-run interleaved (`old`, `new`, `old`, `new`) so thermal drift is not
   mistaken for a regression.
5. Report effect size, p-value, and sample count with `benchstat`.
6. Keep the benchmark that proves the goal.

Benchstat's own cautions matter:

- A 5% significance level means roughly 5 of 100 benchmarks look significant by
  chance.
- "Statistically significant" is not "large".
- Re-running until `p < 0.05` is multiple testing.
- Do not compare different machines or Go versions in one table.

**When not to optimize:** code on init, failure, or shutdown paths; code whose
speedup is invisible in the caller's profile; changes that make the API easier to
misuse; and gains below the noise floor. A library's performance is a
distribution over unknown callers. Optimizing 2% of one caller's profile is
invisible; changing allocation or ownership behavior is visible everywhere.

## 9.2 Benchmarking

`B.Loop` is the supported form for new benchmarks:

```go
func BenchmarkEncode(b *testing.B) {
    in := loadCorpus(b)          // setup: excluded by B.Loop
    dst := make([]byte, 0, 4096) // reusable buffer
    b.ReportAllocs()
    b.SetBytes(int64(len(in)))   // also report MB/s

    for b.Loop() {
        dst = dst[:0] // keep capacity between iterations
        dst = AppendEncode(dst, in)
    }
    runtime.KeepAlive(dst)
}
```

`B.Loop` resets the timer and allocation counters on the first call, stops them
when it returns false, and runs the benchmark function once per `-count`. Setup
before the loop and cleanup after it are excluded. Arguments, results, and
variables assigned inside the loop are kept alive, preventing the compiler from
eliminating the body. The condition must be written exactly as `for b.Loop()`.

Do not mix `B.Loop` with a `for i := 0; i < b.N; i++` loop. `b.N`-style
benchmarks re-run the function with a growing `N`; use them for legacy code or
`B.RunParallel`. An inlinable pure function under `b.N` can be eliminated
entirely; a package-level sink used to prevent that changes the code being
measured. `B.Loop` avoids the problem by keeping the body alive.

Useful methods:

- `b.ReportAllocs()` reports `B/op` and `allocs/op`; `-benchmem` does it for all
  benchmarks.
- `b.SetBytes(n)` adds throughput in MB/s.
- `b.ReportMetric(n, "unit/op")` adds or overrides a metric. Empty or spaced
  units panic; `ns/op=0` suppresses the default.
- `b.Run(name, f)` creates sub-benchmarks. A benchmark that calls `b.Run` is not
  measured itself.
- `b.RunParallel(body)` creates `GOMAXPROCS` goroutines times
  `SetParallelism`; it reports wall time. Use `pb.Next()` and per-goroutine
  buffers. Do not use timer methods or `b.Run` in the body. There is no
  `B.Loop` form for parallel throughput.
- `b.Context()` (Go 1.24) is canceled before cleanup; `b.TempDir()` mirrors
  `t.TempDir`.
- `b.StopTimer()`/`b.StartTimer()` exclude per-iteration setup, but only at
  coarse granularity; do not wrap nanosecond regions.
- `b.Elapsed()` (Go 1.20) returns the elapsed time for custom rate metrics.

`testing.AllocsPerRun(n, f)` measures allocations for a function and sets
`GOMAXPROCS=1`. Use it for allocation budgets; run it without `-race` and allow a
small tolerance.

Benchmark hygiene:

```sh
go test -run='^$' -bench=. -benchmem -count=10 > old.txt
# change one thing
go test -run='^$' -bench=. -benchmem -count=10 > new.txt
benchstat old.txt new.txt
```

- Hoist setup out of the measured loop.
- Use `-benchtime=100x` for operations that take milliseconds.
- Use `-cpu=1,2,4` to see scaling; `B.RunParallel` for throughput.
- Keep `GOGC`/`GOMEMLIMIT` fixed across comparisons.
- Run benchmarks in separate processes when isolation matters; benchmarks in one
  process share caches and GC state.

## 9.3 Profiling

Choose the profile based on the question:

| Question | Profile | How |
|---|---|---|
| Where is CPU time going? | `cpu` | `-cpuprofile`, `/debug/pprof/profile` |
| What is live in memory? | `heap` (`inuse_space`) | `pprof.Lookup("heap")`, `/debug/pprof/heap` |
| What allocated the most over time? | `allocs` (`alloc_space`) | `-memprofile`, `/debug/pprof/allocs` |
| Why are goroutines blocked? | `block` | `-blockprofile` |
| Where is lock contention? | `mutex` | `-mutexprofile` |
| What are the goroutines doing? | `goroutine` | `/debug/pprof/goroutine?debug=2` |
| Are goroutines permanently stuck? | `goroutineleak` | `/debug/pprof/goroutineleak` (Go 1.27 GA) |
| Why is latency spiky? | trace | `runtime/trace`, `go test -trace` |
| What happened just before a rare event? | flight recorder | `trace.NewFlightRecorder` (Go 1.25) |

`import _ "net/http/pprof"` registers `/debug/pprof/` on the default mux. Inspect
captures with `go tool pprof -http=:0` (flame graph is the default UI) and
`go tool trace`.

```go
f, err := os.Create("cpu.pprof")
if err != nil {
    return err
}
defer f.Close()

if err := pprof.StartCPUProfile(f); err != nil {
    return err
}
defer pprof.StopCPUProfile()
```

Or from a benchmark, without code changes:

```sh
go test -run='^$' -bench=BenchmarkEncode -benchtime=2s \
    -cpuprofile=cpu.out -memprofile=mem.out -blockprofile=block.out
go tool pprof -http=:0 cpu.out
```

**Heap profiles lag.** Statistics are applied at GC, so run two or three GCs
before a snapshot after an activity. A heap profile is as of the last GC:

```go
runtime.GC()
runtime.GC()
f, _ := os.Create("heap.pprof")
defer f.Close()
_ = pprof.Lookup("heap").WriteTo(f, 0) // 0 = gzip protobuf, 1 = text
```

`pprof.Do` labels work for CPU and goroutine profiles only:

```go
pprof.Do(ctx, pprof.Labels("route", route, "tenant", tenant), func(ctx context.Context) {
    // work
})
```

`runtime/trace` records scheduler, syscall, GC, and heap events. Use it for
latency and utilization, not hotspots. The Go 1.25 flight recorder keeps a ring
buffer whose last seconds can be written on a trigger; `MinAge` and `MaxBytes`
are hints, and `MaxBytes` wins.

`GODEBUG=gctrace=1` prints one line per GC; the format is subject to change.
`GODEBUG=inittrace=1` prints per-package init time and allocations, which is the
cheapest way to find an expensive library `init`.

Start with CPU for "busy and slow", heap/allocs for memory or GC, block/mutex for
"CPUs idle but throughput flat", and trace for latency spikes without a CPU
hotspot.

## 9.4 GC and memory limits are application policy

`GOGC` picks a point on the CPU/memory trade-off. Doubling `GOGC` roughly doubles
heap overhead and halves GC CPU. `GOMEMLIMIT` (Go 1.19) adds a soft limit over
`Sys - HeapReleased`, respected even when `GOGC=off`, with a GC CPU limiter that
lets memory exceed the limit rather than thrash. The GC guide says the limit is
soft and the runtime makes no guarantees; `runtime/debug` says the setting is
"always respected." Treat the guide as behavioral truth.

**Library rules:**

- Never call `debug.SetGCPercent`, `debug.SetMemoryLimit`, `runtime.GC`, or
  `debug.FreeOSMemory` outside tests and examples. They are process-global.
- Do not poll `runtime.ReadMemStats`; it stops the world. Use `runtime/metrics`
  for observability.
- Bound caches and document the bound.
- Do not set `GOMAXPROCS`; the application owns it.

Useful metrics include `/gc/heap/goal:bytes`, `/gc/heap/live:bytes`,
`/cpu/classes/gc/total:cpu-seconds`, `/sched/gomaxprocs:threads`,
`/sched/pauses/total/gc:seconds`, and `/gc/limiter/last-enabled:gc-cycle`.

**Green Tea GC** is default since Go 1.26 after an experimental release in 1.25.
It improves marking and scanning of small objects, with reported 10–40%
reductions in GC overhead for GC-heavy programs. `nogreenteagc` is still accepted
in Go 1.27.4, but the opt-out is expected to disappear.

**Lifetime primitives:**

- `runtime.AddCleanup` (Go 1.24) replaces `SetFinalizer` for resource release. It
  supports multiple cleanups per object, interior pointers, and cycles, and does
  not delay freeing. It runs concurrently and is **not guaranteed to run**. Use
  it for cleanup, never for correctness.
- `weak` (Go 1.24) does not keep an object alive; `Value()` may return nil at any
  time. Tiny objects may never become nil due to batching.
- `unique` (Go 1.23) interns comparable values into O(1) handles, but a handle
  holds `*T`, so interned values stay alive while any handle exists. Never intern
  unbounded input.
- `runtime.Pinner` (Go 1.21) is for cgo pointer passing only.

## 9.5 Allocations and escape analysis

Heap allocation happens when the compiler cannot prove a value stays in its
frame. The compiler wiki lists common inhibitors: assignment through indirection,
function calls, package boundaries, slice literals, and sub-slicing/indexing.

Use `-gcflags=-m` to see decisions, and `-m=2` for inlining costs against the
80-node budget:

```sh
go build -gcflags='-m' ./...
go build -gcflags='-m=2' ./...
```

Typical output:

- `&point{...} escapes to heap` — returned pointer.
- `x escapes to heap` — boxed into `any`.
- `moved to heap: n` — closure capture.
- `[]int{...} escapes to heap` — returned literal.
- `append escapes to heap` — returned append result.

| Cause | Fix |
|---|---|
| Returning `&T{}` | Return by value if small, or accept an out-parameter |
| `var a any = v` | Generics or typed callbacks on hot paths |
| Closure capture | Copy into a struct or pass arguments |
| `fmt.Sprintf`/`Errorf` | `strconv`, `strings.Builder`, pre-sized buffers |
| `defer` in a loop | Hoist the defer |
| Repeated `append`/map insert | `slices.Grow`, `make(map, n)`; growth is amortized but unspecified |
| `[]byte`↔`string` per op | Design for `[]byte`, or `unsafe.String` over stable memory |

Generics avoid `any` boxing, but the compiler may share instantiations by GC
shape rather than per type. Measure; do not assume a generic path is free.

`defer` has been almost free since Go 1.14; optimize the allocation, not the
keyword.

`Reset` contracts differ. `bytes.Buffer.Reset` documents that it retains the
underlying storage; `strings.Builder.Reset` only says it resets the builder, and
the implementation drops the buffer. If a caller reuses a `strings.Builder`
after `Reset`, it may allocate again. Document which behavior your type provides.

`sync.Pool` amortizes allocation across independent clients. Items may be
dropped at any GC, a Pool must not be copied, and a free list inside a
short-lived object is a bad use. Never use it as API state or an unbounded
cache.

`unsafe.String`/`unsafe.Slice` (Go 1.20) remove a copy but transfer lifetime
obligations: the bytes behind an `unsafe.String` must not be modified as long as
the string exists. `-race`, `-msan`, and `-asan` imply `-d=checkptr`, which
catches some violations, not all. Use it behind a documented copy-on-write rule;
never expose it as a way to skip copying.

## 9.6 API design for performance

The highest-leverage performance work is API design, because it determines what
callers can avoid.

The standard library shows the contracts:

- **No retention.** `io.Reader.Read`, `ReadAt`, and `Writer.Write` all say
  "Implementations must not retain p." Retaining a caller's `[]byte` turns their
  buffer reuse into corruption.
- **Label borrowed results.** `bufio.Scanner.Bytes` "may point to data that will
  be overwritten by a subsequent call to Scan."
- **State ownership transfer.** `slog.Handler.WithAttrs`: "The Handler owns the
  slice: it may retain, modify or discard it."
- **Document reuse.** `compress/flate.Resetter` exists so a reader/writer is
  reused instead of allocating a new one. `http.Client` "should be reused
  instead of created as needed."
- **State concurrency safety.** `regexp.Regexp` is safe for concurrent use
  "except for configuration methods." Silence forces callers to lock.

Design moves:

1. **Accept `dst []byte` and append:** `AppendEncode(dst, v) ([]byte, error)` plus
   a convenience `Encode`. This lets callers reuse buffers.
2. **Offer `Reset` and document capacity retention.**
3. **Stream with `io.Reader`/`Writer`;** implement `WriteTo`/`ReadFrom` for
   `io.Copy` fast paths.
4. **Avoid hidden allocations on success.** `fmt.Errorf("op failed: %w", err)` is
   more expensive than `errors.New`; `errors.Is` is cheap. Do not format when a
   typed error or sentinel will do.
5. **Avoid `any`/reflection at hot boundaries.** `slog.LogAttrs` is the
   efficient alternative to variadic `any` arguments.
6. **A per-call `context.WithCancel`/`WithValue` allocates.** That is fine per
   request, wrong per item. Never store a context in a struct to avoid the
   parameter.

What docs may promise:

- Semantics: "aliases the receiver", "safe for concurrent use", "Reset retains
  capacity", "does not retain p".
- Stable complexity: "one pass", "O(log n)".

What docs should not promise: nanoseconds, allocations, "zero allocation",
inlining, or "no escape" unless a test enforces it and the Go version and
platform are stated. Go 1.26 and 1.27 changed stack allocation, `fmt.Errorf`,
small-object allocation, and `encoding/json`; such claims rot.

## 9.7 Concurrency costs

Goroutines start with a small stack (about 2 KiB, growing at GC) and blocking is
cheap because the scheduler runs another goroutine. What costs is contention and
handoff. Indicative measurements on Go 1.27.4 (linux/amd64, i7-1370P):

| Operation | ns/op |
|---|---|
| `sync.Mutex` lock/unlock, uncontended | ~16 |
| `atomic.Int64.Add`, uncontended | ~8 |
| Buffered channel send + receive | ~40 |
| Unbuffered channel handoff | ~210 |
| Mutex counter under `RunParallel` | ~65 |
| Atomic counter under `RunParallel` | ~22 |
| Two atomics in one cache line, two goroutines | ~27 |
| Same, padded to separate lines | ~6 |

These are orders of magnitude, not portable constants. Use a mutex for short
critical sections, atomics for single-word counters, and channels for ownership
transfer and coordination. Batch to amortize locks; shard per worker and sum at
the end. False sharing is real but platform-specific: pad with 64 bytes on
amd64/arm64, keep fields unexported, and never pad public structs.

`errgroup` adds error propagation and cancellation, with `SetLimit`/`TryGo`.
`singleflight` suppresses duplicate calls by key and reports `shared`;
`Do` blocks all callers, hence `Forget`. `x/time/rate.Limiter` is a token bucket;
rate limiting in a library must be opt-in, not a hidden global.

**When concurrency is slower:** work under about 1 µs, shared counters, one
global mutex, a goroutine per request, or fan-out immediately joined. The block
profile, not the CPU profile, answers "CPUs idle, throughput flat."

`GOMAXPROCS` is not yours. Since Go 1.25 the default comes from logical CPUs,
affinity mask, and cgroup CPU quota (rounded up, never below 2), updated about
once per second. Setting the environment variable or calling
`runtime.GOMAXPROCS` disables updates; `runtime.SetDefaultGOMAXPROCS` restores
them. A library that sets it in `init` breaks container awareness for the whole
program. Read `GOMAXPROCS(0)` at use time.

## 9.8 Profile-guided optimization

PGO consumes a CPU pprof profile and re-optimizes the whole program, including
dependencies. Since Go 1.21 it is on by default when `default.pgo` is in the main
package directory (`-pgo=auto`); `-pgo=off` disables it. Official gains are
2–14% "as of Go 1.22."

Library implications:

- A library is optimized only as part of a main-package build with a profile. It
  cannot ship a `default.pgo` that affects consumers, though it can for its own
  `cmd/` tools.
- Collect with `/debug/pprof/profile?seconds=30`, merge with
  `go tool pprof -proto a.pprof b.pprof`, and commit the profile as a build
  input.
- The caller's usage pattern, not the library's benchmarks, decides which
  functions get inlined.
- PGO is robust to source skew, but new code is cold until re-profiled.
- Never compare a PGO build against a non-PGO build when judging a library
  change.

## 9.9 Compiler optimizations

- **Inlining:** the budget is 80 AST nodes, plus extra for once-called closures;
  PGO expands it. `-gcflags=-m=2` prints candidate costs. Do not depend on
  inlining; it changes escape behavior and therefore callers' allocations.
- **Bounds-check elimination:** the `prove` pass removes redundant checks when it
  can prove relations. Write the check once and index in the same block:
  `if i < len(s) { _ = s[i] }`. The unsupported diagnostic
  `-gcflags='all=-d=ssa/check_bce/debug=3'` prints surviving checks.
- **Directives:** `//go:noinline` is for special runtime functions or compiler
  debugging; forcing a call in a benchmark is a smell. `//go:noescape` is valid
  only on a bodyless declaration implemented outside Go; misuse silently breaks
  GC safety. `//go:nosplit`, `//go:norace`, and `//go:uintptrescapes` are
  runtime-only. `//go:linkname` breaks on any release.
- **Unsafe/checkptr:** `-d=checkptr` instruments unsafe conversions; `-race`,
  `-msan`, and `-asan` enable it automatically. It catches some invalid
  conversions, not all.
- **SIMD:** `simd` and `simd/archsimd` remain experimental behind
  `GOEXPERIMENT=simd` with an unstable API. No general-purpose library should
  depend on them in 2026.

## 9.10 Memory retention

The GC reclaims unreachable objects, not unused capacity. Three common library
leaks:

- **Sub-slices pin backing arrays.** `s = s[:1]` keeps the whole array. Fix with
  `slices.Clone(s[:1])` or a right-sized copy.
- **Maps do not shrink on delete.** A large map retains its buckets after
  deleting every key. `clear(m)` (Go 1.21) empties it but promises nothing about
  buckets; drop the reference to release. Swiss tables (Go 1.24) change layout,
  not this contract.
- **`sync.Pool` is not a cache.** Contents vanish at GC; large buffers can be
  retained between spikes. Cap what you pool.

Caches need `weak`, `unique`, or an eviction policy; neither primitive replaces a
size bound. `runtime.GC` and `debug.FreeOSMemory` are not leak fixes: they are
global, expensive, and hide the bug. The runtime already returns memory in the
background.

Find retention with a heap profile using `-inuse_space` after quiescence and two
or three GCs, compared over time with `pprof -diff_base`. For goroutines, the
Go 1.27 `goroutineleak` profile reports goroutines blocked on unreachable
primitives that can never unblock. Libraries that start goroutines owe callers
`Close`/`Stop`.

## 9.11 Claims, CI, and budgets

Official: the benchmark output format, `benchstat`, profile semantics, the PGO
workflow, and the GC guide. Community/practice: continuous regression detection,
allocation-budget tests, "zero alloc" badges, and benchmark tables in READMEs.
The Go project runs perf builders, but there is no official regression service
for third-party modules.

Recommendations:

- Benchmark the public API in `package foo_test`; keep white-box
  microbenchmarks for diagnosis, not gates.
- Gate on effect size (>5–10%) on dedicated hardware with `-count=10`, not on
  p-values alone.
- Enforce allocation budgets with a test:

  ```go
  func TestEncodeAllocs(t *testing.T) {
      if testing.Short() {
          t.Skip("allocation budget checked in long mode")
      }
      got := testing.AllocsPerRun(200, func() {
          _ = AppendEncode(nil, sample)
      })
      if got > 1 {
          t.Fatalf("AppendEncode allocates %.0f/op, budget is 1", got)
      }
  }
  ```

- `AllocsPerRun` sets `GOMAXPROCS=1`; run it without `-race` and allow a
  tolerance.
- Compare against the standard library on equal work: same input, reuse,
  `SetBytes`, warm-up.
- Disclose `goos`, `goarch`, CPU, Go version, `GOMAXPROCS`, and any PGO/GC
  settings.
- Date every number: "0 allocs/op" measured on Go 1.21 may be false on Go 1.27.

## 9.12 Checklist

- [ ] A written goal exists: number, workload, and budget.
- [ ] Benchmarks use `B.Loop`, report allocations, and measure the public API.
- [ ] Comparisons use `-count=10+` and `benchstat`; runs are interleaved.
- [ ] No benchmark runs under `-race`, `gctrace`, or on a noisy shared runner.
- [ ] Profiles are chosen by question; heap snapshots follow two or three GCs.
- [ ] The library does not set `GOGC`, `GOMEMLIMIT`, `GOMAXPROCS`, or call
      `runtime.GC`/`FreeOSMemory`.
- [ ] Caller buffers are not retained; borrowed results are documented.
- [ ] Append-style APIs accept `dst []byte`; `Reset` capacity behavior is
      documented.
- [ ] Caches are bounded; `weak`/`unique` are used appropriately; `sync.Pool` is
      not a cache.
- [ ] Goroutines have `Close`/`Stop`; the leak profile is checked where
      practical.
- [ ] Allocation budgets are tested with `AllocsPerRun`.
- [ ] Performance claims are dated, scoped to a Go version, and backed by a
      benchmark.

## 9.13 Anti-patterns

- Optimizing a 30% win in 1% of the caller's time.
- `b.N` with a pure inlinable body; the compiler eliminates it.
- Setup inside the measured loop.
- One run on one machine.
- Re-running until `p < 0.05`.
- Publishing `allocs/op` as a compatibility promise.
- Returning `buf[:n]` of a large scratch buffer, pinning the whole array.
- Grow-once, delete-forever maps.
- `sync.Pool` as a cache or API state.
- `SetFinalizer` for correctness.
- Setting GC knobs or `GOMAXPROCS` in `init`.
- `//go:noinline` to make a benchmark "real"; `//go:noescape` on a Go function.
- `unsafe.String` over a reused buffer; interning untrusted strings with
  `unique`.
- Per-worker counters in one cache line; channel-based counters.
- Microbenchmarks in CI on shared runners.
