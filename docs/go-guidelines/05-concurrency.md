# 5. Concurrency and context

Concurrency is where libraries acquire the most subtle contracts. A function
that is "safe for concurrent use" promises more than the absence of a crash; a
goroutine started in a constructor can outlive every test that created it; a
context accepted but not propagated makes cancellation a lie. This chapter is
about the promises a library makes when more than one goroutine is involved.

## Rules at a glance

- Use channels for ownership and lifecycle; use mutexes for short invariants;
  use atomics for single words and immutable snapshots.
- "Safe for concurrent use" means race-free calls with documented per-call
  semantics, not atomic sequences of calls.
- Document the happens-before edges your type provides, not just "thread-safe."
- Put `context.Context` first, never store it, never pass nil, and only accept
  it when you can honor cancellation.
- Every goroutine needs an owner, a stop condition, and a wait.
- Do not start goroutines in constructors or `init`.
- Define what happens after `Close`: idempotency, concurrency, in-flight work,
  and errors from later calls.
- Only the sender closes a channel, and only once. Prefer directional channel
  types.
- Buffer 0 or 1 by default; justify every larger buffer.
- Bound parallelism at the API boundary; never spawn one unbounded goroutine per
  input item.
- Test with `-race`, `synctest`, and the goroutine-leak profile.

## 5.1 What "safe for concurrent use" means

