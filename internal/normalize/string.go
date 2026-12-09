package normalize

import (
	"html"
	"regexp"
	"strings"
)

var htmlTagRegex = regexp.MustCompile(`<[^>]*>`)

// maxHTMLEntityPasses bounds repeated entity unescaping. Upstream loops until
// the value stops changing, which is quadratic for deeply nested entities such
// as "&amp;amp;amp;...". Real documents rarely need more than two or three
// passes, so a fixed budget preserves realistic behavior while keeping
// adversarial input bounded.
const maxHTMLEntityPasses = 16

// DecodeHTMLEntities repeatedly applies html.UnescapeString until the value is
// stable or the pass budget is exhausted.
func DecodeHTMLEntities(value string) string {
	for pass := 0; pass < maxHTMLEntityPasses; pass++ {
		unescaped := html.UnescapeString(value)
		if unescaped == value {
			break
		}
		value = unescaped
	}
	return value
}

// String ports upstream normalize_string. It repeatedly unescapes HTML
// entities, strips tags, replaces entity-adjacent whitespace, applies the
// upstream "((" and "))" rule, and collapses whitespace.
func String(s string) string {
	if !strings.ContainsAny(s, "&<\r\n\t\u00a0\u200b") && !strings.Contains(s, "u0026#039;") && (!strings.Contains(s, "((") || !strings.Contains(s, "))")) {
		return finishNormalization(s)
	}
	unescaped := DecodeHTMLEntities(s)

	noHTML := htmlTagRegex.ReplaceAllString(unescaped, "")

	cleaned := strings.ReplaceAll(noHTML, "\u00c2\u00a0", " ")
	cleaned = strings.ReplaceAll(cleaned, "\u00a0", " ")
	cleaned = strings.ReplaceAll(cleaned, "\u200b", "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")
	cleaned = strings.ReplaceAll(cleaned, "u0026#039;", "'")
	cleaned = pythonTrim(cleaned)

	// Upstream only unwraps doubled parentheses when both are present.
	if strings.Contains(cleaned, "((") && strings.Contains(cleaned, "))") {
		cleaned = strings.ReplaceAll(cleaned, "((", "(")
		cleaned = strings.ReplaceAll(cleaned, "))", ")")
	}

	return finishNormalization(cleaned)
}

func finishNormalization(s string) string {
	s = pythonTrim(s)
	if collapsed(s) {
		return s
	}
	return pythonTrim(collapseWhitespace(s))
}

// CSVTags ports upstream csv_to_tags. Tags are trimmed, empty tags are
// dropped, and duplicates are removed case-insensitively while preserving the
// first occurrence's spelling.
func CSVTags(csv string, lowercase bool) []string {
	rawTags := strings.Split(csv, ",")
	tags := make([]string, 0, len(rawTags))
	seen := make(map[string]struct{}, len(rawTags))
	for _, rawTag := range rawTags {
		tag := pythonTrim(rawTag)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if lowercase {
			tags = append(tags, key)
		} else {
			tags = append(tags, tag)
		}
	}
	return tags
}

var dietReplacements = [...]struct{ key, value string }{
	// schema.org/RestrictedDiet
	{"DiabeticDiet", "Diabetic Diet"},
	{"GlutenFreeDiet", "Gluten Free Diet"},
	{"HalalDiet", "Halal Diet"},
	{"HinduDiet", "Hindu Diet"},
	{"KosherDiet", "Kosher Diet"},
	{"LowCalorieDiet", "Low Calorie Diet"},
	{"LowFatDiet", "Low Fat Diet"},
	{"LowLactoseDiet", "Low Lactose Diet"},
	{"LowSaltDiet", "Low Salt Diet"},
	{"VeganDiet", "Vegan Diet"},
	{"VegetarianDiet", "Vegetarian Diet"},
}

// DietName ports upstream format_diet_name. It accepts a string or a schema
// object with a "name" field. The boolean result is false where upstream
// returns None.
func DietName(value any) (string, bool) {
	var diet string
	switch v := value.(type) {
	case string:
		diet = v
	case map[string]any:
		name, ok := v["name"].(string)
		if !ok {
			return "", false
		}
		diet = name
	case map[string]string:
		name, ok := v["name"]
		if !ok {
			return "", false
		}
		diet = name
	default:
		return "", false
	}

	if idx := strings.LastIndex(diet, "schema.org/"); idx >= 0 {
		diet = diet[idx+len("schema.org/"):]
	}

	// Exclude results that are just "schema.org/".
	if pythonTrim(diet) == "" {
		return "", false
	}

	for _, replacement := range dietReplacements {
		if strings.Contains(diet, replacement.key) {
			return replacement.value, true
		}
	}

	return diet, true
}
