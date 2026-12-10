# Go recipe-scrapers port — Migration eval design

> Status: historical design notes. The current CLI is documented in
> [`eval/README.md`](../eval/README.md) and `go run ./cmd/eval --help`.

Date: 2026-12-08
Status: Correctness phase active (post-migration)
Companion: `2026-12-08-library-design.md`
Baseline: recipe-scrapers 15.14.0, commit
`1146a5788f5ee0419569f129ca64f116edce49af`

## Goal

Provide a migration harness that compares the Go port against a pinned Python
recipe-scrapers baseline. The harness supports partial ports: only sites marked
`ported` are gated on strict parity. Unported sites are measured through generic
fallback and tracked as migration backlog.

The harness records Python bugs. The migration phase reproduced them bug-for-bug;
the correctness phase now uses the registry expected values as the oracle.

## Non-goals

- Absolute correctness against human ground truth during the porting phase.
- Production traffic evaluation in phase 1.
- Replacing the library's unit tests or fuzz tests.
- Requiring the full corpus to run.
- Treating Python as correct. Python is the reference behavior.

## Decision summary

| Decision | Choice |
|---|---|
| Baseline | recipe-scrapers 15.14.0, pinned environment and commit |
| Candidate | Go library, same fixtures |
| Default mode | `correctness` after migration; `parity` remains diagnostic |
| Correctness mode | Bug registry expected values, with non-bug parity as regression |
| Unit of progress | Site, not page |
| Partial-port support | Port manifest states |
| Bug tracking | Machine-readable registry with reproduction fixtures |
| Corpus | Upstream fixtures, pinned, cached, not committed |
| Harness location | Nested Go module `eval/` in the library repo |
| CLI binary | `recipe-eval` (never `eval`, which is a shell builtin) |
| CI gate | Ported sites only, plus known-bug reproduction and zero undocumented divergences |

## Pinned baseline

The baseline is fixed in `eval/baseline/upstream.lock`:

- repository: `hhursev/recipe-scrapers`
- version: `15.14.0`
- commit: `1146a5788f5ee0419569f129ca64f116edce49af`
- Python version, dependency lock, and container image digest
- plugin settings: `PLUGINS` default stack, `BEST_IMAGE_SELECTION=True`,
  `SUPPRESS_EXCEPTIONS=False`
- fixture revision: the same commit

No capture runs without a complete lock. Updating the lock is a reviewed
change.

## Two-phase model

### Phase A: parity (completed migration)

The migration phase is complete. Its rules are retained for historical context.

- Oracle: pinned Python baseline.
- Gate: Go output matches Python at the canonical comparison tier, including
  known Python bugs.
- Human gold: used only to discover Python bugs; it does not gate the port.
- Bug fixes: not allowed. A fix is a parity failure.
- Allowed deviations: representation normalization, parser differences, and
  environment-specific behavior, all reviewed and recorded.

### Phase B: correctness (active)

- Oracle: the bug registry's expected values, with human review.
- Gate: fixed bugs stay fixed; non-bug parity remains a regression check.
- Bug fixes: expected. Each fix updates the registry and adds a correctness
  test.
- Python remains a reference for fields not affected by a fix.
- The default mode is `correctness`. `--mode parity` is a diagnostic view.

## Inputs

1. **Pinned Python baseline** — commit, Python, dependencies, plugin settings,
   container digest.
2. **Port manifest** — per-site migration state and metadata.
3. **Go candidate** — the library working tree, imported by the eval module.
4. **Corpus** — upstream fixtures (`tests/test_data/<domain>/*.testhtml` and
   `*.json`), cached locally, pinned by hash, never committed.

## Corpus and splits

| Dataset | Purpose | Notes |
|---|---|---|
| Parity corpus | Go vs Python on all upstream fixtures | Counts are reported from the pinned corpus, not hard-coded |
| Gold corpus | Bug discovery and post-port correctness | 150–300 pages initially; power-limited, see statistics |
| Negative corpus | Page-level false positives | Index pages, blog posts, product pages, 404s |
| Edge-case corpus | Parser and normalization cases | `HowToSection`, `HowToTip`, arrays, entities, UTF-8 boundaries |
| Metamorphic corpus | Invariance under benign mutations | Generated from fixtures |
| Unseen-site holdout | Generic fallback quality | Domains outside the registry |
| Temporal corpus | Drift detection | Repeated snapshots of the same sites |
| Production shadow | Real distribution after phase 1 | Privacy-reviewed, redacted |

Split rules:

- Split by domain, not by page.
- Keep a final holdout.
- Stratify by site type, language, page size, and recipe complexity.
- Do not tune thresholds on the holdout.

The upstream corpus is cached under `eval/datasets/` and gitignored. The fixture
lock records the upstream revision and per-file hashes. Per-site committed
fixtures, if any, are synthetic or reviewed and are not a copy of the upstream
corpus.

## Baseline capture

The Python runner:

- runs in a pinned container or virtual environment
- loads HTML and URL from JSONL
- constructs each scraper with `supported_only=False`, matching wild-mode
  evaluation, while supported domains still route to their site class
