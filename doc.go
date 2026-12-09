// Package recipe extracts recipe data from HTML.
//
// The package is a parse-only port of recipe-scrapers. Callers provide HTML
// and an optional source URL; the package does not fetch pages, render
// JavaScript, or manage cookies.
//
// Scrape and ScrapeReader perform generic schema.org extraction and route known
// hosts to site-specific scrapers.
package recipe
