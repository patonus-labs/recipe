package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// AmeesSavoryDish ports recipe_scrapers.AmeesSavoryDish.
var ameesSavoryDishScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".wprm-recipe-ingredient-group .wprm-recipe-ingredient-name strong",
				".wprm-recipe-ingredient:not(:has(strong))",
			)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return ameesSavoryDishIngredients(ctx), true, nil
		},
	},
}

func ameesSavoryDishIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient:not(:has(strong))")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		parts := element.Find(".wprm-recipe-ingredient-amount, .wprm-recipe-ingredient-unit, .wprm-recipe-ingredient-name, .wprm-recipe-ingredient-notes")
		texts := make([]string, 0, parts.Length())
		parts.Each(func(_ int, part *goquery.Selection) {
			texts = append(texts, ameesSavoryDishStrippedText(ctx, part))
		})
		out = append(out, strings.Join(texts, " "))
	})
	return out
}

// ameesSavoryDishStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func ameesSavoryDishStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
