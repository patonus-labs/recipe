// Package plugins implements the HTML/title cleanup helpers used by the
// extraction pipeline.
package plugins

import (
	"html"
	"regexp"
	"strings"
)

var (
	tagPattern        = regexp.MustCompile(`<[^>]*>`)
	whitespacePattern = regexp.MustCompile(`\s+`)
)

// StripHTML mirrors the upstream HTMLTagStripperPlugin stripper.
func StripHTML(value string) string {
	if !strings.ContainsAny(value, "&<") {
		return value
	}
	value = html.UnescapeString(value)
	if strings.Contains(value, "<") {
		value = tagPattern.ReplaceAllString(value, "")
	}
	value = html.UnescapeString(value)
	return value
}

// StripValues applies StripHTML to each value.
func StripValues(values []string) []string {
	for i, value := range values {
		values[i] = StripHTML(value)
	}
	return values
}

// NormalizeTitle applies the title normalization plugin behavior.
func NormalizeTitle(value string) string {
	value = html.UnescapeString(value)
	value = html.UnescapeString(value)
	value = tagPattern.ReplaceAllString(value, "")
	value = strings.ReplaceAll(value, "\u00a0", " ")
	value = strings.ReplaceAll(value, "\u200b", "")
	value = strings.ReplaceAll(value, "\r\n", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "\t", " ")
	if strings.Contains(value, "((") && strings.Contains(value, "))") {
		value = strings.ReplaceAll(value, "((", "(")
		value = strings.ReplaceAll(value, "))", ")")
	}
	value = whitespacePattern.ReplaceAllString(value, " ")
	return strings.TrimSpace(value)
}