- captures the implemented-field set **before** the first instantiation,
  because upstream plugins mutate class attributes during `__init__`
- calls each public method individually, catching exceptions
- records `implemented`, `implemented_by`, `value`, `error_type`,
  `error_message`, `duration`, `filled_by` when available, and warnings
- records `schema_present`, `opengraph_present`, and the pinned settings
- never relies on `to_json()` alone

The public method set mirrors `recipe_scrapers._utils.get_abstract_methods()`:
all public `AbstractScraper` methods except `links` and `to_json`, plus `host`.
Calling `links()` is explicitly out of scope.

### Implemented-field detection

For each public method, before any plugin wrapper is installed:

- inspect the scraper class MRO with `inspect.getattr_static`
- if `AbstractScraper` defines the method, mark `implemented: false`
- if a subclass or mixin defines it, mark `implemented: true` and record
  `implemented_by`
- handle classmethods such as `host` and mixins such as `WPRMMixin`
- record runtime `NotImplementedError` separately from other exceptions

The implementation set is captured once per class and cached. This is necessary
because upstream's plugin installation writes wrappers into the subclass
`__dict__`; an MRO inspection after instantiation would attribute every method
to the site class.

### Baseline output

```json
{
  "case_id": "kwestiasmaku.com/recipe-1",
  "host": "kwestiasmaku.com",
  "url": "https://www.kwestiasmaku.com/przepis/...",
  "python": {
    "version": "3.14.4",
    "library_version": "15.14.0",
    "library_commit": "1146a5788f5ee0419569f129ca64f116edce49af",
    "environment": "eval/baseline/python.lock"
  },
  "settings": {
    "best_image_selection": true,
    "suppress_exceptions": false
  },
  "schema_present": true,
  "opengraph_present": true,
  "fields": {
    "title": {
      "implemented": false,
      "value": "...",
      "error": null,
      "duration_ms": 0.1
    },
    "ingredients": {
      "implemented": true,
      "implemented_by": "KwestiaSmaku",
      "value": ["..."],
      "error": null,
      "duration_ms": 0.2
    }
  }
}
```

Also capture the upstream expected JSON and compare it with the live Python
output. A mismatch flags stale fixtures. Do not use the expected JSON as the
oracle; the live baseline is the oracle.

## Port manifest

```json
{
  "upstream": {
    "repo": "hhursev/recipe-scrapers",
    "commit": "1146a5788f5ee0419569f129ca64f116edce49af",
    "version": "15.14.0"
  },
  "sites": [
    {
      "hosts": ["kwestiasmaku.com"],
      "python_class": "KwestiaSmaku",
      "python_module": "recipe_scrapers.kwestiasmaku",
      "fixtures": ["tests/test_data/kwestiasmaku.com/..."],
      "go_file": "internal/sites/kwestiasmaku.go",
      "status": "ported",
      "implemented_fields": [
        "image",
        "ingredients",
        "instructions",
        "total_time",
        "yields"
      ],
      "known_bugs": ["PYBUG-0001"],
      "exceptions": [],
      "owner": "...",
      "ported_at": "...",
      "verified_at": "..."
    }
  ]
}
```

Statuses:

- `not_started`: no Go site scraper; generic fallback only.
- `in_progress`: Go site scraper exists but does not pass all fixtures.
- `ported`: passes its fixture set at thresholds.
- `verified`: ported, reviewed, and covered by edge cases.
- `excluded`: intentionally not ported, with a reason and review.

Validation:

- every upstream host in `SCRAPERS` has an entry, including aliases
- every entry has a valid status
- `ported` and `verified` entries have a Go file and fixture set
- `implemented_fields` is generated from the baseline, not hand-written
- `known_bugs` reference existing registry entries
- `excluded` entries have a reason and review

The manifest stores status and ownership. `sites.json` in the root module stores
the host-to-Go-file mapping. A generator keeps them in sync; R14/R15 validate.

## Bug registry

```json
{
  "id": "PYBUG-0001",
  "site": "example.com",
  "python_class": "Example",
  "fixture": "tests/test_data/example.com/recipe-1.testhtml",
  "url": "https://example.com/recipe-1",
  "field": "ingredients",
  "python_value": ["1 cup flour", "2 eggs"],
  "expected_value": ["1 cup flour", "2 large eggs"],
  "kind": "wrong_value",
  "severity": "major",
  "evidence": "Visible page says '2 large eggs'; Python truncates 'large'.",
  "discovered_by": "human-review",
  "discovered_at": "2026-12-08",
  "upstream_issue": "...",
  "baseline_commit": "1146a5788f5ee0419569f129ca64f116edce49af",
  "port_status": "must_reproduce",
  "post_port_action": "fix_in_go"
}
```

Statuses:

- `must_reproduce`: legacy migration status; Go must match Python's buggy output.
- `reproduced`: legacy migration status; verified.
- `diverged`: Go differs; requires review.
- `pending_site`: site not yet ported.
- `env_specific`: parser or environment difference; reviewed.
- `fixed`: correctness phase fix; requires a `fixes` array.
- `wontfix`: reviewed, intentional.

