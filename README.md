# recipe

`github.com/patonus-labs/recipe` is a parse-only Go port of
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers).

The module currently implements generic JSON-LD, microdata, OpenGraph,
plugin, normalization, grouping, and notes extraction. Site-specific scrapers
are being ported in phases. The eval harness in [`eval/`](eval/) captures the
pinned Python baseline and compares a Go candidate against it.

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
make vuln
make cover-check       # root library statement coverage floor
make eval-cover-check  # eval harness statement coverage floor
make eval-check
make eval-conformance  # red until the corresponding sites are ported
```

CI runs formatting, tidy, vet, staticcheck, golangci-lint, race tests, and
govulncheck for both modules.

## Status

Phase 1 core extraction is implemented. Site-specific scrapers and the
remaining schema/plugin quirks are next.
