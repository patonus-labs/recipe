# recipe

`github.com/patonus-labs/recipe` is a parse-only Go port of
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers).

The module implements generic JSON-LD, microdata, OpenGraph, plugin,
normalization, grouping, and notes extraction, plus site-specific scrapers for
the complete recipe-scrapers 15.14.0 host set. The eval harness in
[`eval/`](eval/) captures the pinned Python baseline and compares a Go
candidate against it. Four rcpr extension sites are ported with committed local
fixtures under [`eval/extensions/`](eval/extensions/).

Site metadata lives in [`sites.d/`](sites.d/). Generated aggregates are
`sites.json` and `internal/sites/registry.go`; regenerate them with
`go generate ./internal/sites`.

## Contract

```go
func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error)
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error)
func SupportedHosts() []string
```

See [`docs/specs/2026-12-08-library-design.md`](docs/specs/2026-12-08-library-design.md)
for the full design and the public `Recipe` contract.

## Checks

```sh
make check             # format, tidy, generation, vet, staticcheck, lint,
                        # tests, build, vuln, coverage, eval checks
make test-race         # requires a C toolchain (CI runs this)
make fuzz              # coverage-guided fuzzing, 30s per target
make vuln
make cover-check       # root library statement coverage floor
make eval-cover-check  # eval harness statement coverage floor
make eval-check
make eval-conformance  # strict conformance across ported upstream sites
make eval-extensions   # committed rcpr parser-port fixtures
```

Fuzzing targets and corpus conventions are described in
[`docs/fuzzing.md`](docs/fuzzing.md).

CI runs formatting, tidy, vet, staticcheck, golangci-lint, race tests, and
govulncheck for both modules.

## Performance benchmark

With the eval corpus present, the full-corpus benchmark is opt-in:

```sh
go run ./cmd/perfbench
go run ./cmd/perfbench --rounds 5 --json
```

It benchmarks all 1,132 fixture cases with warmup, reports mean/median/p95/p99
latency, throughput, and per-case allocations. Useful flags include
`--baseline`, `--html-root`, `--host`, `--limit`, `--rounds`, and `--warmup`.
The benchmark measures extraction only; run the eval gate for correctness. The
rcpr extension fixtures have their own benchmark:

```sh
cd eval && go test ./extensions -run '^$' -bench . -benchmem
```

## Status

The recipe-scrapers 15.14.0 migration is complete:

- **647 upstream site classes ported** across **749 hosts**
- **1,132 upstream fixture cases pass** strict comparison with zero critical,
  major, or minor differences
- **4 rcpr extension sites** (aniagotuje.pl, kuchnialidla.pl, zajadam.pl,
  gotujmy.pl) pass **12 committed extension fixtures**
- `MobKitchen` is excluded because upstream has no fixture for it
- 26 documented upstream bugs are preserved for parity

Core library coverage is 82.5%; eval harness coverage is 37.9%.
