# recipe

`github.com/patonus-labs/recipe` is a parse-only Go port of
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers).

The module currently contains the public contract only. `Scrape` and
`ScrapeReader` return `ErrNotFound` until the extraction pipeline and site
scrapers are implemented. The eval harness in [`eval/`](eval/) captures the
pinned Python baseline and compares a Go candidate against it.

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
make check      # format, tidy, vet, staticcheck, lint, tests, build
make test-race  # requires a C toolchain (CI runs this)
make vuln
make eval-check
```

CI runs formatting, tidy, vet, staticcheck, golangci-lint, race tests, and
govulncheck for both modules.

## Status

Skeleton. No extraction logic, site scrapers, registry, or plugin pipeline is
implemented yet.
