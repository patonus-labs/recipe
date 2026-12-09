# rcpr extension fixtures

These fixtures cover hosts that are not part of the pinned recipe-scrapers
15.14.0 corpus but that rcpr already parses. They are committed so the parser
port runs without Python or the cached upstream corpus.

The HTML and `.expected.json` files came from rcpr's
`apps/backend/internal/scraper/testdata` and are reviewed for distribution in
this repository. The expected shape is rcpr's frozen fixture projection:

```json
{
  "name": "...",
  "description": "...",
  "imageUrl": "...",
  "ingredients": ["..."],
  "instructions": [{"name": "optional", "text": "...", "kind": "step"}],
  "categories": ["..."]
}
```

`manifest.json` records the host, Go file, and fixture set. The test verifies
that `sites.json` maps each host to the same Go file before exercising
`recipe.Scrape`.

Run:

```sh
cd eval
go test ./extensions -count=1
go test ./extensions -run '^$' -bench . -benchmem
```

or from the repository root:

```sh
make eval-extensions
```

Upstream parity and bug-for-bug coverage remain in `eval/conformance/` and the
pinned baseline gate.
