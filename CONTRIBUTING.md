# Contributing

## Before opening a pull request

Run:

```sh
make check
make test-race
make fuzz
make vuln
make eval-conformance
make eval-extensions
```

`make eval-conformance` and the full correctness gate require the pinned eval
corpus under `eval/datasets/`; see [`eval/README.md`](eval/README.md). If the
corpus is unavailable, say so in the PR and run the default test suite.

## Standards

- Keep the public API additive unless a v1 compatibility decision says
  otherwise.
- Document exported identifiers, ownership, nil/empty behavior, and errors.
- Add tests for behavior changes and regressions; prefer table tests and
  `t.Run`.
- Do not log from library code, start unowned goroutines, or add global mutable
  state.
- Treat HTML and URLs as untrusted; add input bounds and fuzz coverage for new
  parsers.
- Update `CHANGELOG.md` for user-visible changes.
- Follow the Go library-author guidelines in
  [`docs/go-guidelines/`](docs/go-guidelines/README.md).
