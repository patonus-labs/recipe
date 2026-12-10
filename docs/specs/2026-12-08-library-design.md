# Go recipe-scrapers port — Library design

Date: 2026-12-08
Status: Correctness phase (post-migration). The README, pkg.go.dev, and source
are authoritative where implementation details below have drifted.
Companion: `2026-12-08-eval-design.md`
Baseline: recipe-scrapers 15.14.0, commit
`1146a5788f5ee0419569f129ca64f116edce49af`

## Goal

Build a standalone Go library, `github.com/patonus-labs/recipe`, that extracts
recipe data from HTML with behavior faithful to the pinned Python
[recipe-scrapers](https://github.com/hhursev/recipe-scrapers) library.

The migration phase completed bug-for-bug against the pinned Python baseline.
The library is now in the correctness phase: the eval harness's bug registry is
the oracle for registered fixes, and Python remains a diagnostic reference for
fields without a registered bug.

The library is parse-only. Callers supply HTML and the source URL. It does not
fetch, render JavaScript, manage cookies, or bypass bot protection.

## Decision summary

| Decision | Choice |
|---|---|
| Repository | Standalone module `github.com/patonus-labs/recipe` |
| Eval location | Nested module `eval/` in the same repository |
| Go version | 1.26+ |
| Baseline | recipe-scrapers 15.14.0, pinned commit and environment |
| Package | `recipe` |
| HTML parser | `golang.org/x/net/html` |
| CSS selectors | `github.com/PuerkitoBio/goquery`, internal only |
| Public API | Typed `Recipe` result; parse-only entry points |
| Plugin behavior | Full upstream default plugin chain, including best image |
| Fallback semantics | Runtime exception semantics, not static class membership |
| Presence | Explicit `Missing`, derived from final values; empty/zero values mean absent |
| Validation | Opt-in `WithRequireComplete()`; partial results by default |
| Migration behavior | Correctness with the bug registry as the oracle |
| Bug fixes | Active, driven by the eval bug registry |
| Versioning | v0.x during migration and correctness work; v1 when stable |
| License | MIT, with upstream attribution |

## Scope

In scope:

- Parse HTML bytes or an `io.Reader`.
- Extract schema.org recipe data from JSON-LD and microdata.
- Fill fields through the same plugin chain and precedence as upstream.
- Site-specific extractors keyed by the upstream-normalized host.
- Normalize text, entities, whitespace, durations, fractions, yields, and URLs
  per field, matching upstream helper boundaries.
- Reproduce the best-image selection algorithm.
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
- The upstream `links()` field. It is excluded from the baseline method set and
  from the public result. `to_json()` is likewise not ported.

Callers must provide UTF-8 HTML. The eval's encoding cases are scoped to UTF-8
and entities until charset decoding becomes an explicit library option.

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

    Ingredients            []string
    Instructions           []string
    InstructionsStructured []Instruction
    IngredientGroups       []IngredientGroup

    Category            string
    Categories          []string
    Cuisine             string
    Yields              string
    PrepTime            time.Duration
    CookTime            time.Duration
    TotalTime           time.Duration
    RatingValue         *float64
    RatingCount         *int
    Nutrients           map[string]string
    Equipment           []string
    Keywords            []string
    DietaryRestrictions []string
    CookingMethod       string
    Notes               []string

    Missing  []Field
    Warnings []string
}

type IngredientGroup struct {
    Purpose     string
    Ingredients []string
}

type Instruction struct {
    Section  string
    Name     string
    Text     string
    ImageURL string
    Kind     InstructionKind
}

type InstructionKind string

