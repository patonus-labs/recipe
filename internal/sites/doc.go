// Package sites contains generated site metadata and, as ports land, one
// implementation file per upstream scraper class.
//
// The package is internal. Public routing lives in the recipe package.
package sites

//go:generate go run ../../cmd/scrapergen registry -dir ../../sites.d -registry registry.go -aggregate ../../sites.json
