// Package recipe extracts recipe data from HTML.
//
// The package is a parse-only port of recipe-scrapers. Callers provide HTML
// and an optional source URL; the package does not fetch pages, render
// JavaScript, or manage cookies.
//
// This revision contains the public contract only. Scrape and ScrapeReader
// return ErrNotFound until the extraction pipeline is implemented.
package recipe