const (
    InstructionKindStep InstructionKind = "step"
    InstructionKindTip  InstructionKind = "tip"
)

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
    FieldCategories     Field = "category"
    FieldCuisine        Field = "cuisine"
    FieldYields         Field = "yields"
    FieldPrepTime       Field = "prep_time"
    FieldCookTime       Field = "cook_time"
    FieldTotalTime      Field = "total_time"
    FieldRatings        Field = "ratings"
    FieldRatingsCount   Field = "ratings_count"
    FieldNutrients      Field = "nutrients"
    FieldEquipment      Field = "equipment"
    FieldKeywords       Field = "keywords"
    FieldDiets          Field = "dietary_restrictions"
    FieldCookingMethod  Field = "cooking_method"
    FieldNotes          Field = "notes"
    FieldIngredientGroups Field = "ingredient_groups"
)
```

`Instructions` mirrors upstream `instructions_list()`: a flat list of lines.
`InstructionsStructured` is the additive view: it preserves section names, step
names, tips, and step images that the flat upstream representation loses.
`Instructions` remains the parity surface; structured parsing never changes it.

`Category` mirrors upstream `category()`, including its comma-joined string
form. `Categories` exposes the underlying list where a source provides one;
a single site-specific string is returned as one element. `RatingValue` and
`RatingCount` are separate because upstream exposes `ratings()` and
`ratings_count()` separately and either may be absent.

`Ingredients` is the flat list. `IngredientGroups` mirrors the public
`ingredient_groups()` method, including its default WPRM/Tasty grouping logic
and its ability to raise when selector counts disagree.

`Notes` mirrors the default `notes()` heuristic. `Equipment` is site-specific
only; upstream's schema layer does not fill it.

### Presence

`Missing` is authoritative and is derived from the final `Recipe` values.

- Empty strings, empty slices/maps, zero durations, and nil rating pointers
  are absent.
- A site scraper returning an empty value with `handled == true` is an
  authoritative empty override; schema fallback does not run and the field is
  reported in `Missing`.
- `Notes` participates in `Missing` when no notes were extracted.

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
- `ErrUnsupportedSite`: supported-only mode is enabled and the host is not
  registered.
- `ErrNotFound`: no recipe-shaped data exists. Returns `nil, err`.
- Partial results are the default. Empty ingredients or instructions do not
  produce an error unless `WithRequireComplete()` is set.
- `ErrIncomplete`: only with `WithRequireComplete()` and missing ingredients or
  instructions. Returns the partial `*Recipe` and an `*IncompleteError`.
- `Missing` lists fields no layer provided. `Warnings` lists non-fatal
  normalization and plugin issues.
- No panics. No logging. Upstream exceptions map to errors or empty fields
  according to the plugin rules below, never to panics.

### Options

```go
type Option func(*config)

func WithBestImage(enabled bool) Option   // default true, matches upstream
func WithSupportedOnly(enabled bool) Option // default true, matches scrape_html
func WithSimpleOpenGraph() Option         // default false
func WithRequireComplete() Option         // default false
```

Options are additive. New options are new functions.

`WithSupportedOnly(true)` matches upstream's default `supported_only=None`
behavior. Wild mode requires `WithSupportedOnly(false)`.

`WithSimpleOpenGraph()` mirrors upstream `simple_opengraph=True` for wild mode:
when schema data is absent, fill `title`, `description`, and `image` from
OpenGraph if any exist.

## Extraction architecture

```
[]byte / io.Reader
      │
      ▼
html.Parse → dom.Document
      │
      ▼
normalize host (Python-compatible) → registry lookup → site scraper (optional)
      │
      ▼
site method or default implementation
      │
      ▼
SchemaOrgFillPlugin
  on NotImplementedError / FillPluginException
      │
      ▼
OpenGraphFillPlugin        site_name, image
      │
      ▼
OpenGraphImageFetchPlugin  image, on any error or empty
      │
      ▼
NormalizeStringPlugin      title
      │
      ▼
HTMLTagStripperPlugin      title, instructions, ingredients
      │
      ▼
StaticValue handling       author, site_name, language, cuisine,
                           cooking_method, total_time, yields
      │
      ▼
BestImagePlugin            image
      │
      ▼
ExceptionHandlingPlugin    only when SUPPRESS_EXCEPTIONS is enabled (off)
      │
      ▼
