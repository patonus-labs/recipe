// Package recipe extracts recipe data from HTML.
//
// The package is a parse-only port of recipe-scrapers. Callers provide UTF-8
// HTML and an optional source URL; the package does not fetch pages, render
// JavaScript, manage cookies, or bypass bot protection. It also does not
// provide a plugin extension point.
//
// Scrape and ScrapeReader perform generic schema.org extraction and route known
// hosts to site-specific scrapers. Registered schema-only hosts are supported
// through generic extraction. The module is currently v0 and its public API may
// change before v1.
//
// # Concurrency
//
// Scrape and ScrapeReader are safe for concurrent use. They start no goroutines
// and do not write package-level state. A returned *Recipe is caller-owned;
// reading one concurrently is safe, but mutating it concurrently is not.
//
// # Errors
//
// ErrInvalidURL, ErrUnsupportedSite, ErrNotFound, ErrInputTooLarge, and
// ErrIncomplete are sentinel errors. Errors are wrapped where useful; use
// errors.Is rather than ==. WithRequireComplete returns a partial *Recipe
// together with an *IncompleteError; inspect it with errors.As.
//
// # Input
//
// Scrape and ScrapeReader treat input as untrusted. The default maximum HTML
// size is 10 MiB and can be changed with WithMaxInputBytes. ScrapeReader reads
// to EOF, does not close the reader, and cannot cancel a blocking reader; use a
// bounded or context-aware reader for untrusted streams.
package recipe
