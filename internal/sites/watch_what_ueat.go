package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// WatchWhatUEat ports recipe_scrapers.WatchWhatUEat for watchwhatueat.com.
var watchWhatUEatScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return watchWhatUEatIngredients(ctx), true, nil
		},
	},
}

// watchWhatUEatIngredients assembles each ingredient from its amount, unit,
// name, and notes parts in document order.
func watchWhatUEatIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections(".wprm-recipe-ingredient").Each(func(_ int, element *goquery.Selection) {
		parts := []string{}
		element.Find(".wprm-recipe-ingredient-amount, .wprm-recipe-ingredient-unit, .wprm-recipe-ingredient-name, .wprm-recipe-ingredient-notes").Each(func(_ int, part *goquery.Selection) {
			parts = append(parts, watchWhatUEatStrippedText(ctx, part))
		})
		out = append(out, strings.TrimSpace(strings.Join(parts, " ")))
	})
	return out
}

// watchWhatUEatStrippedText mirrors BeautifulSoup's get_text(strip=True).
func watchWhatUEatStrippedText(ctx *Context, selection *goquery.Selection) string {
	var builder strings.Builder
	for _, text := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(text))
	}
	return builder.String()
}
