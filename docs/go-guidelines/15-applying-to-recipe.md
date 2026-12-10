# Appendix: applying the guidelines to this repository

This appendix is an optional worked example. It is not a formal audit and it did
not change code when written. It shows how to use the series on a real library:
`github.com/patonus-labs/recipe`. A later audit applied many of these suggestions;
see `audit/00-executive-summary.md` and `CHANGELOG.md` in the repository.

The library already follows many of the guidelines. The suggestions below are
ordered by user impact, not by effort.

## What is already aligned

- **Package documentation.** `doc.go` has a package comment that states the
  parse-only scope and names the main entry points.
- **Sentinel errors with package prefixes.** `ErrInvalidURL`,
  `ErrUnsupportedSite`, `ErrNotFound`, and `ErrIncomplete` are documented and
  named consistently.
- **A typed error with `Unwrap`.** `IncompleteError` carries the missing fields
  and unwraps to `ErrIncomplete`, so callers can use both `errors.As` and
  `errors.Is`.
- **Functional options with safe defaults.** `Option` is a sealed function type;
  the defaults are centralized in `defaultConfig`, and each option documents its
  behavior.
- **Stateless extraction.** `Scrape` is safe for concurrent use and does not keep
  global mutable state.
- **A defensive copy.** `SupportedHosts` returns a sorted copy, so callers cannot
  mutate the registry.
- **Fuzzing with input caps.** The fuzz targets cover JSON-LD, microdata,
  OpenGraph, malformed HTML, and normalizers; they cap HTML and URL sizes and
  assert structural properties.
- **Examples and tests as contracts.** `example_test.go` exercises the public
  error path, and the contract tests check nil results, sentinel identity, option
  defaults, and the `SupportedHosts` copy.
- **A serious lint configuration.** `golangci-lint` enables `errcheck`,
  `errorlint`, `gosec`, `govet`, `staticcheck`, `bodyclose`, `noctx`, and
  related checks.

## Suggested improvements

### 1. Separate I/O errors from "not found"

`ScrapeReader` currently does:

```go
data, err := io.ReadAll(r)
if err != nil {
    return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
}
```

This wraps both `ErrNotFound` and the read error. `errors.Is(err, ErrNotFound)`
is therefore true for an I/O failure, which conflates "the input could not be
read" with "the input contains no recipe-shaped data." Callers cannot tell
whether to retry the read or accept that the page has no recipe.

A clearer contract:

```go
data, err := io.ReadAll(r)
if err != nil {
    return nil, fmt.Errorf("recipe: reading HTML: %w", err)
}
```

Reserve `ErrNotFound` for extraction results. If the library genuinely wants to
classify malformed HTML as "not found," do it at the parse boundary and document
the distinction. This is a behavior change; make it before v1.0.0, or add a new
sentinel and keep the old behavior for compatibility.

The same question applies to the `extract` function's
`fmt.Errorf("%w: %w", ErrNotFound, err)` calls: is every parse/schema failure
really "not found," or is it an internal error? A parser bug should not be
reported as a missing recipe.

### 2. Document that `Option` is a sealed set

`type Option func(*config)` is exported, but `config` is unexported. External
packages cannot implement their own options. That is a reasonable design for a
closed configuration surface, but it is invisible in the docs. Add a sentence to
the `Option` comment:

```go
// Option configures Scrape and ScrapeReader.
//
// Options are a closed set: packages outside recipe cannot implement new
// options. New options are added as functions in this package.
type Option func(*config)
```

If extensibility is ever wanted, use an interface with an unexported method or a
config struct instead; do not expose `config`.

### 3. Expand the package documentation

`doc.go` explains what the package does. It could also state the contracts users
will rely on:

