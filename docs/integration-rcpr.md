# Integrating the recipe library with rcpr

The library is parse-only. rcpr keeps fetching, caching, validation, persistence,
and the LLM fallback. The library supplies deterministic extraction and a typed
result.

## Extraction

```go
parsed, err := recipe.Scrape(
    htmlBytes,
    sourceURL,
    recipe.WithSupportedOnly(false), // rcpr imports arbitrary blogs
    recipe.WithBestImage(true),
    recipe.WithRequireComplete(),    // optional: map IncompleteError to the gate
)
```

Use wild mode. The default `WithSupportedOnly(true)` returns
`ErrUnsupportedSite` for domains outside the registry, which is not compatible
with rcpr's arbitrary-blog imports.

## Error mapping

| Library error | rcpr error |
|---|---|
| `recipe.ErrNotFound` | `scraper.ErrSchemaNotFound` |
| `recipe.ErrUnsupportedSite` | should not occur in wild mode |
| `recipe.ErrIncomplete` / `*IncompleteError` | `scraper.ErrIncompleteRecipe` |
| `recipe.ErrInvalidURL` | import URL error |

Keep rcpr's `ScraperRegressionError` for hosts where rcpr has a dedicated
scraper and deterministic extraction unexpectedly fails.

## Direct model path

The typed result is the contract. Do not introduce a second schema.org
serialization in the library: map `Recipe` and `InstructionsStructured` into
rcpr's cache DTO or models. If rcpr needs the existing `RecipeSchema.Content`
shape for compatibility, its adapter can serialize the typed fields itself;
that keeps the cache format owned by rcpr.

| `recipe.Recipe` | rcpr model |
|---|---|
| `Title` | `models.Recipe.Title` |
| `Description` | `models.Recipe.Description` |
| `Image` | `models.Recipe.ImageURL` |
| `Ingredients` | `models.Recipe.Ingredients[].Raw` |
| `InstructionsStructured` | `models.Recipe.Instructions[]` |
| `Categories` | tag names passed to `TagRepository.Resolve` |
| `SourceURL` | `models.Recipe.SourceURL` |
| `Host` | provenance only |

Map structured instructions in order:

```go
for i, step := range parsed.InstructionsStructured {
    kind := models.InstructionKindStep
    if step.Kind == recipe.InstructionKindTip {
        kind = models.InstructionKindTip
    }
    recipe.Instructions = append(recipe.Instructions, models.Instruction{
        StepNumber: i + 1,
        Name:       step.Name,
        Text:       step.Text,
        Kind:       kind,
        ImageURL:   step.ImageURL,
    })
}
```

Use `InstructionsStructured`, not the flat `Instructions` list, when populating
rcpr rows: the flat list is the upstream-compatible view and loses section
boundaries and tip classification. `Categories` is already a list; do not split
`Category` on commas.

## Validation

`Missing` is authoritative for absence. `WithRequireComplete` returns
`*IncompleteError` with the partial recipe when ingredients or instructions are
missing. rcpr can either use that error as its gate or inspect
`len(parsed.Ingredients)` and `len(parsed.Instructions)` directly.

`Scrape` is stateless and safe for concurrent use. It parses the supplied bytes
and performs no I/O.
