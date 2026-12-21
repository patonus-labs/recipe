# recipe

`github.com/patonus-labs/recipe` is a parse-only Go port of
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers).

The module implements generic JSON-LD, microdata, OpenGraph, plugin,
normalization, grouping, and notes extraction, plus site-specific scrapers for
the complete recipe-scrapers 15.14.0 host set. The eval harness in
[`eval/`](eval/) captures the pinned Python baseline and compares a Go
candidate against it. Seventy-three rcpr extension sites are ported with
committed local fixtures under [`testdata/sites/`](testdata/sites/) and
[`eval/extensions/`](eval/extensions/).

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
make eval-correctness  # correctness gate with registered bug fixes
make eval-conformance  # bug-aware upstream fixture suite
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

The recipe-scrapers 15.14.0 migration is complete and the gate has moved from
Python parity to correctness:

- **647 upstream site classes ported** across **749 hosts**
- **1,132 upstream fixture cases pass** correctness with the registered bug
  fixes applied
- **26 documented upstream bugs fixed** and gated by `make eval-correctness`
  (see [`docs/correctness-fixes.md`](docs/correctness-fixes.md))
- **73 rcpr extension sites** pass **164 committed extension fixtures**; this
  includes the original five ports (aniagotuje.pl, kuchnialidla.pl, zajadam.pl,
  gotujmy.pl, mojewypieki.com) plus 68 Polish and English-language recipe sites
- `MobKitchen` is excluded because upstream has no fixture for it
- `--mode parity` remains available as a diagnostic comparison, but it is no
  longer the merge gate

The rcpr integration boundary is documented in
[`docs/integration-rcpr.md`](docs/integration-rcpr.md). The typed `Recipe`,
`InstructionsStructured`, and `Categories` are the contract; callers map them
directly to their own models or cache DTO.

Core library coverage is 82.9%; eval harness coverage is 37.1%.
