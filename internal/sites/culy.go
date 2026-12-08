package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Culy ports recipe_scrapers.Culy for culy.nl.
var culyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients h3", ".ingredients ul li[itemprop='ingredients'], .ingredients ul li")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return culyInstructions(ctx), true, nil
		},
	},
}

func culyInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("ol li")
	if items == nil {
		return ""
	}
	lines := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		var b strings.Builder
		for _, node := range ctx.DOM.TextNodes(item) {
			b.WriteString(strings.TrimSpace(node))
		}
		lines = append(lines, b.String())
	})
	return strings.Join(lines, "\n")
}
