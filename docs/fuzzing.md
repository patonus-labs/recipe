# Fuzzing

Fuzzing is a good fit for this library because the hard part is parsing
untrusted bytes. `Scrape` is deterministic, does not perform I/O, and is called
with arbitrary HTML and source URLs. That lets the Go fuzzing engine run tens of
thousands of inputs per second with coverage feedback.

Fixture tests answer "does this known page produce the pinned upstream result?"
Fuzz tests answer a different question: "for any input, does the library keep
its contract?" The two are complementary. Fuzzing is not used to assert exact
recipe fields; it asserts safety and structural properties that must hold for
every input.

## Targets

| Package | Target | Input | Properties |
|---|---|---|---|
| `recipe` | `FuzzScrape` | HTML, source URL, option bits | No panics; known error categories; no partial recipe on non-incomplete errors; sorted unique `Missing`; deterministic output and errors |
| `recipe` | `FuzzScrapeSite` | HTML, registry host index | Runs every registered site scraper, including site-specific schema modes, without panics |
| `internal/schema` | `FuzzParseJSONLD` | HTML, schema mode | JSON-LD `@graph`, `mainEntity`, `ItemList`, CDATA, malformed JSON, wrong types; format/availability consistency; every getter is safe |
| `internal/schema` | `FuzzParseMicrodata` | HTML | Microdata scopes, nested items, prefixes, malformed nesting; every getter is safe |
| `internal/normalize` | `FuzzMinutes` | String | Duration, ISO 8601, unicode fraction, and range parser never panics or returns `ok` with an error |
| `internal/normalize` | `FuzzFraction` | String | Invalid fractions are always `ErrInvalidFraction` |
| `internal/normalize` | `FuzzYields` | String | Every non-empty string yields a non-empty label; only empty input is absent |
| `internal/normalize` | `FuzzString` | Valid UTF-8 string | Entity decoding and tag stripping stay bounded; output is collapsed/trimmed and retains no control whitespace |
| `internal/dom` | `FuzzParseFiltered` | Bytes | Arbitrary bytes parse; comment/style filtering only removes bytes and never reorders them |
| `internal/opengraph` | `FuzzParse` | HTML | First-image accessors agree with the candidate list; `Present` agrees with the getters |
| `internal/host` | `FuzzHost` | URL string | Success returns a hostname; failure is `ErrInvalidURL` |

Targets cap their inputs (512 KiB for HTML and 4 KiB for URL/grammar strings)
so each execution stays fast. Huge-input time and memory behavior is a separate
bounded test concern; fuzzing is optimizing for many varied executions, not
maximum size.

Two adversarial shapes are explicitly seeded and hardened:

- repeated unclosed `<style>` / raw-text tags, which previously made
  `dom.StripInert` rescan the rest of the document for every tag;
- deeply nested HTML entities, which previously made the repeated
  `html.UnescapeString` loops quadratic. Entity decoding now has a fixed pass
  budget; realistic documents need only a few passes.

## Running

The normal test suite runs every seed corpus entry:

```sh
go test ./...
```

Run the coverage-guided engine on every target:

```sh
make fuzz                # 30s per target
FUZZTIME=5m make fuzz    # longer local run
```

Run one target directly:

```sh
go test ./internal/schema -run '^$' -fuzz '^FuzzParseJSONLD$' -fuzztime 2m
```

`-run '^$'` suppresses the ordinary tests in that package. `-fuzz` must match
exactly one target. Go runs one target per `go test` invocation, which is why
the Make target discovers and runs them sequentially. Coverage-guided fuzzing
requires an amd64 or arm64 host.

## Corpus

Small, readable seeds are registered with `f.Add` inside each fuzz test. They
cover JSON-LD, microdata, OpenGraph-only pages, WPRM markup, malformed and
truncated HTML, invalid UTF-8, and the normalizer grammars.

While fuzzing, Go keeps coverage-interesting inputs in
`$(go env GOCACHE)/fuzz`. Those are a local cache and are not committed. If a
target's argument types change, clear the cache with `go clean -fuzzcache`
before running fuzzing again.

When the engine finds a failure it writes the minimized input to
`testdata/fuzz/<Target>/`. That file is a permanent regression test: commit it
with the fix, and `go test ./...` will replay it forever after. Do not delete a
failure corpus entry when fixing a bug.

## Seed corpus in tests

The normal test suite runs every committed seed corpus entry through
`go test ./...`. Coverage-guided fuzzing is explicit and local via
`make fuzz`.

## Seed maintenance

Add a seed when a new parser shape is introduced, for example a new JSON-LD
instruction layout or a new site-specific schema mode. Seeds should stay small
and should be valid Go literals. Large real-world pages belong in the eval
fixture corpus, not in the fuzz seed corpus.
