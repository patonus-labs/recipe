# Bug registry

One JSON file per entry, named after its ID, for example `PYBUG-0001.json`.
Each entry now records the fix as a `fixes` array of `case_id`, `field`, and
`expected_value` objects. A `fixed` entry replaces the Python value in
correctness mode; absent values use an explicit `null`. See
`docs/specs/2026-12-08-eval-design.md` and run `make eval-correctness`.