A `fixes` entry is `{case_id, field, expected_value}`. In correctness mode the
expected value replaces the Python value for that case and field; `null`
means the field is absent.

Rules:

- Every discovered bug gets an entry and a fixture.
- During migration Go reproduced the Python value; after a `fixed` entry the
  expected value is authoritative.
- No silent exceptions. A divergence is a failure unless it is a reviewed
  allowed deviation.
- Code comments reference the bug ID.
- Correctness fixes update the entry with `fixes` and add a correctness test.
- A bug may affect multiple fixtures; use an explicit `fixes` list.

Discovery sources:

- human review of stratified samples
- upstream issue tracker
- heuristic flags: empty ingredients, one step on a long page, duplicate steps,
  logo image, numeric or time inconsistencies
- existing `rcpr` parser fixes
- LLM judge on a sample, confirmed by a human

## Comparison engine

### Field adapters

| Field kind | Adapter |
|---|---|
| string | normalize → exact → fuzzy → token F1 |
| list | normalize → one-to-one match → set P/R/F1 → order |
| time | minutes, tolerance ±1 |
| URL | resolve, normalize scheme/host/path/query |
| map | key-by-key normalized match |
| ingredient groups | group-name normalized match, then ingredient list adapter |
| error | success/failure and category |

### Field source and presence

The candidate result carries internal provenance. The comparator uses it only
for debugging and classification.

- `Missing` on the Go side and `None`/empty/exception on the Python side define
  presence.
- Representation normalization such as `time.Duration` vs minutes is allowed.
- `instructions_list` is the canonical instruction representation. Go
  `Instructions` maps one-to-one to it.
- `ingredient_groups` maps to the upstream dataclass list, including purpose.
- `ratings_count` maps to `Recipe.RatingCount`; `ratings` maps to
  `Recipe.RatingValue`. They are compared separately.

### Normalization tiers

- **Raw**: exact value.
- **Light**: trim, whitespace, entities, Unicode NFC.
- **Heavy**: casefold, punctuation, number/fraction parsing.
- **Semantic**: fuzzy or human review.

Report all tiers. Gate on light and heavy, except known representation adapters.

### Matching

- Strings: normalized equality, fuzzy threshold, token F1.
- Lists: one-to-one maximum matching (Hungarian or deterministic greedy) after
  normalization; set precision, recall, and F1.
- Instructions: compare `instructions_list`, joined text, step count, and
  alignment.
- Times: convert to minutes; tolerance ±1.
- URLs: normalize before comparison; image CDN parameters may differ.
- Errors: compare presence or absence and category, not messages.
- Groups: purpose normalized; ingredients matched one-to-one.

### Diff taxonomy

`equal`, `equal_normalized`, `equal_heavy`, `semantic_equal`,
`formatting_only`, `ordering_only`, `segmentation_only`, `go_missing`,
`go_extra`, `go_wrong`, `python_missing`, `python_extra`, `python_wrong`,
`both_wrong`, `error_difference`, `timeout`, `panic`.

Severity:

- critical: ingredients or instructions wrong
- major: title, image, or core metadata wrong
- minor: formatting or optional field

### Fixture and site gates

A fixture passes when:

- there is no panic, timeout, or undocumented error-category difference
- every core field (title, ingredients, instructions, image) passes its field
  threshold
- every compared metadata field passes its threshold or has a reviewed
  exception
- every registered bug for the fixture is reproduced

A site is `ported` only when every fixture passes. The initial thresholds are
stored in `eval/configs/thresholds.yaml`; changing one requires review.

## Eval catalog

Scope: **P** = ported sites, **U** = unported or fallback, **A** = all,
**M** = manifest or workflow. Speed IDs `P1`–`P20` are historical and distinct
from the scope letter `P`.

### Priority tiers

The catalog is broader than the merge gate. Only P0 evals block a PR:

- M5, M6, M7
- S1, S2, S5, S7, S14, S15, S16, S18
- G1, G2, G4, G8
- R3, R4, R6, R11, R14, R15
- B9, B10, B13
- Q9, Q10, Q12

P1 evals run nightly or on release. P2 evals are reports only. Q11 checks that
every P0 eval is present and wired.

### M. Migration coverage and readiness

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| M1 | Site coverage | Ported sites / upstream sites | Report; gate on target | M |
| M2 | Fixture coverage | Fixtures for ported sites / all upstream fixtures | Report | M |
| M3 | Field coverage | Python methods implemented in Go / total | Report | M |
| M4 | Traffic-weighted coverage | Ported sites weighted by import volume | Report | M |
| M5 | Manifest consistency | Every upstream site mapped; no dangling entries | Must be valid | M |
| M6 | Readiness rate | Ported sites with all fixtures passing | 100% | P |
| M7 | Excluded-site accounting | Every `excluded` site has a reason and review | 100% | M |
| M8 | Upstream drift | Ported sites whose Python module changed since port | Report; flag stale | M |
| M9 | Feature dependency coverage | Sites needing unimplemented features | Report | M |
| M10 | Port velocity | Sites moved to `ported` per week | Report | M |
| M11 | Rework rate | Sites reopened after `ported` | Report | M |
| M12 | Fixture freshness | Fixtures refreshed within the pinned baseline | Report | M |
| M13 | Codegen coverage | Generated vs hand-written scaffolds | Report | M |
| M14 | Backlog ranking | `not_started` sites ranked by fixtures or traffic | Report | M |
| M15 | Site isolation | Adding a site does not change other sites | 100% | A |

