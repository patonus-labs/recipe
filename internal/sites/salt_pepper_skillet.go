package sites

import (
	"strings"
	"unicode"
)

// SaltPepperSkillet ports recipe_scrapers.SaltPepperSkillet.
var saltPepperSkilletScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return "", true, nil
			}
			author, err := ctx.Schema.Author()
			if err != nil {
				return nil, true, err
			}
			return saltPepperSkilletTitle(author), true, nil
		},
		"equipment": Equipment,
	},
}

// saltPepperSkilletTitle mirrors Python's str.title(): uppercase a letter that
// follows a non-letter, lowercase every other letter, and leave non-letters
// untouched.
func saltPepperSkilletTitle(value string) string {
	var b strings.Builder
	previousLetter := false
	for _, r := range value {
		if unicode.IsLetter(r) {
			if previousLetter {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
			previousLetter = true
			continue
		}
		b.WriteRune(r)
		previousLetter = false
	}
	return b.String()
}
