# recipe-scrapers migration eval

This is the nested eval module for
[`github.com/patonus-labs/recipe`](../). It captures a pinned Python
recipe-scrapers baseline and compares a Go candidate against it.

The design is in [`docs/specs/2026-12-08-eval-design.md`](../docs/specs/2026-12-08-eval-design.md).

## Layout

- `baseline/upstream.lock` — repo, version, commit, plugin settings
- `baseline/python.lock` — pinned Python dependencies
- `baseline/fixtures.lock` — per-file hashes of the upstream corpus
- `baseline/capture.py` — Python baseline runner
- `baseline/gen_manifest.py` — generates `manifest/sites.json`
- `manifest/sites.json` — site states, fixture sets, implemented fields
- `bugs/` — one JSON file per Python bug
- `known-divergences/` — reviewed comparison exceptions
- `configs/` — field adapters and gate thresholds
- `datasets/` — cached corpus and captured baselines (gitignored)
- `reports/` — generated reports (gitignored)
- `snapshots/` — committed phase regression baselines
- `conformance/` — bug-aware upstream fixture tests (enabled with the conformance tag)
- `extensions/` — tests and manifest for the rcpr parser ports; fixtures live in `../testdata/sites/`

## Setup

The baseline was captured with Python 3.14.4 and recipe-scrapers 15.14.0.

```sh
cd eval
uv venv --python 3.14 .venv
uv pip install --python .venv/bin/python -r baseline/python.lock
git clone --depth 1 --branch 15.14.0 \
  https://github.com/hhursev/recipe-scrapers.git \
  datasets/recipe-scrapers-15.14.0
```

## Commands

```sh
# Hash the pinned corpus without running Python (already committed)
go run ./cmd/eval lock-fixtures

# Capture the Python baseline (all 1,132 fixture pairs)
go run ./cmd/eval capture-baseline

# Write reports from the captured baseline
go run ./cmd/eval report

# Validate locks, manifest, bugs, and the capture manifest
go run ./cmd/eval validate

# Record a phase snapshot for regression checks
go run ./cmd/eval snapshot --phase 0 --candidate-command 'go run ./cmd/candidate'   --out snapshots/phase-0.json

# Print the implementation brief for one site class
go run ./cmd/eval portcard --class KwestiaSmaku

# Inspect one case
go run ./cmd/eval diff --case kwestiasmaku.com/kwestiasmaku_1

# Compare the Go library in correctness mode (the default)
go run ./cmd/eval run --candidate-command 'go run ./cmd/candidate'

# Diagnostic Python parity comparison
go run ./cmd/eval run --mode parity --candidate-command 'go run ./cmd/candidate'

# Correctness gate for ported sites
go run ./cmd/eval gate --mode correctness --status ported \
  --since snapshots/correctness.json --candidate-command 'go run ./cmd/candidate'

# Run the bug-aware fixture conformance suite
RECIPE_CONFORMANCE=1 go test -tags=conformance ./conformance -run TestFixtures

# Run the rcpr extension fixtures (committed, no corpus required)
go test ./extensions -count=1
```

The examples below use `go run ./cmd/eval`; to produce a binary named
`recipe-eval`, run `go build -o recipe-eval ./cmd/eval`. The module is an
in-repo development harness and is not published for external `go install`.

## Candidate protocol

A candidate reads one JSON object per line on stdin:

```json
{"id":"host/fixture","host":"host","url":"host","html_path":"/abs/path.testhtml","expected_path":"/abs/path.json"}
```

and writes one prediction per line:

```json
{"case_id":"host/fixture","fields":{"title":{"value":"...","error":null,"duration_ms":1.2}}}
```

Prediction values use the Python baseline names. Times are minutes. Lists are
JSON arrays. Errors are `{type, message}`. Missing fields are omitted or have a
null value.

## Current status

The Python baseline is captured for recipe-scrapers 15.14.0. The library is in
the correctness phase: `cmd/eval` applies the registered bug fixes by default,
so fixed behavior is the oracle. Python parity remains available with
`--mode parity` as a diagnostic. `make eval-correctness` runs the correctness
gate, `make eval-conformance` runs the bug-aware upstream fixture suite
against the cached corpus, and `make eval-extensions` runs the committed rcpr parser-port
fixtures without the corpus or Python.
