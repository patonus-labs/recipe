# Site fragments

One JSON fragment per scraper class. Upstream fragments use a
`recipe_scrapers.*` module; rcpr extension fragments use
`"python_module": "rcpr"`. `cmd/scrapergen` aggregates them into `sites.json`
and `internal/sites/registry.go`. Site agents add one fragment and one site
file; they never edit the generated aggregate or registry.

Generate and verify:

```sh
go generate ./internal/sites
go run ./cmd/scrapergen check
```

`go_file` is empty until the site implementation lands.
