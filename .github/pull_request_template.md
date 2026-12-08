## Summary

<!-- What phase/sites/capabilities does this PR change? -->

## Phase

- [ ] Phase 0 — foundation/tooling
- [ ] Phase 1 — core extraction
- [ ] Phase 2 — schema-only canary
- [ ] Phase 3 — one-field sites
- [ ] Phase 4 — two/three-field sites
- [ ] Phase 5 — four/five-field sites
- [ ] Phase 6 — complex sites
- [ ] Phase 7 — parity cleanup
- [ ] Phase 8 — stabilization

## Test-first checklist

- [ ] Tests for the changed sites/capabilities were added before or with the logic
- [ ] No new tests are silently skipped for a completed phase
- [ ] Imported/corpus tests run in conformance mode
- [ ] Bug-for-bug entries were added for newly discovered Python bugs
- [ ] No Python behavior was “fixed” during the parity phase

## Required checks

- [ ] `make check`
- [ ] `make test-race` (or CI race job)
- [ ] `make vuln`
- [ ] `make gen-check`
- [ ] `make cover-check`
- [ ] `make eval-cover-check`
- [ ] `recipe-eval validate`
- [ ] `recipe-eval gate --status ported --since <previous phase>`

## Eval delta

| Metric | Before | After |
|---|---:|---:|
| Ported sites | | |
| Passing fixtures | | |
| Critical diffs | | |
| Known bugs reproduced | | |
| Root coverage | | |
| Eval coverage | | |

## Notes for reviewers

<!-- List generated files, exceptions, exclusions, or known limitations. -->