```go
// # Concurrency
//
// Scrape and ScrapeReader are safe for concurrent use. A returned *Recipe is
// owned by the caller and may be modified.
//
// # Errors
//
// ErrInvalidURL, ErrUnsupportedSite, ErrNotFound, and ErrIncomplete are
// sentinel errors. Errors wrap the relevant sentinel; use errors.Is rather
// than ==.
//
// # Input
//
// Scrape and ScrapeReader accept UTF-8 HTML. They read the entire input into
// memory; callers handling untrusted input should bound its size.
package recipe
```

This is the kind of information a user cannot infer from signatures. It also
makes the package's pkg.go.dev page useful without reading the source.

### 4. Add examples for the main workflows

The current example exercises the error path. Add runnable examples for:

- `Scrape` with a small JSON-LD fixture, printing the title and ingredients.
- `WithRequireComplete` returning an `*IncompleteError`.
- Reading `InstructionsStructured` and `IngredientGroups`.
- `SupportedHosts` for host discovery.

Each example should have a `// Output:` comment and use a small inline fixture.
This turns the docs into tests and gives users a starting point.

### 5. Modernize the benchmark

`benchmark_test.go` uses the pre-1.24 `for i := 0; i < b.N; i++` form. The
module declares `go 1.26.0`, so `B.Loop` is available and preferred:

```go
func BenchmarkScrape(b *testing.B) {
    html := benchmarkHTML()
    b.SetBytes(int64(len(html)))
    b.ReportAllocs()

    for b.Loop() {
        if _, err := Scrape(html, "https://benchmark.example/recipe",
            WithSupportedOnly(false), WithBestImage(true)); err != nil {
            b.Fatal(err)
        }
    }
}
```

`B.Loop` manages the timer and keeps the body alive; setup before the loop is
excluded. Keep the benchmark measuring the public API, not an internal helper.

### 6. Document input-size expectations

`Scrape` takes a `[]byte` and `ScrapeReader` reads to EOF. That is a reasonable
parse-only API, but the docs should say the caller owns input bounding. The fuzz
targets cap HTML at 512 KiB, which is a good internal hint; the public docs can
recommend `io.LimitReader` for untrusted streams and a maximum size for byte
slices. If the library later adds a limit, make it an option with a safe default
rather than a silent truncation.

### 7. Add release and security files before v1

The repository has `LICENSE` and `NOTICE`, which is a good start. Before a v1
release, add:

- `CHANGELOG.md` with user-visible changes and migration notes.
- `SECURITY.md` with a private reporting channel and supported versions.
- `CONTRIBUTING.md` with the check commands (`make check`, `make test-race`,
  `make fuzz`, `make vuln`) and the API-review expectations.
- A `README` compatibility table stating the minimum Go version and the support
  window.

These are conventions, not Go requirements, but they are part of what users
expect from a maintained library.

### 8. Decide the minimum Go version before v1

`go.mod` declares `go 1.26.0`. That is fine for a v0 library that wants the
latest features. Before v1, decide deliberately:

- If broad adoption matters more than 1.27-only features, lower the line to
  `go 1.26.0`, run CI on 1.26.x and 1.27.x, and use per-file `//go:build go1.27`
  for any 1.27-only optimization.
- If 1.27 features are part of the value proposition, keep `1.27.0` and say so in
  the README and release notes.

Either way, run `stdversion` on the minimum toolchain and do not assume
`go mod init` chose the right line.

## How to use the checklist here

The [review checklist](14-checklist.md) is the practical next step. For this
repository, the highest-value items are:

- API: the sealed option set and the `Recipe` presence model (`Missing` plus
  pointer fields) need explicit documentation.
- Errors: separate I/O, parse, and "not found" causes; test `errors.Is` through
  wrapping.
- Testing: keep the fuzz seeds; add option and structured-instruction examples.
- Performance: convert the benchmark to `B.Loop`, report allocations, and record
  a baseline before optimizing.
- Documentation: add the package-level contracts and a changelog/security
  policy before v1.
- Release: decide the `go` line and test it in CI.

None of these observations is a reason to change the API immediately. They are
the questions the guidelines would ask in review. Answer them before the
promise is frozen.
