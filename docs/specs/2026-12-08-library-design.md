# Go recipe-scrapers port — Library design

Date: 2026-12-08
Status: Draft for review
Companion: `2026-12-08-eval-design.md`

## Goal

Build a standalone Go library, `github.com/patonus-labs/recipe`, that extracts
recipe data from HTML with behavior faithful to the Python
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers) library.

The migration is bug-for-bug. The Go library reproduces the pinned Python
baseline's behavior, including known bugs. The eval harness records Python bugs
in a registry; fixes happen after the site-porting phase.

The library is parse-only. Callers supply HTML and the source URL. It does not
fetch, render JavaScript, manage cookies, or bypass bot protection.

## Decision summary

| Decision | Choice |
|---|---|
| Repository | Standalone module `github.com/patonus-labs/recipe` |
| Eval location | Nested module `eval/` in the same repository |
| Go version | 1.26+ |
| Package | `recipe` |
| HTML parser | `golang.org/x/net/html` |
| CSS selectors | `github.com/PuerkitoBio/goquery`, internal only |
| Public API | Typed `Recipe` result; parse-only entry points |
| Fallback semantics | Python method-override semantics; implemented fields authoritative |
| Migration behavior | Bug-for-bug parity with a pinned Python baseline |
| Bug fixes | Post-port only, driven by the eval bug registry |
| Versioning | v0.x during migration and correctness work; v1 when stable |
| License | MIT, with upstream attribution |

## Scope

In scope:

- Parse HTML bytes or an `io.Reader`.
- Extract schema.org recipe data from JSON-LD and microdata.
- Fill fields from OpenGraph only where Python's plugin does.
- Site-specific extractors keyed by normalized host.
- Normalize text, entities, whitespace, durations, fractions, yields, and URLs.
- Return a typed `Recipe` with missing-field and warning diagnostics.
- Generate site scaffolds, fixtures, and registry entries.

Out of scope for v1:

- HTTP fetching, cookies, redirects, charset detection, and retries.
- JavaScript rendering or bot-protection bypass.
- RDFa extraction.
- A public plugin or middleware API.
- Bug fixes during the porting phase.
- Full parity with every upstream site on day one.
- Logging, metrics, or global state.

## Public API

```go
package recipe

func Scrape(html []byte, sourceURL string, opts ...Option) (*Recipe, error)
func ScrapeReader(r io.Reader, sourceURL string, opts ...Option) (*Recipe, error)
func SupportedHosts() []string
```

`sourceURL` may be empty. An empty URL skips site-specific lookup and runs
generic schema extraction.

### Recipe

```go
type Recipe struct {
    Title        string
    Description  string
    Author       string
    SiteName     string
    Language     string
    Host         string
    SourceURL    string
    CanonicalURL string
    Image        string

    Ingredients  []string
    Instructions []Instruction

    Categories          []string
    Cuisine             string
    Yields              string
    PrepTime            time.Duration
    CookTime            time.Duration
    TotalTime           time.Duration
    Ratings             *Ratings
    Nutrients           map[string]string
    Equipment           []string
    Keywords            []string
    DietaryRestrictions []string
    CookingMethod       string
    Notes               []string

    Missing  []Field
    Warnings []string
}

type Instruction struct {
    Name     string
    Text     string
    ImageURL string
    Kind     InstructionKind
}

type InstructionKind string

const (
    Step InstructionKind = "step"
    Tip  InstructionKind = "tip"
)

type Ratings struct {
    Value float64
    Count int
    Best  float64
}

type Field string

const (
    FieldTitle          Field = "title"
    FieldDescription    Field = "description"
    FieldAuthor         Field = "author"
    FieldSiteName       Field = "site_name"
    FieldLanguage       Field = "language"
    FieldCanonicalURL   Field = "canonical_url"
    FieldImage          Field = "image"
    FieldIngredients    Field = "ingredients"
    FieldInstructions   Field = "instructions"
    FieldCategories     Field = "categories"
    FieldCuisine        Field = "cuisine"
    FieldYields         Field = "yields"
    FieldPrepTime       Field = "prep_time"
    FieldCookTime       Field = "cook_time"
    FieldTotalTime      Field = "total_time"
    FieldRatings        Field = "ratings"
    FieldNutrients      Field = "nutrients"
    FieldEquipment      Field = "equipment"
    FieldKeywords       Field = "keywords"
    FieldDiets          Field = "dietary_restrictions"
    FieldCookingMethod  Field = "cooking_method"
    FieldNotes          Field = "notes"
)
```

