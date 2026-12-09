# Conformance tests

These tests load the cached upstream fixture corpus and run the library against
the pinned expected JSON plus the registered correctness fixes.

- Fixture tests run without Python.
- Expected JSON comes from the pinned upstream revision.
- Fixed bugs from `../bugs` override the Python value for the affected
  case/field before comparison.
- The corpus is cached, not committed.

Run the bug-aware suite:

```sh
make eval-conformance
```

Or directly:

```sh
cd eval
RECIPE_CONFORMANCE=1 go test -tags=conformance ./conformance -run TestFixtures
RECIPE_CONFORMANCE=1 RECIPE_CONFORMANCE_HOST=kwestiasmaku.com \
  go test -tags=conformance ./conformance -run TestFixtures
```

Use `go run ./cmd/eval gate --mode correctness` for the full differential gate
and `go run ./cmd/eval gate --mode parity` for the diagnostic Python-only view.