*Recipe
```

This is the default upstream plugin chain. The order is part of the behavior.
Go implements it internally in `internal/plugins`; it is not a public extension
point.

### Plugin behavior

| Plugin | Methods | Behavior |
|---|---|---|
| `SchemaOrgFillPlugin` | author, site_name, title, category, total_time, yields, image, ingredients, instructions, ratings, links, language, nutrients, cooking_method, cuisine, description, cook_time, prep_time, keywords, ratings_count, dietary_restrictions | Fill on `NotImplementedError` or `FillPluginException`; raise `RecipeSchemaNotFound` when schema data is absent |
| `OpenGraphFillPlugin` | site_name, image | Fill on the same exceptions; OpenGraph is a fallback, not a standalone recipe source |
| `OpenGraphImageFetchPlugin` | image | Catch any error; if the image is empty, use `og:image` |
| `NormalizeStringPlugin` | title | Apply upstream `normalize_string` |
| `HTMLTagStripperPlugin` | title, instructions, ingredients | Strip HTML and double-encoded entities; list-aware |
| `StaticValueExceptionHandlingPlugin` | author, site_name, language, cuisine, cooking_method, total_time, yields | Return the declared constant and record a warning |
| `BestImagePlugin` | image | Rank primary, schema, and OpenGraph/Twitter image candidates when enabled |
| `ExceptionHandlingPlugin` | upstream list | Silence exceptions only when `SUPPRESS_EXCEPTIONS` is enabled; pinned off |

`SchemaOrgFillPlugin` is not a generic "use schema whenever the site field is
empty" rule. It applies only when the site method raised a fillable exception.

### Implemented-field authority

A field is **implemented** when the pinned scraper class, including mixins,
defines the public method below `AbstractScraper`. The baseline records the
defining class and a runtime flag for whether the method raised a fillable
exception.

Rules:

1. An implemented method that **returns** a value, including `None`, `""`, or
   `[]`, is authoritative. Schema and OpenGraph do not fill it. Image is the
   exception: `OpenGraphImageFetchPlugin` and `BestImagePlugin` can replace an
   empty or failed image.
2. An implemented method that raises `NotImplementedError` or
   `FillPluginException` defers to schema, then OpenGraph for `site_name` and
   `image`.
3. An implemented method that raises `StaticValueException` or its
   `FieldNotProvidedByWebsiteException` subclass returns the declared constant
   for the seven static-handled methods. Schema does not fill it.
4. An implemented method that raises another exception is an error unless a
   plugin catches it. Go returns an empty field, records the error in
   `Warnings`, and marks the field as not provided. Schema does not fill it.
5. If a non-implemented field remains empty, record it in `Missing`.

Go site scrapers must be able to signal "not handled on this page" at runtime,
because upstream has conditional `NotImplementedError`. The site scraper
declares its implemented set and each field function returns
`(value, handled, error)`; `handled == false` enters the schema fallback.

Example, corrected against the pinned baseline:

```go
type siteScraper struct {
    host       string
    implements FieldSet
    // optional field functions
}

var kwestiaSmaku = &siteScraper{
    host:       "kwestiasmaku.com",
    implements: fieldSet(
        FieldImage,
        FieldIngredients,
        FieldInstructions,
        FieldYields,
        FieldTotalTime,
    ),
    image:        dom.Attr(".view-zdjecia li.first img", "src"),
    ingredients:  dom.Texts(".field-name-field-skladniki li"),
    instructions: dom.TextSteps(".field-name-field-przygotowanie li"),
    yields:       kwestiaYields,
    totalTime:    staticDuration(0), // FieldNotProvidedByWebsiteException(None)
}
```

The eval manifest and `cmd/scrapergen` derive this set from the baseline; they
do not hand-maintain it.

### Extension sites

Hosts outside the pinned upstream host set can be registered as extension
sites. Their fragments set `"python_module": "rcpr"` and may set
`"skip_best_image": true` when the upstream best-image plugin would select a
different image than the site's own parser. Extension fixtures live under
`testdata/sites/` and are gated by `eval/extensions/`; they do not affect the
upstream parity gate.

### Best image

When enabled (default), image selection matches upstream:

1. Collect the primary image (site or filled), schema image(s), and
   OpenGraph/Twitter images, including width/height metadata.
2. Resolve relative and protocol-relative URLs against the source URL.
3. Discard data URLs, invalid URLs, and junk URLs matching upstream's
   favicon/icon/logo pattern.
4. Score by area (dimensions or dimensions embedded in the URL), source
   priority (`primary` > `schema` > `opengraph`/`twitter`), HTTPS, and first
   seen order.
5. Return the best candidate, or the original image if no candidate wins.

`WithBestImage(false)` disables the plugin and returns the primary result.

### Host normalization

`internal/host` reproduces upstream `get_host_name`:

- replace the literal `://www.` with `://`
- parse with the same host/path/query shape
- drop the port
- preserve case, trailing dots, and IDNA input
- do not lowercase, strip trailing dots, or normalize IDNA