### Errors

```go
var (
    ErrInvalidURL      = errors.New("recipe: invalid source URL")
    ErrUnsupportedSite = errors.New("recipe: unsupported site")
    ErrNotFound        = errors.New("recipe: no recipe found")
    ErrIncomplete      = errors.New("recipe: incomplete recipe")
)

type IncompleteError struct {
    Missing []Field
}

func (e *IncompleteError) Error() string
func (e *IncompleteError) Unwrap() error { return ErrIncomplete }
```

Contract:

- `ErrInvalidURL`: the URL is present but unparsable.
- `ErrUnsupportedSite`: `WithSupportedOnly()` is set and the host is not
  registered.
- `ErrNotFound`: no recipe-shaped data exists. Returns `nil, err`.
- `ErrIncomplete`: ingredients or instructions are missing. Returns the partial
  `*Recipe` and an `*IncompleteError`.
- `WithPartial()` suppresses `ErrIncomplete` and returns the partial recipe with
  `Missing` populated.
- `Missing` lists zero-valued fields. `Warnings` lists non-fatal normalization
  issues.
- No panics. No logging.

### Options

```go
type Option func(*config)

func WithBestImage(enabled bool) Option // default true
func WithSupportedOnly() Option         // default false
func WithPartial() Option               // default false
```

Options are additive. New options are new functions.

## Extraction architecture

```
[]byte / io.Reader
      │
      ▼
html.Parse → dom.Document
      │
      ▼
normalize host → registry lookup → site scraper (optional)
      │
      ▼
JSON-LD → microdata
      │
      ▼
fill only fields the site scraper does not implement
      │
      ▼
OpenGraph fill for non-implemented site_name and image
      │
      ▼
normalize text, durations, yields, URLs, fractions
      │
      ▼
validate ingredients and instructions
      │
      ▼
*Recipe
```

The pipeline mirrors upstream's plugin model:

- `SchemaOrgFillPlugin` fills a field only when the scraper method raises
  `NotImplementedError` or `FillPluginException`.
- `OpenGraphFillPlugin` does the same for `site_name` and `image`.
- `StaticValueException` and `FieldNotProvidedByWebsiteException` return
  declared constants.
- An implemented method that returns `None`, an empty list, or raises another
  exception is authoritative; schema does not fill it.

### Implemented-field authority

A field is **implemented** when the Python scraper class, including mixins,
defines the public method below `AbstractScraper`.

The eval baseline captures this set per site:

- For each public method, find the defining class in the MRO.
- Record `implemented: true` and `implemented_by` when a subclass or mixin
  defines it.
- Record `implemented: false` when `AbstractScraper` defines it.
- Record the value or exception.

The Go site scraper declares the same set:

```go
type siteScraper struct {
    host      string
    overrides FieldSet
    // optional field functions
}

var kwestiaSmaku = &siteScraper{
    host:         "kwestiasmaku.com",
    overrides:    fieldSet(FieldImage, FieldIngredients, FieldInstructions),
    image:        dom.Attr(".view-zdjecia li.first img", "src"),
    ingredients:  dom.Texts(".field-name-field-skladniki li"),
    instructions: dom.TextSteps(".field-name-field-przygotowanie li"),
}
```

Pipeline rule:

1. If the site scraper implements a field, use its result, even when empty or
   nil. Do not fill from schema or OpenGraph.
