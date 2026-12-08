package normalize

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type yieldType struct {
	singular string
	plural   string
}

// RECIPE_YIELD_TYPES as pinned upstream, in order. The order matters: the
// longest type name wins and ties keep the earlier entry.
var yieldTypes = [...]yieldType{
	{"appetizer", "appetizers"},
	{"bar", "bars"},
	{"batch", "batches"},
	{"bowl", "bowls"},
	{"bun", "buns"},
	{"cake", "cakes"},
	{"cookie", "cookies"},
	{"cup", "cups"},
	{"cupcake", "cupcakes"},
	{"dozen", "dozen"},
	{"gallon", "gallons"},
	{"gram", "grams"},
	{"kilogram", "kilograms"},
	{"hamburger bun", "hamburger buns"},
	{"item", "items"},
	{"layer", "layers"},
	{"liter", "liters"},
	{"loaf", "loaves"},
	{"milliliter", "milliliters"},
	{"muffin", "muffins"},
	{"ounce", "ounces"},
	{"pancake", "pancakes"},
	{"patty", "patties"},
	{"piece", "pieces"},
	{"pie", "pies"},
	{"pint", "pints"},
	{"pound", "pounds"},
	{"sandwich", "sandwiches"},
	{"scone", "scones"},
	{"scoop", "scoops"},
	{"slice", "slices"},
	{"taquito", "tacquitos"},
	{"brownie", "brownies"},
	{"blondie", "blondies"},
	{"churro", "churros"},
	{"crepe", "crepes"},
	{"croissant", "croissants"},
	{"donut", "donuts"},
	{"fritter", "fritters"},
	{"naan", "naan"},
	{"pierogi", "pierogies"},
	{"pizzelle", "pizzelles"},
	{"tart", "tarts"},
	{"turnover", "turnovers"},
	{"burrito", "burritos"},
	{"quesadilla", "quesadillas"},
	{"gordita", "gorditas"},
	{"falafel", "falafel"},
	{"wrap", "wraps"},
	{"skewer", "skewers"},
	{"jar", "jars"},
	{"square", "squares"},
	{"roll", "rolls"},
}

type yieldAbbreviation struct {
	abbreviation string
	singular     string
	plural       string
}

var yieldAbbreviations = [...]yieldAbbreviation{
	{"kg", "kilogram", "kilograms"},
	{"lbs", "pound", "pounds"},
	{"lb", "pound", "pounds"},
	{"oz", "ounce", "ounces"},
	{"ml", "milliliter", "milliliters"},
	{"g", "gram", "grams"},
}

var (
	serveRangeRegex  = regexp.MustCompile(`(?i)\p{Nd}+((?:[` + pySpaceClass + `])+to(?:[` + pySpaceClass + `])+|-)\p{Nd}+`)
	serveNumberRegex = regexp.MustCompile(`[^\p{Nd}]*(\p{Nd}+(?:\.\p{Nd}*)?)?[^\p{Nd}]*`)
)

// Yields ports upstream get_yields. It accepts strings, numbers, and lists of
// those values. Lists prefer the first element containing a known unit.
func Yields(value any) (string, error) {
	if value == nil {
		return "", ErrElementNotFound
	}

	var serveText string
	switch v := value.(type) {
	case string:
		serveText = v
	case []string:
		selected, err := selectYieldElement(v)
		if err != nil {
			return "", err
		}
		serveText = selected
	case []any:
		items := make([]string, len(v))
		for i, item := range v {
			items[i] = pythonStr(item)
		}
		selected, err := selectYieldElement(items)
		if err != nil {
			return "", err
		}
		serveText = selected
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64, bool:
		serveText = pythonStr(v)
	default:
		serveText = pythonStr(v)
	}
	if serveText == "" {
		return "", ErrEmptyYield
	}

	// Upstream strips everything up to and including the first captured
	// range separator. Using str.split with the captured group reproduces
	// its surprising handling of separators that appear earlier in the text.
	if match := serveRangeRegex.FindStringSubmatch(serveText); match != nil {
		separator := match[1]
		parts := strings.SplitN(serveText, separator, 3)
		if len(parts) >= 2 {
			serveText = parts[1]
		}
	}

	matched := 0.0
	if match := serveNumberRegex.FindStringSubmatch(serveText); match != nil && match[1] != "" {
		if f, err := parsePythonFloat(match[1]); err == nil {
			matched = f
		}
	}

	serveTextLower := strings.ToLower(serveText)
	bestMatch := ""
	bestMatchLength := 0
	for _, typ := range yieldTypes {
		singularMatch := hasPythonWord(serveTextLower, typ.singular)
		pluralMatch := hasPythonWord(serveTextLower, typ.plural)
		if !singularMatch && !pluralMatch {
			continue
		}
		matchLength := 0
		switch {
		case singularMatch && pluralMatch:
			matchLength = max(len(typ.singular), len(typ.plural))
		case singularMatch:
			matchLength = len(typ.singular)
		default:
			matchLength = len(typ.plural)
		}
		if matchLength > bestMatchLength {
			bestMatchLength = matchLength
			bestMatch = formatCountLabel(matched, typ.singular, typ.plural)
		}
	}
	if bestMatch != "" {
		return bestMatch, nil
	}

	for _, abbreviation := range yieldAbbreviations {
		if hasAbbreviation(serveTextLower, abbreviation.abbreviation) {
			return formatCountLabel(matched, abbreviation.singular, abbreviation.plural), nil
		}
	}

	if hasPythonWord(serveTextLower, "makes") || hasPythonWord(serveTextLower, "porzioni") {
		return formatCountLabel(matched, "item", "items"), nil
	}
	return formatCountLabel(matched, "serving", "servings"), nil
}

