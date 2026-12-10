# One-field site porting guide

> Status: historical. The recipe-scrapers migration is complete; see the README
> for current status and checks.

This phase ports sites whose upstream class implements exactly one public field
beyond `host`. Work in disjoint shards; do not edit generated files.

## File ownership

For each assigned class:

- create `internal/sites/<snake_case_class>.go`
- optionally create `internal/sites/<snake_case_class>_test.go`
- update only that class's `sites.d/<Class>.json` field `"go_file"`

Do not edit `sites.json`, `internal/sites/registry.go`, `eval/manifest/sites.json`,
`go.mod`, or another agent's files.

## Shape

```go
package sites

var exampleScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return Equipment(ctx)
		},
	},
}
```

The variable name is the lower-camel class name plus `Scraper`:
`KwestiaSmaku` -> `kwestiaSmakuScraper`.

The fragment `go_file` is `internal/sites/<snake_case_class>.go`.
The generator uses this to attach `Scraper` to the host registry.

## Helpers

Import one or more:

```go
import (
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)
```

Available helpers:

- `Equipment(ctx)` — upstream WPRMMixin equipment selection.
- `Texts(ctx, selector)` — normalized list of node texts.
- `Text(ctx, selector)` — normalized first match.
- `Attr(ctx, selector, name)`, `Attrs(...)`.
- `Grouped(ctx, headingSelector, elementSelector)` — schema ingredients + upstream grouping.
- `Minutes(ctx, selector)` — parse minutes.
- `Yields(ctx, selector)` — parse yield.
- `ctx.DOM` — goquery wrapper: `Text`, `Texts`, `Attr`, `Attrs`, `Selection`, `Selections`, `Has`.
- `ctx.Schema` — schema.org document; use for `Ingredients()`, `Author()`, etc.
- `ctx.HTML`, `ctx.URL`, `ctx.OpenGraph`.

Use `normalize.String` for explicit normalization.

## Porting rules

- Read the Python method in
  `eval/datasets/recipe-scrapers-15.14.0/recipe_scrapers/<module>.py`.
- Reproduce its selector and post-processing.
- Use `recipe-eval portcard --class <Class>` for baseline fixtures and values.
- Do not “fix” Python behavior. Preserve quirks.
- If a selector method returns a list, return `[]string`; if it returns a
  string, return `string`.
- If a Python method returns `None` or raises `FieldNotProvidedByWebsiteException`,
  return the equivalent empty/constant behavior.
- If a custom method is too complex for helpers, add a local unexported helper
  in the site file.

## Verification

```sh
gofmt -w internal/sites/<file>.go
go test ./internal/sites
```

Conformance is run by the integrator after all shards regenerate the registry.