2. If the site scraper does not implement a field, use schema extraction.
3. If schema does not provide a non-implemented field, use OpenGraph for
   `site_name` and `image` only.
4. If the field remains empty, record it in `Missing`.

Static values count as implemented. A field whose implementation raises a
non-`NotImplementedError` exception is also implemented: the Go result is empty
and `Missing`, and schema does not fill it.

This rule is the core of bug-for-bug parity. Without it, Go would fill fields
Python leaves empty and produce constant parity failures.

### Host normalization

`internal/host` lowercases the host, strips a leading `www.`, removes a trailing
dot, drops the port, and handles IDNA. The registry stores bare hosts; `www`
variants do not need duplicate entries.

### Registry and site scrapers

`internal/sites` has one file per site. The registry is generated from
`sites.json`:

```go
// Code generated by scrapergen. DO NOT EDIT.
var registry = map[string]*siteScraper{
    "kwestiasmaku.com": kwestiaSmaku,
    "przepisy.pl":      przepisy,
}
```

No `init()` registration. A site file declares `host`, `overrides`, and optional
field functions. Complex sites use normal Go functions; simple sites use `dom`
helpers.

### Schema extraction

`internal/schema` extracts an internal typed recipe from:

- JSON-LD `Recipe` nodes, including `@graph` and `mainEntity`.
- Microdata `itemscope`/`itemprop` trees.

RDFa is out of scope for v1. OpenGraph is a fill layer, not a standalone recipe
source. `internal/schema` also handles schema variants: string/array fields,
`HowToStep`/`HowToSection`/`HowToTip`, image arrays, legacy `ingredients`,
relative URLs, and entity-decoded text.

### Merge and validation

The internal merge starts with site results for implemented fields. Schema fills
only non-implemented fields. OpenGraph fills `site_name` and `image` only when
not implemented. Normalization runs after merge. Validation requires at least
one ingredient and one instruction unless `WithPartial()` is set.

### Provenance

`internal/extract` records which layer produced each field (`site`, `jsonld`,
`microdata`, `opengraph`). Provenance stays internal. `cmd/scrape` uses it for
debugging; the public `Recipe` exposes only `Missing` and `Warnings`.

## Bug-for-bug policy

The pinned Python baseline is the oracle during migration. The baseline is
defined by a repository commit and a pinned Python environment. The eval spec
defines the capture and comparison.

Rules:

- Every discovered Python bug gets a registry entry with a fixture, field,
  Python value, expected value, severity, and review.
- The Go port reproduces the Python value. If Go diverges, the eval reports a
  failure.
- Bug fixes happen after site porting. The registry is the post-port backlog.
- Go code comments reference the bug ID when reproducing a known bug.
- Only two deviations are allowed during migration: representation
  normalization and parser differences. Both require review and a registry
  entry.
- A Go improvement is a divergence, not a success, until the correctness phase.

The bug registry lives in the eval module; the library spec treats it as an
external input.

## Folder structure

```
.
├── go.mod
├── go.sum
├── LICENSE
├── NOTICE
├── README.md
├── CHANGELOG.md
├── CONTRIBUTING.md
├── SECURITY.md
├── doc.go
├── recipe.go
├── scrape.go
├── errors.go
├── options.go
├── example_test.go
├── internal/
│   ├── dom/
│   ├── host/
│   ├── schema/
│   ├── extract/
│   ├── normalize/
│   ├── sites/
│   └── testutil/
├── cmd/
│   ├── scrapergen/
│   ├── corpus/
│   └── scrape/
├── testdata/
│   └── sites/
├── eval/                 # nested Go module
│   ├── go.mod
│   ├── cmd/eval/
│   ├── internal/
│   ├── manifest/
│   ├── bugs/
│   └── datasets/         # cached, gitignored
└── .github/workflows/
```

The root module is the published library. The `eval` module is not published.
`eval/go.mod` uses `replace github.com/patonus-labs/recipe => ../`.

## Tech stack