This is deliberately bug-for-bug. The registry keys are bare lowercase hosts
as upstream defines them. A host that upstream fails to match must also fail in
Go. `SupportedHosts` returns a sorted copy.

### Registry and site scrapers

`internal/sites` has implementation files for custom site classes plus a
generated registry. `sites.d/` fragments are the source of truth; `sites.json`
and the registry are generated aggregates:

```go
// Code generated by scrapergen. DO NOT EDIT.
var Registry = map[string]Site{
    "kwestiasmaku.com": {Hosts: []string{"kwestiasmaku.com"}, Scraper: kwestiaSmakuScraper},
    "przepisy.pl":      {Hosts: []string{"przepisy.pl"}, Scraper: przepisyScraper},
}
```

No `init()` registration. A `Site` declares host metadata and an optional
`*Scraper`; complex sites use normal Go functions and simple sites use `dom`
helpers. The eval manifest is a separately validated gated projection.

### Schema extraction

`internal/schema` extracts an internal typed recipe from:

- JSON-LD `Recipe` nodes, including one-level `@graph` and `mainEntity` on a
  `WebPage`, with a schema.org `@context`.
- Microdata `itemscope`/`itemprop` trees.

RDFa is out of scope. OpenGraph is a plugin fallback, not a standalone recipe
source. The parser follows `extruct`'s `uniform=True` shape.

The field set mirrors the pinned `SchemaOrg` class:

- site_name from `WebSite`
- language from `inLanguage`/`language`
- title, category (comma-joined list), author (including `Person` references),
  total/cook/prep times, yields, image, ingredients, nutrients, instructions,
  ratings, ratings_count (including `reviewCount`), cuisine, description,
  cooking_method, keywords, dietary_restrictions
- no best rating, equipment, notes, ingredient groups, or links
- relative image URLs return `""` from the schema layer; the best-image plugin
  may still resolve a primary or OpenGraph candidate
- `HowToStep` and `HowToSection` are flattened; section names become lines;
  `HowToTip` is preserved in `InstructionsStructured` while the flat list keeps
  the upstream-compatible text
- array/string variants, `PropertyValue` ingredients, image arrays/dicts,
  legacy `ingredients`, entity-decoded text, and the upstream duration/yield
  helpers

The eval compares schema-derived values against Python, not against schema.org
ideals.

### Normalization and merge

Normalization is per field and per source, not a global post-processing pass:

- title: `normalize_string` + HTML tag strip
- ingredients: HTML tag strip; site helpers and schema helpers normalize
- instructions: HTML tag strip; schema joins and normalizes per step
- description, author, cuisine, cooking_method, keywords,
  dietary_restrictions: schema helpers
- durations: upstream `get_minutes`
- yields: upstream `get_yields`
- URLs: image candidate resolution and URL normalization only where upstream
  does it

The merge starts with the site method result. Schema and OpenGraph fill only
through the plugin rules above. Validation for completeness is opt-in.

### Provenance

The extraction pipeline tracks the effective field values internally; the
public `Recipe` exposes only `Missing` and `Warnings`. There is no public
provenance or debugging command.

## Correctness policy

The pinned Python baseline defined the migration. The bug registry now defines
the expected value for every registered fix; Python remains a diagnostic
reference for fields without a registered bug.

Rules:

- Every discovered Python bug has a registry entry with a fixture, field,
  Python value, expected value, severity, and review.
- A fixed entry has one `fixes` entry per case and field. `expected_value`
  replaces the Python value in correctness mode; `null` means the field is
  absent.
- Go implementations no longer reproduce a registered bug once its status is
  `fixed`.
- Non-bug fields continue to use the Python baseline as the regression
  reference. `--mode parity` reports the raw Python comparison for diagnostics.
- Go improvements are expected in the correctness phase and are captured in
  the registry rather than treated as failures.
- The bug registry lives in the eval module; the library spec treats it as an
  external input.

### rcpr integration contract

