// Package host extracts hostnames from source URLs with the same
// normalization rules as recipe-scrapers.
//
// Upstream's get_host_name rewrites the literal "://www." prefix and then
// applies a permissive regular expression, so this package intentionally
// reproduces its quirks rather than using net/url.
package host
