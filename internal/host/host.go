package host

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// ErrInvalidURL reports a source URL that upstream's url_path_to_dict cannot
// parse. The public recipe package maps it to its own error.
var ErrInvalidURL = errors.New("host: invalid URL")

// hostPattern is the url_path_to_dict expression from recipe-scrapers 15.14.0.
// Two Go/Python regex differences are compensated for: Python's \d matches
// Unicode decimal digits, so the port uses \p{Nd}; and Python's $ also matches
// before a final newline, so the end is spelled (?:\n?\z).
var hostPattern = regexp.MustCompile(
	`^` +
		`((?P<schema>.+?)://)?` +
		`((?P<user>.+?)(:(?P<password>.*?))?@)?` +
		`(?P<host>[^:/]+)` +
		`(:(?P<port>\p{Nd}+?))?` +
		`(?P<path>/.*?)?` +
		`(?P<query>[?].*?)?` +
		`(?:\n?\z)`,
)

var hostGroup = hostPattern.SubexpIndex("host")

// Host returns the hostname from rawURL exactly as recipe-scrapers'
// get_host_name would.
//
// It replaces every literal "://www." with "://" before parsing, drops the
// port, and leaves the remaining host untouched: case, trailing dots, and
// IDNA spelling are preserved. Input that upstream would fail to match returns
// an error wrapping ErrInvalidURL.
func Host(rawURL string) (string, error) {
	normalized := strings.ReplaceAll(rawURL, "://www.", "://")
	match := hostPattern.FindStringSubmatch(normalized)
	if match == nil {
		return "", fmt.Errorf("%w: %s", ErrInvalidURL, redactedURL(rawURL))
	}
	return match[hostGroup], nil
}

// redactedURL returns scheme and host only. Userinfo, path, query, and
// fragment can contain credentials or tokens and must not appear in errors.
func redactedURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return "<redacted>"
	}
	return parsed.Scheme + "://" + parsed.Host
}
