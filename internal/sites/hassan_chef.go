package sites

import (
	"strings"
	"unicode"
)

// HassanChef ports recipe_scrapers.HassanChef for hassanchef.com.
var hassanChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": hassanChefAuthor,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, `#recipe-card p[style*="font-style: italic"]`, `#recipe-card ul[itemprop="recipeIngredient"] li`)
		},
	},
}

func hassanChefAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	author, err := ctx.Schema.Author()
	if err != nil {
		return "", true, nil //nolint:nilerr // fall back to an empty author
	}
	return hassanChefTitle(author), true, nil
}

// hassanChefTitle ports Python str.title(): apostrophes and other non-letters
// start a new word, and the rest of each word is lowercased.
func hassanChefTitle(value string) string {
	var b strings.Builder
	inWord := false
	for _, r := range value {
		if !unicode.IsLetter(r) {
			b.WriteRune(r)
			inWord = false
			continue
		}
		if inWord {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(unicode.ToTitle(r))
		}
		inWord = true
	}
	return b.String()
}
