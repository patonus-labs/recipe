# 14. Review checklist

Use this list before freezing an API, before a v1.0.0, and before every release.
It is deliberately repetitive with the chapters: a checklist you cannot trace
back to a rule is a checklist nobody trusts.

## Design and API

- [ ] The common call site fits on one or two lines and reads naturally.
- [ ] The package name is short, lowercase, and not `util`, `common`, `helpers`,
      `api`, `types`, or `interfaces`.
- [ ] Exported names do not stutter with the package name.
- [ ] Every exported identifier has a doc comment that starts with its name and
      is a complete sentence.
- [ ] The API exports less than the implementation; unexported helpers stay
      unexported.
- [ ] The zero value is either useful or clearly invalid, and documented.
- [ ] Constructors validate eagerly, return concrete types, and do not perform
      hidden I/O or start goroutines.
- [ ] `New`/`Open`/`Parse`/`Must` names match the operation and failure mode.
- [ ] `Must` helpers are safe only for static data, tests, or programmer errors.
- [ ] Interfaces are defined by the consumer unless the interface is the product.
- [ ] Interfaces are small, and adding a method to a published interface is
      treated as breaking.
- [ ] Receiver kinds are consistent; changing one would not silently break a
      method set.
- [ ] Embedded concrete types, locks, and third-party types are avoided in
      public structs.
- [ ] Exported structs can grow without breaking keyed literals; adding a
      non-comparable field is treated as major.
- [ ] Type aliases are used only for migration or deliberate opacity.
- [ ] The configuration shape is deliberate: options for many optional knobs, a
      struct for data, option values for cross-package merging.
- [ ] Option repeats, nil options, defaults, and ordering are documented and
      tested.
- [ ] Required dependencies are constructor arguments, not options.
- [ ] Ownership is documented for every returned or accepted slice, map,
      pointer, and channel.
- [ ] `nil` versus empty slice behavior is documented, especially for JSON.
- [ ] `context.Context` is first, never stored, never nil, and only present when
      it can be honored.
- [ ] Errors are returned as `error`, never as a typed nil pointer.

## Compatibility

- [ ] The `go` line is a deliberate minimum, tested in CI, and changed only in a
      minor release with an announcement. Do not trust `go mod init`'s default.
- [ ] No `replace`, `exclude`, `vendor/`, or committed `go.work` in the library.
- [ ] `go.mod` and `go.sum` are tidy; `go.sum` is committed.
- [ ] The version bump matches API and behavior changes.
- [ ] New non-comparable fields and new interface methods are treated as major.
- [ ] Deprecations have a shipped replacement and no removals outside a major.
- [ ] `gorelease`, API diff, `go vet`, `go test -race`, and `govulncheck` pass.
- [ ] `LICENSE` is at the module root.
- [ ] The tag prefix is correct and the tag is immutable after publishing.
- [ ] Retractions are published in a higher version, never as deletions.
- [ ] `SECURITY.md` states the disclosure channel and supported versions.

## Errors

- [ ] Expected failures return errors; panics are reserved for programmer
      errors and impossible states.
- [ ] Each error is handled once: returned with context, or logged, not both.
- [ ] Sentinels are exported only when callers need to branch on them, and are
      returned wrapped unless `==` is contractual.
- [ ] Error types carry useful data, use one receiver kind, and implement
      `Unwrap` where appropriate.
- [ ] `%w` is used deliberately; multiple `%w` only when both identities matter.
- [ ] A custom `Is` is shallow and never calls `Unwrap`; `Unwrap() []error` has
      no nils.
- [ ] No typed nil pointer is returned as `error`.
- [ ] A sentinel is not used to misclassify an unrelated cause.
- [ ] Error strings are lowercase, unpunctuated, and free of secrets.
- [ ] Partial-result semantics are documented and tested.
- [ ] The library does not write to the global logger and never calls
      `log.Fatal`/`os.Exit`.
- [ ] If logging is supported, it accepts `*slog.Logger`, treats nil as discard,
      and gates expensive attributes with `Enabled`.
- [ ] `errors.Is`/`As`/`AsType` behavior is tested through wrapping.
- [ ] The doc comment states the error contract, including whether `==` works.

