# Correctness-phase fixes

The library moved from bug-for-bug Python parity to correctness. The bug
registry in `eval/bugs/` is the source of truth: each `fixed` entry carries
`fixes` mappings from case and field to the expected value, and
`make eval-correctness` applies them before comparison.

## Generic fixes

- Zero ratings are absent, and ratings on a 10- or 100-point scale are
  normalized to five points using `bestRating`.
- Negative and malformed negative ISO durations are rejected instead of
  falling through to the time regex.
- Author values are HTML-tag stripped.
- Category lists are deduplicated where a site repeats tags and joined with
  comma-space for the string view.
- Empty keywords/category values remain absent rather than present empty
  strings.
- Best-image selection never returns a junk URL when every candidate is junk;
  favicon, logo, placeholder, and default-image variants are filtered.
- Missing selectors and missing data return absent fields instead of
  exceptions.

## Site-specific fixes

- CookingLight ingredients are a list.
- AberleHome times and ratings return numeric values.
- Argiro and ProjectGezond categories are unique comma-space strings.
- Tofoo yields include the serving unit.
- ReceitasNestleBR zero-star ratings are absent.
- FoodNetwork reads the escaped legacy instruction payload.
- 24Kitchen de-duplicates the two instruction layouts.
- AlbertCz keeps a missing category absent.

## Verification

- `make eval-correctness`: 1,132 / 1,132 cases pass with zero critical, major,
  or minor differences.
- `make eval-conformance`: bug-aware fixture suite passes.
- `make eval-extensions`: 164 / 164 rcpr extension fixtures pass.
- `make cover-check`: 82.9% root coverage.
- `make eval-cover-check`: 37.1% eval coverage.
