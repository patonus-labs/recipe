# Committed site fixtures

These fixtures back the rcpr extension ports. They were copied from rcpr's
`apps/backend/internal/scraper/testdata` and reviewed for distribution in this
repository. They are not part of the pinned recipe-scrapers corpus and are not
used by the upstream parity gate.

Each host directory has:

- `metadata.json` — fixture URL mapping
- `<name>.html` — reviewed page snapshot
- `<name>.expected.json` — rcpr's frozen parser projection

The expectations are exercised by `eval/extensions`.
