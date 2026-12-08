package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// CulinaryHill ports recipe_scrapers.CulinaryHill for culinaryhill.com.
var culinaryHillScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return culinaryHillIngredients(ctx), true, nil
		},
	},
}

// culinaryHillIngredients ports the site's ingredient list, keeping only the
// WPRM ingredient items and removing the leading checklist glyph.
func culinaryHillIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("ul.wprm-recipe-ingredients > li.wprm-recipe-ingredient").Each(func(_ int, item *goquery.Selection) {
		text := culinaryHillJoinedText(ctx, item)
		text = strings.ReplaceAll(text, "▢", "")
		out = append(out, strings.TrimSpace(text))
	})
	return out
}

// culinaryHillJoinedText mirrors BeautifulSoup's get_text(" ", strip=True):
// trim every text node, drop empty ones, and join the rest with a space.
func culinaryHillJoinedText(ctx *Context, selection *goquery.Selection) string {
	parts := []string{}
	for _, text := range ctx.DOM.TextNodes(selection) {
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}