### S. Ported-site parity

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| S1 | Core-field parity | Title, ingredients, instructions, image | Threshold on every fixture | P |
| S2 | All-field parity | Every comparable field | Threshold or reviewed exception | P |
| S3 | Exact match rate | Raw equality per field | Report | P |
| S4 | Normalized match rate | Light and heavy normalization | Threshold | P |
| S5 | Fuzzy match rate | Similarity at threshold | Threshold | P |
| S6 | Presence parity | Non-empty in Go equals non-empty in Python | Threshold | P |
| S7 | Error parity | Both succeed or both return no recipe | Threshold | P |
| S8 | Image parity | Same image after URL normalization | Threshold | P |
| S9 | Time and yield parity | Minutes within ±1; normalized yields | Threshold | P |
| S10 | Ingredient-group parity | Groups and names | Threshold | P |
| S11 | Instruction parity | `instructions_list` values, order, count | Threshold | P |
| S12 | Language and canonical parity | Language code and canonical URL | Threshold | P |
| S13 | Extended-field parity | Ratings, nutrients, equipment, keywords, diets, notes | Threshold or exception | P |
| S14 | Site pass/fail | All fixtures for the site pass | Must pass | P |
| S15 | Divergence severity | Critical, major, and minor diffs | Zero critical | P |
| S16 | Determinism | Repeated runs produce identical output | 100% | P |
| S17 | Speed budget | Site p95 latency vs Python or budget | Within budget | P |
| S18 | Routing correctness | Host maps to the correct site scraper | 100% | P |
| S19 | Hash equality | Canonical JSON hash equality | Report | P |
| S20 | Site readiness | Aggregate of S1–S19 | Boolean gate | P |

### F. Field-level parity

| ID | Eval | Comparison rule | Pass condition | Scope |
|---|---|---|---|---|
| F1 | Title | Normalized exact, fuzzy fallback | Threshold | A |
| F2 | Description | Token F1 and normalized | Threshold | A |
| F3 | Author | Normalized string | Threshold | A |
| F4 | Site name | Normalized string | Threshold | A |
| F5 | Language | BCP-47 equivalence | Threshold | A |
| F6 | Canonical URL | Normalized URL | Threshold | A |
| F7 | Image | URL normalization and best-image policy | Threshold | A |
| F8 | Ingredients set | One-to-one fuzzy matching; P/R/F1 | Threshold | A |
| F9 | Ingredient exact rate | Normalized item equality | Report | A |
| F10 | Ingredient count | Exact count agreement | Report | A |
| F11 | Ingredient order | Kendall tau or LCS | Report | A |
| F12 | Instructions token F1 | Bag-of-tokens across steps | Threshold | A |
| F13 | Instructions sequence | Normalized Levenshtein or LCS | Report | A |
| F14 | Step count | Exact count agreement | Report | A |
| F15 | Step boundaries | Aligned step-to-step matching | Report | A |
| F16 | Instruction order | Kendall tau or LCS | Report | A |
| F17 | Category | Normalized string | Threshold | A |
| F18 | Cuisine | Normalized match | Report | A |
| F19 | Yields | Normalized value | Threshold | A |
| F20 | Prep time | Minutes within ±1 | Threshold | A |
| F21 | Cook time | Minutes within ±1 | Threshold | A |
| F22 | Total time | Minutes within ±1 | Threshold | A |
| F23 | Ratings | Value and count, each with presence | Report | A |
| F24 | Nutrients | Key/value set match | Report | A |
| F25 | Equipment | Set F1 | Report | A |
| F26 | Keywords | Set F1 | Report | A |
| F27 | Dietary restrictions | Set F1 | Report | A |
| F28 | Cooking method | Normalized match | Report | A |
| F29 | Notes | Token or set F1 | Report | A |
| F30 | Field presence | Present or absent agreement | Threshold | A |
| F31 | Wrong-value rate | Present but mismatched / present | Track | A |
| F32 | Missing-value rate | Present in Python, missing in Go | Track | A |
| F33 | Extra-value rate | Present in Go, absent in Python | Track | A |
| F34 | Confidence interval | Wilson or bootstrap per field | Report | A |
| F35 | Ingredient groups | Purpose and ingredients | Report | A |

### X. Fixture-level parity

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| X1 | Recipe-level exact | All compared fields equal | Report | A |
| X2 | Recipe-level core | All core fields pass | Gate per state | A |
| X3 | Weighted score | Core fields weighted above metadata | Report | A |
| X4 | Diff count | Divergent fields per fixture | Report | A |
| X5 | Diff severity | Critical, major, and minor classification | Zero critical for P | A |
| X6 | Error parity | Same success or failure outcome | Threshold | A |
| X7 | Timing ratio | Go duration / Python duration | Report | A |
| X8 | Allocation report | Go allocations and bytes per fixture | Report | A |
| X9 | Stability | Same result across repeated runs | 100% | A |
| X10 | Classification | Equal, normalized, semantic, wrong, missing, extra | Report | A |
| X11 | Fixture pass/fail | Boolean for CI | Gate | A |
| X12 | Baseline completeness | Python produced all expected fields and errors | Must be complete | A |