`Recipe` is the integration boundary. `InstructionsStructured` preserves step
names, sections, tips, and step images; `Categories` preserves the tag list;
`SourceURL`, `Host`, `Image`, `Ingredients`, `Warnings`, and `Missing` cover
the import metadata. The typed result is the integration boundary; callers own
their own cache/serialization format.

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
│   ├── bestimage/
│   ├── dom/
│   ├── grouping/
│   ├── host/
│   ├── instruction/
│   ├── normalize/
│   ├── notes/
│   ├── opengraph/
│   ├── plugins/
│   ├── schema/
│   └── sites/
├── cmd/
│   ├── perfbench/
│   └── scrapergen/
├── testdata/
│   └── sites/           # committed reviewed extension fixtures
├── sites.json
├── eval/                # nested Go module
│   ├── go.mod
│   ├── cmd/eval/
│   ├── cmd/candidate/
│   ├── internal/
│   ├── conformance/
│   ├── extensions/      # rcpr extension tests and manifest
│   ├── baseline/
│   ├── manifest/
│   ├── bugs/
│   └── datasets/        # cached, gitignored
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
| Testing | `testing`, golden files, native fuzzing |
| Lint | `gofmt`, `goimports`, `go vet`, `staticcheck`, `golangci-lint` |
| Security | `govulncheck`, fuzz tests |
| Release | semver tags, `gorelease` |

## Code generation

`cmd/scrapergen` reads `sites.d/` fragments and produces:

- `internal/sites/registry.go` for host lookup.
- `sites.json` as the generated aggregate.
- Optional `scaffold --class` source files and `check` validation for new
  ports.

The scaffold includes the implemented set and runtime fill behavior from the
eval baseline. For sites without a baseline, the set is derived from the Python
class and marked for manual review.

The nested eval module owns the corpus, baseline, correctness report, and
conformance harness; there is no separate root `cmd/corpus`.

## Testing

- Unit tests for `internal/dom`, `internal/plugins`, `internal/schema`,
  `internal/normalize`, and `internal/host`.
- Plugin-order conformance tests for every default plugin.
- Golden tests for curated site fixtures under `testdata/sites`; the rcpr
  parser ports run through `eval/extensions`.
- Eval integration: the migration gate runs in the `eval` module; the library
  repo does not commit the full upstream corpus.
- Fuzz targets for JSON-LD, microdata, durations, fractions, yields, and
  malformed HTML. See `docs/fuzzing.md` for the implemented targets and corpus
  workflow.
- `go test -race ./...`.
- Example tests for pkg.go.dev.

## Performance and concurrency

- `Scrape` is stateless and safe for concurrent use.
- Parse once per call. Do not retain documents between calls.
- No global mutable state. Compiled selectors and the registry are immutable.
- Benchmarks cover parse, extract, plugins, normalize, and end-to-end paths.
- The eval suite compares p50/p95/p99 latency, allocations, and memory against
  Python where meaningful. Go allocation budgets are separate from Python
  comparisons.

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
- Do not commit upstream corpus HTML or upstream expected JSON to the published
  module. The eval corpus is cached, pinned by hash, and gitignored.
- Committed `testdata/sites` fixtures must be synthetic, minimal, or reviewed
  for distribution. They are not a copy of the upstream corpus.
- Site scrapers are derivative works of the upstream modules; preserve
  attribution in `NOTICE`.

## Integration with rcpr

The library is a separate module. `rcpr` consumes it through a `replace`
directive during development and a tagged version later.

The integration adapter maps `recipe.Recipe` to the backend's schema JSON or
models. `InstructionsStructured` and `Categories` provide the structured model
path. The backend keeps its LLM fallback, cache format, and validation gate. The
library supplies deterministic extraction only.

Four rcpr-only hosts are registered as extension sites:
aniagotuje.pl, kuchnialidla.pl, zajadam.pl, and gotujmy.pl. kwestiasmaku.com
remains an upstream site. The extension gate is `make eval-extensions`.

## Phasing

1. **Eval foundation**: baseline capture, port manifest, bug registry,
   comparison engine.
2. **Library core**: public API, DOM, plugins, schema extraction,
   normalization, registry, golden harness.
3. **First sites**: four `rcpr` domains plus upstream `kwestiasmaku.com` for
   parity.
4. **Site ports**: completed; correctness fixes are driven by the bug registry.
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
- Pinned baseline: https://github.com/hhursev/recipe-scrapers/tree/15.14.0
- Eval design: `2026-12-08-eval-design.md`