| Concern | Choice |
|---|---|
| Go | 1.26+ |
| HTML | `golang.org/x/net/html` |
| Selectors | `github.com/PuerkitoBio/goquery` (internal) |
| JSON-LD | `encoding/json` |
| Microdata | custom walker |
| OpenGraph | custom meta parser |
| Testing | `testing`, golden files, native fuzzing, `go-cmp` (test only) |
| Lint | `gofmt`, `goimports`, `go vet`, `staticcheck`, `golangci-lint` |
| Security | `govulncheck`, fuzz tests |
| Release | semver tags, `gorelease` |

## Code generation

`cmd/scrapergen` takes a host, URL, and saved HTML and produces:

- `internal/sites/<host>.go` with a scaffolded `siteScraper`.
- `testdata/sites/<host>/<name>.html`.
- A golden `Recipe` JSON file.
- A `sites.json` manifest entry.
- A regenerated `registry.go`.

The scaffold includes the `overrides` set from the eval baseline when
available. For sites without a baseline, the set is derived from the Python
class or left empty and marked for manual review.

`cmd/corpus` runs the eval corpus against the ported library for development
checks. The eval module owns the full baseline and parity report.

## Testing

- Unit tests for `internal/dom`, `internal/schema`, `internal/normalize`, and
  `internal/host`.
- Golden tests for curated site fixtures under `testdata/sites`.
- Eval integration: the migration gate runs in the `eval` module; the library
  repo does not commit the full upstream corpus.
- Fuzz targets for JSON-LD, microdata, durations, fractions, and yields.
- `go test -race ./...`.
- Example tests for pkg.go.dev.

## Performance and concurrency

- `Scrape` is stateless and safe for concurrent use.
- Parse once per call. Do not retain documents between calls.
- No global mutable state. Compiled selectors and the registry are immutable.
- Benchmarks cover parse, extract, normalize, and end-to-end paths.
- The eval suite compares p50/p95/p99 latency, allocations, and memory against
  Python.

## Versioning and compatibility

- Start at `v0.1.0` after the core and first site set.
- Keep the public API additive: new fields, functions, and options are
  compatible; signature changes are not.
- Return concrete types, not interfaces.
- Tag the root module. The nested `eval` module is not published.
- Use `gorelease` before a stable release.
- Move to `v1.0.0` after the correctness phase stabilizes the API.

## Licensing

- Library code: MIT.
- Include upstream recipe-scrapers copyright and MIT notice in `NOTICE`.
- Do not commit upstream fixtures to the published module. The eval corpus is
  cached and gitignored; fixtures remain test data under fair use.
- Site scrapers are derivative works of the upstream modules; preserve
  attribution in `NOTICE`.

## Integration with rcpr

The library is a separate module. `rcpr` consumes it through a `replace`
directive during development and a tagged version later.

The integration adapter maps `recipe.Recipe` to the backend's schema JSON or
models. The backend keeps its LLM fallback and validation gate. The library
supplies deterministic extraction only.

## Phasing

1. **Eval foundation**: baseline capture, port manifest, bug registry,
   comparison engine.
2. **Library core**: public API, DOM, schema extraction, normalization, registry,
   golden harness.
3. **First sites**: four `rcpr` domains plus upstream `kwestiasmaku.com` for
   parity.
4. **Site ports**: bug-for-bug, driven by the eval gate.
5. **Post-port correctness**: fix registry bugs, switch the eval to correctness
   mode.
6. **Stable release**: v1 after the API and behavior stabilize.

The eval foundation precedes the library core so every site port has a gate.

## References

- Go module layout: https://go.dev/doc/modules/layout
- Module versioning: https://go.dev/doc/modules/version-numbers
- Module compatibility: https://go.dev/blog/module-compatibility
- Go doc comments: https://go.dev/doc/comment
- Go code review comments: https://go.dev/wiki/CodeReviewComments
- recipe-scrapers: https://github.com/hhursev/recipe-scrapers
- Eval design: `2026-12-08-eval-design.md`