### U. Unported-site fallback

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| U1 | Fallback success | Generic extraction succeeds on unported site | Report | U |
| U2 | Core-field presence | Ingredients and instructions found | Report | U |
| U3 | Fallback parity | Go fallback vs Python site-specific | Report; expected to lag | U |
| U4 | Detection parity | Recipe vs non-recipe classification | Report | U |
| U5 | Fallback FP/FN | False positives and negatives | Track | U |
| U6 | JSON-LD success | Schema extraction succeeded | Report | U |
| U7 | Microdata success | Microdata extraction succeeded | Report | U |
| U8 | OpenGraph fill | `site_name`/`image` plugin fill and simple-OpenGraph fallback tracked separately | Report | U |
| U9 | Fallback delta | Gap between fallback and Python | Track trend | U |
| U10 | Fallback improvement | Delta vs previous Go release | Must not regress | U |
| U11 | Go-better cases | Fallback beats Python, reviewed | Review sample | U |
| U12 | Python-better cases | Python succeeds, fallback fails | Rank migration priority | U |
| U13 | Fallback error taxonomy | Why fallback failed | Report | U |
| U14 | Fallback speed | Go fallback vs Python site scraper | Report | U |
| U15 | Unported determinism | Repeated runs identical | 100% | U |

### R. Differential and regression

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| R1 | Diff taxonomy | Equal, formatting, ordering, segmentation, missing, extra, wrong, error | Report | A |
| R2 | Go vs previous Go | Field-level change against last release | No regression above threshold | A |
| R3 | Ported-site regression | New code does not break old sites | Zero regressions | P |
| R4 | Host normalization parity | Case, `www`, ports, trailing dot, IDN, userinfo | 100% upstream behavior | A |
| R5 | Unknown-host behavior | Supported-only default and wild mode match | Parity | A |
| R6 | Error semantics | Invalid URL, no recipe, incomplete | Mapped parity | A |
| R7 | Partial-result behavior | Python partial method results and Go `Missing` agree | Parity | A |
| R8 | Option behavior | Best image, supported-only, simple OpenGraph, require-complete | Parity or documented extension | A |
| R9 | Merge behavior | Site-over-schema precedence | Parity | P |
| R10 | OpenGraph fill parity | Same fields filled | Parity | A |
| R11 | Determinism | Same input across runs | 100% | A |
| R12 | Cross-OS and arch determinism | Linux, macOS, Windows; amd64 and arm64 | 100% | A |
| R13 | Known divergences | Reviewed exceptions only | 100% reviewed | A |
| R14 | Registry consistency | Every site file registered once | Must be valid | A |
| R15 | Manifest and CLI consistency | Status matches Go files and registry | Must be valid | M |

### G. Bug-for-bug conformance

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| G1 | Known-bug reproduction | Go matches Python on every registered bug | 100% for ported sites | P |
| G2 | Undocumented divergence | Divergences not in the registry or exceptions | Zero | P |
| G3 | Bug registry completeness | Every discovered bug has an entry and fixture | 100% | A |
| G4 | Bug field parity | Affected fields match Python values | 100% | P |
| G5 | Representation normalization | Canonical forms do not hide real differences | Reviewed mapping | A |
| G6 | Order and duplication parity | Python order and duplicates reproduced | 100% | P |
| G7 | Absence and error parity | Python empty fields and errors reproduced | 100% | P |
| G8 | Override authority parity | Go defers to schema/OpenGraph exactly where Python does | 100% | P |
| G9 | Bug discovery rate | Bugs found per 100 reviewed pages | Report | A |
| G10 | Bug severity distribution | Critical, major, and minor counts | Report | A |
| G11 | Baseline vs expected JSON | Live Python output vs upstream expected JSON | Report; flag stale | A |
| G12 | Upstream fix drift | Upstream fixed a registered bug | Report | A |
| G13 | Post-port fix backlog | Open and fixed bugs | Report | A |
| G14 | Fixed-bug regression | Fixes stay fixed; non-bug parity holds | 100% | A |
| G15 | Bug registry review coverage | Every entry reviewed | 100% | A |
| G16 | Bug code and test linkage | Every bug has a fixture, test, or code reference | 100% | A |
| G17 | Deferred divergences | Explicit, reviewed, and minimal | Zero or approved | A |
| G18 | Bug reproduction determinism | Reproduced across runs | 100% | P |
| G19 | Parser and selector difference accounting | BeautifulSoup/`html.parser`, extruct, soupsieve vs `x/net/html`/cascadia | 100% reviewed | A |
| G20 | Bug registry freshness | Entries record the baseline version | Report | A |

