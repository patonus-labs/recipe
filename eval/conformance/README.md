# Conformance tests

These tests load the cached upstream fixture corpus and will become the
authoritative site-level Go tests. They are separated from the differential
eval:

- fixture tests run without Python
- expected JSON comes from the pinned upstream revision
- the corpus is cached, not committed

Run a site or the full suite:

```sh
RECIPE_CONFORMANCE=1 RECIPE_CONFORMANCE_CORPUS=datasets/recipe-scrapers-15.14.0 \
  go test -tags=conformance ./conformance -run TestFixtures

RECIPE_CONFORMANCE=1 RECIPE_CONFORMANCE_HOST=kwestiasmaku.com \
  go test -tags=conformance ./conformance -run TestFixtures
```

Tests must be ported before the corresponding extraction logic. A test-only
commit may use `t.Skip` while a phase branch is in progress; the implementation
commit removes the skip, and the phase PR requires zero pending fixtures for
its scope.
