# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions use semantic
versioning.

## Unreleased

### Added

- `WithMaxInputBytes` and `ErrInputTooLarge`; the default HTML limit is 10 MiB.
- `SECURITY.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, and README install,
  quickstart, compatibility, security, and license sections.
- Regression coverage for malformed UTF-8 microdata, nested site tokenizers,
  grouping limits, reader failures, option nil handling, and schema-only hosts.

### Changed

- `Missing` is now derived from final field values and is sorted, deduplicated,
  and authoritative; `IncompleteError.Missing` includes the fields that
  triggered `WithRequireComplete`.
- `Warnings` now records non-fatal site, OpenGraph, grouping, and notes errors.
- Registered schema-only hosts are accepted by default `Scrape`.
- `ScrapeReader` reports read errors as read errors, validates the URL before
  reading, handles a nil reader, and bounds input.
- Source URLs with non-HTTP(S) schemes are rejected; active URL schemes in
  `Image`/`CanonicalURL` are removed; invalid-URL errors redact credentials.
- The minimum Go version is 1.26.0, and CI tests 1.26.x and 1.27.x.
- All benchmarks use `B.Loop`; site grouping reuses the parsed DOM; the
  ALittleBitYummy tokenizer has bounded frames/output; ThirtySeconds caches its
  HTML/JSON-LD decode per scrape.

### Fixed

- Panic on invalid UTF-8 in microdata property names.
- Quadratic ALittleBitYummy tokenization on nested `<li>` elements.
- Unbounded ingredient-grouping matrices and the cubic assignment path.
- Mixed-case `<Style>` content leaking into extracted text.
- `RunCandidate` writer goroutine data race and eval gate fail-open behavior.
- README/eval coverage and host-count drift; stale documentation claims.

## v0.1.1 — 2026-12-09

### Fixed

- Preserve explicit HowToTip instruction kinds.

## v0.1.0 — 2026-12-09

### Added

- First public module release: correctness-phase extraction, structured
  instructions, categories, rcpr extension sites, and the pinned eval harness.