## Concurrency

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
- [ ] No lock is held across I/O, a blocking send, or a user callback.
- [ ] Parallelism is bounded, with documented blocking/dropping behavior.
- [ ] Shutdown, cancellation, double close, and error paths are tested.
- [ ] `go test -race` runs in CI; `synctest` covers timers and retries.
- [ ] A goroutine-leak profile check is part of the test suite where practical.

## Generics and iterators

- [ ] The generic version removes real duplication; an interface or concrete
      type would not be clearer.
- [ ] The common call infers its type arguments.
- [ ] Constraints require only the operations used and are exported only when
      users must name them.
- [ ] `~` is used intentionally, and named types are accepted where appropriate.
- [ ] `comparable` is not presented as safe equality for interface types.
- [ ] Generic methods are not the only way to satisfy the type's core protocol.
- [ ] Generic aliases are used only for migration, re-export, or opacity.
- [ ] Iterators use `iter.Seq`/`Seq2`, are named `All` for full traversal, and
      document single-use behavior.
- [ ] Cleanup runs on early `break` and exhaustion.
- [ ] The iterator error contract is documented, including whether the caller
      must drain it.
- [ ] Tests cover multiple instantiations, early break, panic, and cleanup.
- [ ] Performance claims are backed by benchmarks against concrete and interface
      versions.

## Modern Go and versioning

- [ ] Every used language or standard-library feature has its minimum Go version
      documented.
- [ ] `go.mod`'s `go` line is at least the minimum for every used feature.
- [ ] `go vet`/`go test` `stdversion` is clean on the minimum toolchain.
- [ ] Experimental (`GOEXPERIMENT`) or preview features are not required by the
      public API unless the instability is documented.
- [ ] Go 1.21 `min`/`max`/`clear`, `log/slog`, and `slices`/`maps`/`cmp` are
      preferred to hand-rolled equivalents.
- [ ] Go 1.22 per-iteration loop variables and range-over-int are used where
      they simplify code; old `go`-line modules still use `v := v`.
- [ ] Go 1.23 `iter.Seq` is used for lazy sequences; `unique` is used for
      interning where it pays.
- [ ] Go 1.24 generic aliases, `weak`, `os.Root`, `B.Loop`, `T.Context`, and
      `T.Chdir` are used where appropriate.
- [ ] Go 1.25 `testing/synctest` and `sync.WaitGroup.Go` are used where
      appropriate.
- [ ] Go 1.26 `new(expr)`, `errors.AsType`, and self-referential constraints are
      used with their minimum versions stated.
- [ ] Go 1.27 generic methods, `encoding/json/v2` GA, `uuid`, and `mldsa` are
      used only when the value justifies the 1.27 minimum.
- [ ] `go fix` modernizers are run before release and reviewed as code changes.

## Testing

- [ ] Tests exercise the public API, not only internals.
- [ ] Table tests have useful failure messages with input, got, and want.
- [ ] Subtests use `t.Run`; parallel tests use `t.Parallel` correctly.
- [ ] Helpers call `t.Helper`; cleanup uses `t.Cleanup`; temp files use
      `t.TempDir`.
- [ ] Environment mutation uses `t.Setenv`; working directory changes use
      `t.Chdir`; contexts come from `t.Context`.
- [ ] Fuzz targets cover every untrusted-input parser; seed corpus is committed;
      crashes become regression tests.
- [ ] Benchmarks use `B.Loop` and report allocations; results are compared with
      `benchstat`.
- [ ] Examples have `// Output:` and are run by `go test`.
- [ ] Golden files live in `testdata` and have an update path.
- [ ] Race detector runs in CI; `synctest` covers time-dependent concurrency.
- [ ] Integration tests are behind build tags or `testing.Short()`.
- [ ] Coverage is tracked but not treated as the goal.
- [ ] `go test -shuffle=on -count=2` has been run to catch order dependence.

## Performance

- [ ] Performance goals and workloads are written down.
- [ ] Benchmarks measure the public API, use `B.Loop`, and report allocations.
- [ ] A baseline comparison exists; changes are validated with `benchstat` and
      `-count` 10 or more.
- [ ] No benchmark runs under `-race`, `gctrace`, or on a noisy shared runner.
- [ ] CPU, heap, and allocation profiles have been inspected before optimizing.
- [ ] The API does not retain caller memory or expose internal mutable state.
- [ ] Hot paths avoid avoidable allocations, but readability wins when the cost
      is unmeasured.