func selectYieldElement(items []string) (string, error) {
	if len(items) == 0 {
		return "", ErrEmptyYieldList
	}
	best := items[0]
	for _, item := range items {
		lower := strings.ToLower(item)
		hasUnit := false
		for _, typ := range yieldTypes {
			if hasPythonWord(lower, typ.singular) || hasPythonWord(lower, typ.plural) {
				hasUnit = true
				break
			}
		}
		if !hasUnit {
			for _, abbreviation := range yieldAbbreviations {
				if hasAbbreviation(lower, abbreviation.abbreviation) {
					hasUnit = true
					break
				}
			}
		}
		if hasUnit {
			best = item
			break
		}
	}
	return best, nil
}

func formatCountLabel(count float64, singular, plural string) string {
	formatted := pythonFloatString(count)
	if !math.IsNaN(count) && !math.IsInf(count, 0) && count == math.Trunc(count) {
		formatted = fmt.Sprintf("%.0f", count)
	}
	label := plural
	if count == 1 {
		label = singular
	}
	return formatted + " " + label
}

func hasPythonWord(text, word string) bool {
	if word == "" {
		return false
	}
	for offset := 0; offset+len(word) <= len(text); {
		i := strings.Index(text[offset:], word)
		if i < 0 {
			return false
		}
		start := offset + i
		end := start + len(word)
		if pythonWordBoundaries(text, start, end) {
			return true
		}
		_, size := utf8.DecodeRuneInString(text[start:])
		offset = start + size
	}
	return false
}

func pythonWordBoundaries(text string, start, end int) bool {
	if start > 0 {
		previous, _ := utf8.DecodeLastRuneInString(text[:start])
		first, _ := utf8.DecodeRuneInString(text[start:])
		if isPythonWordRune(previous) == isPythonWordRune(first) {
			return false
		}
	}
	if end < len(text) {
		next, _ := utf8.DecodeRuneInString(text[end:])
		last, _ := utf8.DecodeLastRuneInString(text[:end])
		if isPythonWordRune(next) == isPythonWordRune(last) {
			return false
		}
	}
	return true
}

func isPythonWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// hasAbbreviation ports the anchored abbreviation pattern
// ^\D*\d+(?:\.\d*)?\s*<abbrev>\b.
func hasAbbreviation(text, abbreviation string) bool {
	i := 0
	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if unicode.IsDigit(r) {
			break
		}
		i += size
	}
	if i >= len(text) {
		return false
	}

	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsDigit(r) {
			break
		}
		i += size
	}

	if i < len(text) && text[i] == '.' {
		i++
		for i < len(text) {
			r, size := utf8.DecodeRuneInString(text[i:])
			if !unicode.IsDigit(r) {
				break
			}
			i += size
		}
	}

	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !isPythonSpace(r) {
			break
		}
		i += size
	}

	if !strings.HasPrefix(text[i:], abbreviation) {
		return false
	}
	end := i + len(abbreviation)
	if end < len(text) {
		next, _ := utf8.DecodeRuneInString(text[end:])
		if isPythonWordRune(next) {
			return false
		}
	}
	return true
}
