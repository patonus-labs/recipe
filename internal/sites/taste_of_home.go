package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// TasteOfHome ports recipe_scrapers.TasteOfHome for tasteofhome.com.
// Implemented fields: host, ingredient_groups, ingredients
var tasteOfHomeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return tasteOfHomeIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ingredient-item.sub-ingredient-title",
				".ingredients-list > .ingredient-item:not(.sub-ingredient-title), .sub-ingredients .ingredient-item",
			)
		},
	},
}

func tasteOfHomeIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".ingredient-item:not(.sub-ingredient-title)")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		out = append(out, tasteOfHomeStrippedText(ctx, element))
	})
	return out
}

// tasteOfHomeStrippedText mirrors BeautifulSoup's get_text(strip=True) without
// a separator.
func tasteOfHomeStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