### P. Speed

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| P1 | p50 latency | End-to-end per fixture | Report | A |
| P2 | p95 latency | End-to-end per fixture | Budget | A |
| P3 | p99 latency | End-to-end per fixture | Report | A |
| P4 | Go/Python speedup | Ratio per fixture | Report | A |
| P5 | Per-site speedup | Ratio per site | Report | A |
| P6 | Size-bucket latency | 10 KB, 100 KB, 1 MB, 10 MB | Report | A |
| P7 | Stage split | Parse, extract, and normalize | Report | A |
| P8 | Cold start | First call or process initialization | Report | A |
| P9 | Warm per-page | Steady-state per page | Budget | A |
| P10 | Single-thread throughput | Pages per second | Report | A |
| P11 | Parallel throughput | 1, 2, 4, 8, and 16 workers | Report | A |
| P12 | Allocations per page | `testing.B` with `-benchmem` | Budget | A |
| P13 | Bytes per page | Allocated bytes | Budget | A |
| P14 | Peak RSS | Process high-water mark | Budget | A |
| P15 | CPU per page | User and system time | Report | A |
| P16 | Scaling exponent | Log-log latency vs size | Report | A |
| P17 | Commit regression | Against the previous commit | No significant regression | A |
| P18 | Python overhead | Startup vs per-page | Report | A |
| P19 | Cost per million pages | Compute cost | Report | A |
| P20 | Speed by site type | JSON-LD, microdata, custom, WPRM | Report | A |

### B. Robustness and metamorphic

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| B1 | Malformed HTML parity | Truncated, unclosed, invalid nesting | Parity or reviewed | A |
| B2 | Encoding parity | UTF-8, entities, and Unicode normalization; non-UTF-8 deferred | Threshold | A |
| B3 | Metamorphic invariance | Benign DOM change produces the same output | Threshold | A |
| B4 | Attribute and class reorder | Reordered attributes and classes | Invariant | A |
| B5 | Wrapper injection | Extra benign elements | Invariant | A |
| B6 | Ad and script injection | Injected ads, comments, scripts | Recipe fields invariant | A |
| B7 | Truncation behavior | Page cut at several points | Graceful or parity | A |
| B8 | Missing-section behavior | Remove ingredients or instructions | Correct error or partial | A |
| B9 | Panic rate | Go must never panic | Zero | A |
| B10 | Timeout rate | No hangs | Below budget | A |
| B11 | Huge input | Very large HTML | Bounded time and memory | A |
| B12 | Empty input | Empty or whitespace HTML | Correct error | A |
| B13 | Fuzz panic | Random HTML and JSON-LD | Zero panics | A |
| B14 | Fuzz divergence | Go and Python error or value differences | Classified | A |
| B15 | Missing field fallback | An unimplemented field defers to schema; an implemented field that misses stays empty or errors | Parity with Python | P |
| B16 | Site-redesign simulation | Rename classes and ids | Graceful or parity | P |

### W. Migration workflow

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| W1 | Site readiness | Aggregate of S1–S20 | Boolean | M |
| W2 | Blocking field | First field preventing `ported` | Report | M |
| W3 | Blocking feature | Missing capability preventing port | Report | M |
| W4 | Fixture pass rate | Passing fixtures / total for site | Report | M |
| W5 | Time to port | Manifest timestamps | Report | M |
| W6 | Rework count | Reopened sites | Report | M |
| W7 | Lines of code per site | Go and test lines | Report | M |
| W8 | Codegen success | Scaffold generated without manual fixes | Report | M |
| W9 | Manual intervention rate | Sites needing hand-written logic | Report | M |
| W10 | Review approval | Ported sites reviewed | 100% for `verified` | M |
| W11 | Upstream drift | Python module changed since port | Report | M |
| W12 | Fixture refresh | New or updated fixtures incorporated | Report | M |
| W13 | CI status | Gate result per site | Must pass | M |

### Q. Statistical and reporting quality

| ID | Eval | What it checks | Pass condition | Scope |
|---|---|---|---|---|
| Q1 | Confidence intervals | Wilson for rates; bootstrap for F1 and latency | Reported | A |
| Q2 | Significance | McNemar, paired bootstrap, or Wilcoxon | Reported | A |
| Q3 | Effect size | Absolute and relative deltas | Reported | A |
| Q4 | Stratification | Site, field, language, and size | Reported | A |
| Q5 | Macro and micro | Per-page and per-item averages | Both reported | A |
| Q6 | Power and sample size | Enough cases for claimed differences | Documented | A |
| Q7 | Review agreement | Human agreement on known divergences | Kappa threshold defined in config | A |
| Q8 | Flakiness | Same run repeated produces the same result | 100% | A |
| Q9 | Reproducibility | Baseline and candidate hashes recorded | Complete | A |
| Q10 | Baseline pinning | Python version, commit, and environment recorded | Complete | A |
| Q11 | Report completeness | All P0 evals present | Complete | A |
| Q12 | Gate correctness | Gate fails only on real regressions | Tested | A |

## Harness architecture

