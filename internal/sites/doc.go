// Package sites contains generated site metadata and the ported site-specific
// scrapers. Sites with no custom fields are metadata-only and use generic
// schema extraction.
//
// The package is internal. Public routing lives in the recipe package. A
// site-specific FieldFunc returns (value, handled, error); handled=false lets
// schema extraction fill the field. The default registry is only read after
// initialization and must not be mutated by callers.
package sites

//go:generate go run ../../cmd/scrapergen registry -dir ../../sites.d -registry registry.go -aggregate ../../sites.json
