# recipe

`github.com/patonus-labs/recipe` is a parse-only Go port of
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers).

The module implements generic JSON-LD, microdata, OpenGraph, plugin,
normalization, grouping, and notes extraction, plus site-specific scrapers for
the recipe-scrapers 15.14.0 host set. It does not fetch pages, render
JavaScript, manage cookies, or bypass bot protection.

The eval harness in [`eval/`](eval/) captures the pinned Python baseline and
compares a Go candidate against it. Four rcpr extension sites are ported with
committed fixtures under [`testdata/sites/`](testdata/sites/).

## Install

```sh
go get github.com/patonus-labs/recipe@latest
```

Requires Go 1.26 or newer. The module is currently v0; its public API may change
before v1.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/patonus-labs/recipe"
)

func main() {
	html := []byte(`<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Pancakes",
 "recipeIngredient":["1 cup flour","1 egg"],"recipeInstructions":["Mix.","Cook."]}
</script></head></html>`)

	r, err := recipe.Scrape(html, "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(r.Title)
	fmt.Println(r.Ingredients)
}
```

`ScrapeReader` accepts an `io.Reader`; it reads to EOF, does not close the
reader, and applies the same 10 MiB default input limit. Use
`WithMaxInputBytes` to change the limit or bind untrusted readers yourself.
`SupportedHosts` returns every registered host as a caller-owned sorted copy.

## API

See <https://pkg.go.dev/github.com/patonus-labs/recipe> for the API reference.
`Recipe`, `InstructionsStructured`, and `Categories` are the typed integration
contract; callers map them to their own models or cache DTOs.

Site metadata lives in [`sites.d/`](sites.d/). Generated aggregates are
`sites.json` and `internal/sites/registry.go`; regenerate them with
`go generate ./internal/sites`.

## Compatibility

- **Go:** 1.26+; CI tests 1.26.x and 1.27.x on Linux, macOS, and Windows.
- **Status:** v0.1.x, not yet a v1 stability promise.
- **Platforms:** pure Go; no `_GOOS`/`_GOARCH` files or cgo requirement.
- **Versioning:** additive API changes are minor; behavior changes are called
  out in [`CHANGELOG.md`](CHANGELOG.md).

The Go library-author guidelines used in this repository are in
[`docs/go-guidelines/`](docs/go-guidelines/README.md).

## Security

The library treats HTML as untrusted. Input is size-limited by default and the
package performs no network access. Report vulnerabilities privately using the
process in [`SECURITY.md`](SECURITY.md), not a public issue.

## Development

```sh
make check             # format, tidy, generation, vet, staticcheck, lint,
                        # tests, build, vuln, coverage, eval checks
make test-race         # requires a C toolchain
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
[`docs/fuzzing.md`](docs/fuzzing.md). CI runs formatting, tidy, vet,
staticcheck, golangci-lint, full tests, full race tests, a fuzz smoke run, and
govulncheck for both modules. See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the
review expectations.

## Performance benchmark

With the eval corpus present, the full-corpus benchmark is opt-in:

```sh
go run ./cmd/perfbench
go run ./cmd/perfbench --rounds 10 --warmup 1 --json
```

It benchmarks all 1,132 fixture cases with warmup and reports
mean/median/p95/p99 latency, throughput, and per-case allocations. Useful flags
include `--baseline`, `--html-root`, `--host`, `--limit`, `--rounds`, and
`--warmup`. The benchmark measures extraction only; run the eval gate for
correctness. The rcpr extension fixtures have their own benchmark:

```sh
cd eval && go test ./extensions -run '^$' -bench . -benchmem
```

## Status

The recipe-scrapers 15.14.0 migration is complete and the gate has moved from
Python parity to correctness:

- **647 upstream site classes gated** across **749 upstream hosts**; the
  registry exposes **758 registered hosts** including extension aliases.
- **1,132 upstream fixture cases pass** correctness with the registered bug
  fixes applied.
- **26 documented upstream bugs fixed** and gated by `make eval-correctness`
  (see [`docs/correctness-fixes.md`](docs/correctness-fixes.md)).
- **4 rcpr extension sites** (aniagotuje.pl, kuchnialidla.pl, zajadam.pl,
  gotujmy.pl) pass **12 committed extension fixtures**.
- `MobKitchen` is registered but excluded from the correctness gate because
  upstream has no fixture for it.
- `--mode parity` remains available as a diagnostic comparison, but it is no
  longer the merge gate.

The rcpr integration boundary is documented in
[`docs/integration-rcpr.md`](docs/integration-rcpr.md). Core library coverage is 84.2%; eval harness coverage is 39.5% with the eval corpus present.

## License

MIT. See [`LICENSE`](LICENSE); upstream attribution is in [`NOTICE`](NOTICE).