```
eval/
├── go.mod
├── cmd/eval/                 # recipe-eval: capture, run, diff, gate, report
├── internal/
│   ├── manifest/             # site states, bugs, exceptions, ownership
│   ├── corpus/               # fixture discovery, pinning, hashing
│   ├── baseline/             # Python runner invocation and output parsing
│   ├── candidate/            # Go runner
│   ├── compare/              # field adapters, normalizers, matchers
│   ├── metrics/              # parity, coverage, speed, robustness
│   ├── diff/                 # taxonomy and per-field diffs
│   ├── report/               # Markdown, HTML, JSON
│   └── stats/                # confidence intervals, significance
├── baseline/
│   ├── upstream.lock         # repo, version, commit, fixture revision
│   ├── python.lock           # pinned Python environment
│   ├── fixtures.lock         # per-file fixture hashes
│   └── capture.py            # Python runner
├── configs/
│   ├── thresholds.yaml       # per-field and per-state gates
├── known-divergences/        # reviewed exceptions, one file per site
├── bugs/                     # bug registry entries
├── datasets/                 # cached HTML and baselines, gitignored
└── reports/                  # generated artifacts, gitignored
```

The corpus cache and generated baselines are not committed. The lock files and
the capture script are. CI restores the cache from a pinned artifact or
re-captures from the pinned container; the baseline artifact hash is recorded in
the run manifest.

### CLI

```bash
# One-time baseline capture for the pinned corpus
recipe-eval capture-baseline --lock baseline/upstream.lock --out datasets/baseline

# Validate manifests, registry, bugs, and baseline completeness
recipe-eval validate

# Port a single site; strict parity against Python
recipe-eval run --site kwestiasmaku.com --baseline datasets/baseline --mode parity

# Check only ported sites before merge
recipe-eval gate --status ported --baseline datasets/baseline --mode parity

# Measure fallback quality on unported sites
recipe-eval run --status not_started --mode fallback --baseline datasets/baseline

# Full corpus, nightly
recipe-eval run --status all --baseline datasets/baseline --report reports/

# Inspect a single divergent fixture
recipe-eval diff --fixture kwestiasmaku.com/recipe-1

# Update the migration manifest
recipe-eval manifest set kwestiasmaku.com ported --file internal/sites/kwestiasmaku.go
```

### Python baseline runner

- Runs in a pinned container or virtual environment.
- Reads JSONL: `{id, html_path, url}`.
- Captures the implementation set before constructing scrapers.
- Calls each upstream method individually, catching exceptions.
- Records value, error type, implemented field, fill source when available,
  warnings, and duration.
- Runs one long-lived process for speed; startup measured separately.
- Pins plugin settings that affect output.

### Go candidate runner

- Imports the library directly.
- Runs `recipe.Scrape(html, url, options)` with matching semantics.
- For `not_started` sites, uses fallback only.
- Records value, error, duration, allocations, and bytes.
- Runs in-process.
- Supports a baseline-only report when the library is not yet present.

### Outputs

- `predictions.jsonl`: one line per case and runner.
- `metrics.json`: every metric with confidence intervals and strata.
- `report.md` and `report.html`: scorecard, tables, failure examples.
- `failures/`: normalized diffs for the worst cases.
- `benchstat.txt`: statistical comparison of benchmarks.
- `manifest.json`: corpus revision, code commit, Go version, environment,
  seeds.

Reproducibility:

- Pin the upstream fixture revision.
- Pin the Python library version and dependencies.
- Record Go version, OS, architecture, `GOMAXPROCS`, and container limits.
- Seed all mutations.
- Cache HTTP fetches and LLM calls; never re-fetch during a scored run.
- Keep raw predictions so metrics can be recomputed.
- Record the baseline artifact hash.

## Partial-port workflow

1. **Initialize the manifest** from upstream `SCRAPERS` and
   `tests/test_data/*`; every site starts `not_started`.
2. **Capture the Python baseline once** for all fixtures.
3. **Port one site**: add the Go file, register it, add its fixture set.
4. **Run `recipe-eval run --site <host>`**: strict parity against Python.
5. **Inspect field diffs**; fix until the readiness checklist passes.
6. **Mark `ported`** in the manifest.
7. **Run `recipe-eval gate --status ported`**: confirms no regressions in
   previously ported sites.
8. **Commit** the site, its reviewable fixtures, manifest update, and report.
9. **Run the full corpus periodically** for fallback quality, migration
   progress, and drift.

Upstream corpus fixtures are not committed. A port PR commits only the site,
its synthetic or reviewed fixtures, the manifest, and the report.

## CI gates

| Trigger | Command | Blocking |
|---|---|---|
| PR adding a site | `recipe-eval run --site <host> --mode parity` | Yes |
| PR touching core | `recipe-eval gate --status ported` | Yes |
| PR benchmark | `benchstat` against previous merge | Only large regressions |
| Nightly | `recipe-eval run --status all` plus robustness and speed | Report; fail on ported regression |
| Release | Full suite plus sample human review | Yes |

A port PR includes the site file, fixtures, manifest update, and a passing site
report. The gate applies only to `ported` sites; `not_started` sites never block
a PR.

## Reporting

Generated per run:

- **Migration dashboard**: site, fixture, feature, and traffic coverage; states;
  blockers.
- **Site scorecard**: fixtures passed, field heatmap, critical divergences,
  speed.