The Go memory model defines the rules
([The Go Memory Model](https://go.dev/ref/mem)). Within one goroutine,
operations are sequenced before each other. Across goroutines, synchronization
creates happens-before edges:

- A send happens before the matching receive completes.
- A close happens before a receive that observes it.
- An unlock happens before a later lock.
- An atomic write observed by an atomic read happens before that read.
- The `go` statement happens before the new goroutine starts, but **its exit
  synchronizes with nothing**. You need an explicit wait.

A data race is two accesses to the same memory location, at least one a write,
not ordered by happens-before. Race-free programs behave as sequentially
consistent interleavings (DRF-SC). Races are errors, and multi-word races can
corrupt interfaces, maps, slices, and strings, not just produce a bad number.

For a library, **"safe for concurrent use"** should mean:

1. Concurrent calls do not race.
2. Each call's documented postconditions hold.
3. Internal synchronization is invisible to the caller.

It does **not** mean:

- A sequence of calls is atomic. `if c.Len() > 0 { c.Pop() }` is still
  check-then-act.
- Returned slices, maps, or pointers are immutable.
- Iteration is a snapshot. `sync.Map.Range` explicitly is not.
- The type may be copied after first use.
- The zero value is usable.

Document the edges, not just the slogan:

```go
// Cache is safe for concurrent use by multiple goroutines.
// A Cache must not be copied after first use.
//
// Get returns a copy of the stored bytes; the caller may modify it.
type Cache struct {
    mu sync.Mutex
    m  map[string][]byte
}
```

If a type provides synchronization, the memory model asks you to document the
guarantees it makes. "Thread-safe" is not enough; say what is safe and what is
not.

## 5.2 Channels, mutexes, and atomics

Effective Go's slogan — "Do not communicate by sharing memory; instead, share
memory by communicating" — is about ownership, not a ban on locks. The same
document warns that the approach "can be taken too far" and gives a mutex around
a counter as the counterexample
([Effective Go: Share memory by communicating](https://go.dev/doc/effective_go#sharing)).
The `sync` package calls most primitives "low-level" and prefers channels for
higher-level synchronization ([sync](https://pkg.go.dev/sync)).

| Need | Prefer |
|---|---|
| Transfer ownership of data | Channel |
| Broadcast shutdown | `close(ch)` or a canceled context |
| Wait for N tasks | `sync.WaitGroup` (Go 1.25: `Go`) or `errgroup` |
| First error cancels siblings | `errgroup.WithContext` |
| Protect a map, counter, or invariant | `sync.Mutex` |
| Read-mostly immutable snapshot | `atomic.Pointer[T]` |
| Bounded queue/backpressure | Buffered channel with a justified capacity |
| Pipeline, fan-out, fan-in | Channels |
| Hot counter or flag | `atomic.Int64`/`Bool` |

Do not use a channel as a mutex (`make(chan struct{}, 1)`): it is slower, has no
`TryLock`, and one forgotten receive deadlocks the type. Do not use a goroutine
as a single-owner map server unless that ownership model is the API; it costs
two context switches per operation.

## 5.3 Context

The `context` package documentation is the primary contract
([context](https://pkg.go.dev/context)):

- Pass it as the **first parameter**, named `ctx`.
- **Do not store it in a struct.** Add a parameter to each method that needs it.
- **Never pass nil.** Use `context.TODO()` if you are unsure.
- Use values only for request-scoped data that crosses API or process
  boundaries, not for optional parameters.
- The same context may be used by multiple goroutines and is safe for concurrent
  use.

`context.Background()` is for `main`, `init`, tests, and the top of an incoming
request. A library that calls `Background()` internally to avoid accepting a
context detaches work from the caller's deadline and cancellation
([Go Concurrency Patterns: Context](https://go.dev/blog/context)).

### When context is appropriate

Accept a context when the operation:

- Does network, filesystem, database, or other blocking I/O.
- Calls downstream code that takes a context.
- Starts goroutines whose lifetime should end with the caller's request.
- Needs request-scoped values already present in the caller's context.

It is noise on a pure in-memory function that cannot be interrupted, a
constructor that only allocates, and a method that never checks it. Adding
context everywhere encourages `context.TODO()` and makes the API harder to use.

If an existing API lacks context, **do not change its signature**. Add a new
method with a `Context` suffix; the old one delegates with
`context.Background()`. `database/sql` did this with `Query` and `QueryContext`.
The standard-library exception is `http.Request`, which stores its context
because `http.Client.Do` could not change signature; the field is unexported and
`http.NewRequestWithContext` documents the lifetime
([Contexts and structs](https://go.dev/blog/context-and-structs)).

### Cancellation and causes

Cancellation propagates from parent to child. Call the cancel function on every
path, or the child lives until its parent is canceled; `go vet`'s `lostcancel`
check catches many mistakes.

- `ctx.Err()` returns `context.Canceled` or `context.DeadlineExceeded`.
- `context.Cause(ctx)` returns a custom cause if one was set with
  `WithCancelCause`/`WithTimeoutCause`/`WithDeadlineCause`; otherwise it returns
  `ctx.Err()`.
- `context.WithoutCancel` (Go 1.21) detaches from cancellation and deadlines
  while keeping values, for post-request bookkeeping.
- `context.AfterFunc` (Go 1.21) runs a function when a context is done. Its
  `stop` function prevents the call but does not wait for a running function.
- `signal.NotifyContext` is for `main`, not libraries.

```go
ctx, cancel := context.WithTimeoutCause(parent, 5*time.Second, ErrBackendSlow)
defer cancel()

// On timeout:
//   ctx.Err() == context.DeadlineExceeded
//   context.Cause(ctx) == ErrBackendSlow
```

Return `ctx.Err()` or a wrapped cause when cancellation is the reason for
failure. Do not swallow it and return a generic "operation failed."

## 5.4 Goroutine lifecycle

Every goroutine a library starts needs:

1. An **owner** (which object or call is responsible).
2. A **stop condition** (context, `Close`, channel close, or natural
   completion).
3. A **wait** (so shutdown and tests can know it exited).

Goroutines are not garbage collected; they must exit on their own
([Go Concurrency Patterns: Pipelines](https://go.dev/blog/pipelines)). A
fire-and-forget goroutine in a library is a leak per object, per test, and per
request.

Rules:

- **Do not start unstoppable goroutines in `init` or constructors.** Start
  lazily on first use, require `Start(ctx)`, or return an object with a
  documented `Close`/`Shutdown` that stops and waits.
- **Prefer synchronous functions.** They keep goroutine lifetimes in the call
  and are easier to test
  ([Code Review Comments: Synchronous Functions](https://go.dev/wiki/CodeReviewComments#synchronous-functions)).
- **A panic in a goroutine crashes the process** unless recovered. If you
  recover at the goroutine boundary, log or return the stack and re-panic if you
  cannot handle it.
- **`WaitGroup.Go` (Go 1.25)** starts a function and removes it from the group
  when it returns. It replaces the `Add(1); go func(){ defer Done(); ... }()`
  pattern. The function must not panic.
- **`errgroup`** adds error propagation and cancellation.
  `errgroup.WithContext` cancels the derived context on the first non-nil error
  or when `Wait` returns; `Wait` returns that error. `SetLimit` bounds active
  goroutines and makes `Go` block at the limit; `TryGo` starts only if a slot is
  free.

### Close and shutdown contracts

`io.Closer` leaves behavior after the first `Close` **undefined**
([io.Closer](https://pkg.go.dev/io#Closer)). A library must define its own:

- Is `Close` idempotent?
- Is it safe to call concurrently?
- Does it wait for in-flight work?
- What do methods return after close: `ErrClosed`, a zero value, or a panic?
- Can `Close` be called from a callback owned by the object?
- Does it return the first error, a join of flush and close errors, or only a
  close error?

`net/http.Server.Shutdown(ctx)` is the graceful model: stop accepting, wait for
active connections, return the context error if the deadline expires. Stop
producers before draining consumers; never close a channel to mean "flush."

```go
type Worker struct {
    stop      chan struct{}
    done      chan struct{}
    closeOnce sync.Once
}

// Close stops the worker and waits for its goroutine to exit.
// It is idempotent and safe for concurrent use.
func (w *Worker) Close() error {
    w.closeOnce.Do(func() {
        close(w.stop)
        <-w.done
    })
    return nil
}
```

`sync.Once.Do` blocks concurrent callers until the first call returns, so a
second `Close` waits for the same `done`. Do not call `Close` from the worker
itself.

## 5.5 Channels

Channel rules are small but unforgiving:

- **The sender closes; the receiver never closes.** A receive-only type
  (`<-chan T`) makes the mistake a compile error. Use directional types in
  exported APIs.
- With multiple senders, none may close. Use a separate goroutine that calls
  `wg.Wait()` and then `close(out)`.
- Sending on a closed channel panics. Closing a nil channel panics. Sending or
  receiving on a nil channel blocks forever.
- A receive from a closed channel returns the zero value immediately after any
  buffered values. Use `v, ok := <-ch` or `range` to distinguish close from a
  zero value.
- Close is a broadcast, not a flush. It does not wait for consumers.
- Do not use `len(ch)`/`cap(ch)` for correctness. They are snapshots, and
  Go 1.23 made timer channels unbuffered, breaking code that polled
  `len(timer.C)`.

### Buffering

Start with 0 or 1:

- **Unbuffered** is a rendezvous: the send completes only when a receiver is
  ready. This gives the strongest backpressure and the clearest ownership
  transfer.
- **Buffer 1** is the "one outstanding result" idiom, especially for error
  channels: `errc := make(chan error, 1)` lets a worker report an error and exit
  even if the parent has already returned.
- **Larger buffers are queues.** Document the producer, consumer, full-buffer
  behavior, and why the bound is correct. "64 ought to be enough" is not a
  bound.

### Select and nil channels

`select` chooses uniformly at random among ready cases; with no ready case it
takes `default` if present, otherwise it blocks. A `default` in a loop with no
blocking is a busy spin.

A nil channel is never ready, which is useful for disabling a `select` arm:

```go
var retry <-chan time.Time
if delay > 0 {
    retry = time.After(delay)
}
select {
case <-ctx.Done():
    return ctx.Err()
case <-retry: // disabled when delay == 0
case v := <-work:
    handle(v)
}
```

### Timers

Go 1.23 made unreferenced timers and tickers garbage-collectable and timer
channels unbuffered for modules declaring `go 1.23` or later. Go 1.27 removed
the `asynctimerchan` escape hatch, so timer channels are always unbuffered
([Go 1.23 release notes](https://go.dev/doc/go1.23),
[Go 1.27 release notes](https://go.dev/doc/go1.27)).

- `time.After` in a long loop still allocates; use `time.NewTimer` with `Reset`
  or a `Ticker`.
- `Ticker.Stop` does not close `C`; stop receiving and let it be collected.
- A consumer that returns early while producers send is a deadlock. Fix it with
  a `select` on `ctx.Done()`, a buffer sized to abandoned sends, or `errgroup`
  cancellation.

## 5.6 Mutexes and atomics

### Mutex rules

- The zero value is an unlocked mutex.
- Do not copy a mutex after first use. `go vet`'s `copylocks` catches accidents.
- Store it as a named, unexported field: `mu sync.Mutex`. Do not embed it;
  embedding exports `Lock`/`Unlock` and invites copying.
- `defer mu.Unlock()` immediately after `Lock` is the default. Deferred calls
  have been cheap since Go 1.14; avoid `defer` only for clarity in a proven hot
  path.
- Never hold a lock across I/O, a blocking channel send, or a callback into user
  code.
- Keep lock/unlock paired. A mutex is not associated with a goroutine, so
  cross-goroutine unlock is legal but easy to abuse.
- Document lock ordering when a type has more than one mutex.
- `TryLock` exists, but the `sync` docs say its use is often a sign of a deeper
  problem.

### RWMutex

`RWMutex` allows many readers or one writer. Once a writer calls `Lock`, new
readers block until the writer finishes, to prevent writer starvation. Recursive
read locking is prohibited, and read locks cannot be upgraded.

`RWMutex` is not automatically faster. Every `RLock`/`RUnlock` is still an
atomic operation on shared state, so tiny critical sections gain nothing. In an
indicative local benchmark on Go 1.27, `RWMutex` and `Mutex` were at parity for
near-empty read sections and `RWMutex` was about 2.8× faster when readers did
roughly 50 ns of work. Treat that as a reason to measure your own workload, not
as a rule. Choose based on critical-section length and read/write ratio.

### Once and sync.Map

`sync.Once` blocks all callers until the function returns. A panic counts as a
return, so later calls do not retry. Go 1.21's `OnceValue`/`OnceValues` memoize
the result and panic; prefer them to hand-rolled `sync.Once` plus a variable.

`sync.Map` is a niche optimization for write-once/read-many caches or
disjoint-key workloads. A plain map with a mutex is usually clearer, type-safe,
and easier to keep invariant. `sync.Map.Range` is not a snapshot.

### Atomics

Go 1.19 added typed atomics: `atomic.Bool`, `Int32/64`, `Uint32/64`, `Uintptr`,
and `Pointer[T]`. They force all access through the atomic API and keep 64-bit
values aligned on 32-bit systems.

- Do not mix atomic and non-atomic access to the same variable.
- Do not copy a value containing an atomic after first use.
- `atomic.Bool` may be larger than `bool`; do not assume layout.
- `atomic.Pointer[T]` is for immutable snapshots. Store a pointer to a value
  that will not be mutated afterward; readers may keep using the old snapshot.

```go
type Config struct {
    Timeout time.Duration
    Retries int
}

type Server struct {
    cfg atomic.Pointer[Config]
}

func (s *Server) SetConfig(c *Config) {
    s.cfg.Store(c) // c must be immutable after this
}

func (s *Server) timeout() time.Duration {
    if c := s.cfg.Load(); c != nil {
        return c.Timeout
    }
    return defaultTimeout
}
```

`sync.Cond` is rare; the docs note that channels are often better. If you use
it, hold the locker while changing the condition and calling `Wait`, and wait in
a `for !condition()` loop because `Wait` can return spuriously.

## 5.7 Bounded parallelism and worker pools

`go f(item)` over untrusted input is an unbounded resource allocation: one stack
and possibly one connection per item, multiplied by request concurrency. Bound
it at the API boundary.

```go
func FetchAll(ctx context.Context, urls []string) ([]Result, error) {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(8)

    results := make([]Result, len(urls))
    for i, u := range urls {
        g.Go(func() error {
            r, err := fetch(ctx, u)
            if err != nil {
                return fmt.Errorf("fetch %s: %w", u, err)
            }
            results[i] = r // distinct indices: race-free
            return nil
        })
    }
    if err := g.Wait(); err != nil {
        return nil, err
    }
    return results, nil
}
```

- `SetLimit` makes `Go` block at the limit, applying backpressure. `TryGo` drops
  work instead of blocking.
- The first error cancels `ctx`, so `fetch` must honor it.
- Writing to distinct slice indices is safe. Do not `append` to a shared slice
  or mutate its header from multiple goroutines.
- This relies on Go 1.22 per-iteration loop variables. In a module declaring
  `go 1.21` or earlier, add `i, u := i, u`.

`semaphore.Weighted` (x/sync) is for weighted resources (bytes, connections) or
when `Acquire(ctx, n)` must fail on cancellation independently of goroutine
creation. `Acquire` returns `ctx.Err()` and leaves the semaphore unchanged on
failure; `Release` must match a successful acquire.

A fixed worker pool reading one channel is the pipeline pattern. Each stage owns
and closes its outbound channel. Fan-out is multiple receivers; fan-in is a merge
that closes its output after all inputs close. The producer must stop on the same
context; otherwise workers exit on cancellation and the producer blocks forever
on send.

## 5.8 Testing concurrency

### Race detector

`go test -race` instruments with ThreadSanitizer and reports conflicting
accesses with stacks. It only finds races on executed paths, so coverage
matters. `GORACE="halt_on_error=1"` makes the first race fatal. Race mode costs
CPU and memory and requires cgo (a C toolchain) on most platforms.

Absence of a race report is not proof. Test the shutdown path, cancellation
mid-flight, double close, concurrent close, and error paths.

### synctest

`testing/synctest` is generally available in Go 1.25 (experimental in 1.24 with
`GOEXPERIMENT=synctest`). `synctest.Test(t, f)` runs `f` in a bubble with a fake
clock starting at midnight UTC 2000-01-01. Time advances only when every
goroutine in the bubble is "durably blocked" ([testing/synctest](https://pkg.go.dev/testing/synctest)).

Durably blocking includes:

- A blocking send or receive on a bubble channel.
- A blocking `select` whose cases are all bubble channels.
- `sync.Cond.Wait`.
- `sync.WaitGroup.Wait` when `Add` was called inside the bubble.
- `time.Sleep`.

It does **not** include `Mutex`/`RWMutex` locking, I/O, or syscalls.

Restrictions:

- Avoid goroutines not started in the test, network access, external processes,
  and leaked background work.
- Inside the bubble, `T.Run`, `T.Parallel`, and `T.Deadline` must not be called.
- `synctest.Test` must not be called from inside a bubble.
- `synctest.Wait` must not be called concurrently by multiple bubble
  goroutines.

```go
func TestClientTimeout(t *testing.T) {
    synctest.Test(t, func(t *testing.T) {
        ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
        defer cancel()

        time.Sleep(10 * time.Second)
        synctest.Wait()

        if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
            t.Fatalf("cause = %v, want DeadlineExceeded", context.Cause(ctx))
        }
    })
}
```

Go 1.27 adds `synctest.Sleep(d)`, which is `time.Sleep(d)` followed by
`synctest.Wait()`, and `httptest.NewTestServer`, which uses an in-memory network
and works with `synctest`. `httptest.NewServer` still uses a real loopback
listener.

### Goroutine-leak profile

The `goroutineleak` profile is generally available in Go 1.27 (experimental in
Go 1.26 with `GOEXPERIMENT=goroutineleakprofile`). It reports goroutines blocked
on a concurrency primitive that is unreachable from any runnable goroutine, or
from goroutines those could unblock — goroutines that can never wake
([Go 1.27 release notes](https://go.dev/doc/go1.27)).

It is available through `runtime/pprof` and at
`/debug/pprof/goroutineleak`. It misses leaks through globals or locals of
runnable goroutines, and it does not prove correctness: a goroutine that wakes
forever is not "leaked" by this definition. Use a dedicated test binary or
subtract a baseline, because other tests' goroutines can appear.

## 5.9 Performance and scheduling

Goroutines are cheap but not free: a few kilobytes of stack, growing and
shrinking as needed. Channels involve two goroutines and a rendezvous; they are
for API boundaries, not per-element work in a tight loop.

Go 1.25 changed `GOMAXPROCS`: on Linux it considers the cgroup CPU bandwidth
limit (the Kubernetes CPU *limit*, not the request), and on all platforms it
periodically updates when the CPU count or quota changes. Setting it manually or
via the environment disables both behaviors; `runtime.SetDefaultGOMAXPROCS`
restores them. It is never below 2 unless the logical CPU count or affinity mask
is below 2, and a fractional quota rounds up
([runtime.GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)).

Do not size pools from `runtime.NumCPU()`; use `runtime.GOMAXPROCS(0)`.

For diagnosis:

- `runtime/trace` records goroutine creation, blocking, unblocking, syscalls,
  GC, and scheduler events. Use `go test -trace` and `go tool trace`.
- Go 1.25's `trace.FlightRecorder` keeps the last few seconds in a ring buffer
  and snapshots on a rare event; at most one may be active.
- The block and mutex profiles sample blocking and contention.
- Go 1.26 added scheduler metrics under `/sched/goroutines`.

## 5.10 Common concurrency bugs

| Bug | Failure | Fix |
|---|---|---|
| Loop variable capture in a module declaring `go 1.21` or earlier | All goroutines see the last value | `v := v`, or raise the `go` line to 1.22+ |
| Context accepted but not passed down | Cancellation and deadlines do nothing | Thread `ctx` into blocking calls; check `ctx.Err()` |
| Early return with an unbuffered result channel | Producers block forever | `select` on `ctx.Done()`, buffer 1 for the error, or `errgroup` |
| Mutex held across I/O or a callback | Latency spikes; deadlock on re-entry | Copy state, unlock, then do the slow call |
| `defer` inside a loop | Resources stay open until function return | Extract the body into a function, or close explicitly |
| Receiver or multiple senders close | Panic on send or double close | Only the sender closes; one closer after `Wait` |
| Unbuffered send and receive in one goroutine | Immediate deadlock | Buffer, or move one side out |
| Background goroutine with no stop | Leak per object and per test | `Close`/`Shutdown`, context, and a `done` wait |
| Returning internal mutable state | Caller mutates without the lock | Copy, or document ownership |
| `Add` racing with `Wait` | Early return or negative-counter panic | `Add` before starting; prefer `WaitGroup.Go` |

## 5.11 Checklist

- [ ] The type-level doc states concurrent safety, copyability, zero-value
      usability, and post-`Close` behavior.
- [ ] Channels are used for ownership or lifecycle; mutexes for state; atomics
      for words and immutable snapshots.
- [ ] Every goroutine has an owner, a stop condition, and a wait.
- [ ] Constructors and `init` do not start unstoppable goroutines.
- [ ] `Close` is documented for idempotency, concurrency, in-flight work, and
      errors from later calls.
- [ ] Only senders close channels, once; exported channels are directional.
- [ ] Buffers larger than 1 are justified and documented.
- [ ] `context.Context` is first, never stored, never nil, and honored.
- [ ] No lock is held across I/O, a blocking send, or a user callback.
- [ ] Parallelism is bounded, with documented blocking/dropping behavior.
- [ ] Shutdown, cancellation, double close, and error paths are tested.
- [ ] `go test -race` runs in CI; `synctest` covers timers and retries.
- [ ] A goroutine-leak profile check is part of the test suite where practical.