- [ ] `sync.Pool` is used only for temporaries, never as API state or a cache.
- [ ] The library does not set `GOGC`, `GOMEMLIMIT`, `GOMAXPROCS`, or call
      `runtime.GC`/`FreeOSMemory`.
- [ ] Caches are bounded; `weak`/`unique` are used appropriately; `AddCleanup`
      is not relied on for correctness.
- [ ] PGO is considered for release builds when profiles are available.
- [ ] Performance claims are dated, scoped to a Go version, and backed by a
      benchmark; no "zero alloc" promise.
- [ ] Benchmarks are not flaky and do not assert machine-specific thresholds in
      CI.

## Security

- [ ] Untrusted input has size, depth, and time limits.
- [ ] Request bodies use `http.MaxBytesReader`; `io.LimitReader` truncation is
      not treated as a complete body.
- [ ] Parsers reject invalid UTF-8 where the format requires UTF-8.
- [ ] Paths are contained with `os.Root`; `os.DirFS` is not treated as a
      sandbox; traversal and symlinks are considered.
- [ ] Files use `0600`, directories `0700`, and atomic temp/Sync/Rename writes.
- [ ] `crypto/rand` is used for security-sensitive randomness, never `math/rand`.
- [ ] TLS verification is never disabled silently; `MinVersion` is at least 1.2.
- [ ] Servers set all timeouts, `MaxHeaderBytes`, and `MaxHeaderValueCount`;
      clients set deadlines and cap redirects.
- [ ] HTML uses `html/template`; JSON uses v2 or strict v1 settings; gob is not
      accepted from untrusted sources.
- [ ] Secrets do not appear in errors, logs, or panics; `slog` redaction is
      configured at the source.
- [ ] `govulncheck ./...` is clean in CI; its reachability limits are understood.
- [ ] Dependencies are minimal, maintained, licensed, and pinned.
- [ ] Fuzzing covers decoders, parsers, and protocol inputs.
- [ ] `SECURITY.md` exists and the disclosure process is tested.
- [ ] `unsafe` and `//go:linkname` are absent or justified in writing.

## Documentation

- [ ] Every package has a package comment; multi-file packages have exactly one.
- [ ] The package comment says what the package does, what it does not do, and
      how to start.
- [ ] Exported identifiers have doc comments that start with the name.
- [ ] Doc comments document ownership, concurrency, errors, limits, and side
      effects.
- [ ] Deprecated identifiers use `// Deprecated:` and name the replacement.
- [ ] Examples are runnable, have output comments, and appear in `go doc`.
- [ ] The README covers what/why, install, quickstart, compatibility, security,
      and license.
- [ ] The CHANGELOG or release notes describe user-visible changes and migration.
- [ ] The `go doc`/pkg.go.dev page reads well without the source.

## Project layout and tooling

- [ ] Packages are organized by domain, not by layer; there is no `util` or
      `helpers` dumping ground.
- [ ] Implementation details live in `internal/`; commands live in `cmd/` when
      the repo mixes packages and commands.
- [ ] Tests live beside the code; external tests use `_test` packages where
      appropriate.
- [ ] Generated files carry `// Code generated ... DO NOT EDIT.` and are
      reproducible.
- [ ] `go:generate` commands are documented and deterministic.
- [ ] Build tags use `//go:build`, not the obsolete `// +build`.
- [ ] Platform files use `_GOOS.go`/`_GOARCH.go` naming.
- [ ] `gofmt`/`goimports` are clean; `go vet`, `staticcheck`, and the project
      linter are clean.
- [ ] `//nolint` directives include a reason and a narrow scope.
- [ ] CI tests the minimum and latest Go versions on the supported OS matrix.
- [ ] `go mod tidy` produces no diff in CI.
- [ ] `go test -race`, `govulncheck`, and a short fuzz run are in CI.

## Final questions

- [ ] Can a new user accomplish the main task from the README in five minutes?
- [ ] Can a user misuse the API without noticing? If so, redesign.
- [ ] What happens with nil, zero, empty, huge, canceled, concurrent, and
      repeated calls?
- [ ] What happens after `Close`? After a partial failure? After a timeout?
- [ ] If this API were frozen for five years, what would you regret?
- [ ] Would you be comfortable maintaining this behavior forever?

If any answer is "I don't know," the API is not ready.