- **Field heatmap**: field by site type and language.
- **Diff viewer**: side-by-side values with normalization tiers.
- **Performance table**: Go vs Python per site and overall.
- **Known divergences**: reviewed exceptions and `go_better` or `python_better`
  counts.
- **Bug registry summary**: reproduction status, severity, and post-port
  backlog.
- **CI summary**: passed, informational, and failed.

Artifacts: `report.html`, `report.md`, `metrics.json`, `predictions.jsonl`,
`diffs/`, `benchstat.txt`, `manifest.json`.

## Statistical methodology

- Proportions: Wilson confidence intervals.
- F1 and latency: stratified bootstrap, resampling by domain.
- Paired comparisons: McNemar for binary correctness; paired bootstrap for F1;
  Wilcoxon signed-rank for latency.
- Multiple comparisons: Holm-Bonferroni or Benjamini-Hochberg.
- Effect size: absolute and relative deltas.
- Stratified reporting: site type, language, field, and page-size bucket.
- Power analysis: the 150–300 page gold set is sufficient for bug discovery,
  not for detecting 2–3 percentage point differences at 80% power. Increase the
  sample or limit significance claims to the parity corpus.
- Pre-register primary metrics and thresholds; keep a holdout.

## Speed methodology

Fair comparison:

- Same container, CPU and memory limits, corpus, and single-threaded settings.
- Python: long-lived process; per-call timing inside the process; startup
  reported separately.
- Go: in-process per-call timing; `testing.B` for microbenchmarks.
- Warm-up and repeated runs; report p50, p95, and p99, not means.
- Separate parse, extract, plugins, and normalize costs.
- Report Go/Python ratios per site and per size bucket.
- Track Go benchmarks with `benchstat` across commits.
- Memory: allocations per page, bytes per page, peak RSS, CPU per page.
- Include cold start and throughput; exclude network and disk cache effects.

## Robustness and metamorphic testing

Use the Python baseline as the reference for benign transformations:

- reorder attributes and classes
- inject ads, comments, scripts, and wrappers
- encode entities
- normalize Unicode
- truncate the page at several points
- remove sections
- rename classes and ids

For each mutation:

- A semantics-preserving transformation should not change Go output.
- Where Python changes too, compare Go and Python behavior.
- Unexpected changes are selector-fragility bugs.
- Fuzz random HTML and JSON-LD: Go must never panic or hang; compare error
  categories with Python.

## Allowed exceptions

Only three exception categories are allowed during migration:

1. **Representation normalization**: Python and Go represent the same value
   differently, such as minutes vs duration, joined text vs list, or a
   dataclass vs struct.
2. **Parser difference**: BeautifulSoup/`html.parser`, extruct, and soupsieve
   disagree with `x/net/html` and cascadia on malformed HTML or selector
   semantics.
3. **Environment-specific**: behavior depends on the Python environment and
   cannot be reproduced exactly.

Each exception records the site, fixture, field, reason, reviewer, and date. An
exception does not bypass the gate; it changes the comparison rule. The
exception list is reviewed and kept small. Non-UTF-8 charset handling is not an
allowed exception; it is out of scope until the library adds decoding.

## Phasing

1. **Phase 0 — baseline and manifest**: Python runner, fixture pinning, manifest
   schema, field adapters, output format.
2. **Phase 1 — comparison and CLI**: normalization tiers, matchers, diff
   taxonomy, `run`, `diff`, and `gate`.
3. **Phase 2 — ported-site gate**: readiness checklist, strict mode, CI gate,
   first sites.
4. **Phase 3 — fallback mode**: unported-site evals, migration progress, backlog
   ranking.
5. **Phase 4 — bug-for-bug conformance**: bug registry, discovery, reproduction
   checks.
6. **Phase 5 — robustness and speed**: metamorphic mutations, fuzz, benchmarks,
   Python comparison.
7. **Phase 6 — post-port correctness**: fixed-bug tests, correctness gate,
   non-bug parity regression.

The suite is usable after Phase 1. The port starts then, with each site measured
against a working harness.

## Definition of done

A site is ready for `ported` when:

- every fixture parses without panic or timeout
- core fields match Python at the required threshold on every fixture
- metadata fields match at their threshold or have reviewed exceptions
- every registered Python bug is reproduced
- no undocumented divergences exist
- speed is within budget
- the fixture set is available through the pinned cache or committed synthetic
  fixtures, and CI passes

A site is ready for `verified` when:

- it is `ported`
- edge cases are covered
- a reviewer approves the site file and implemented set

A fixed bug is ready when:

- the registry entry is `fixed`
- a correctness test asserts the expected value
- non-bug parity still passes
- the fix has a code comment referencing the bug ID

## References

- recipe-scrapers: https://github.com/hhursev/recipe-scrapers
- Pinned baseline: https://github.com/hhursev/recipe-scrapers/tree/15.14.0
- Library design: `2026-12-08-library-design.md`
- Go module layout: https://go.dev/doc/modules/layout
- Go benchmarks: https://pkg.go.dev/testing
- `benchstat`: https://pkg.go.dev/golang.org/x/perf/cmd/benchstat
