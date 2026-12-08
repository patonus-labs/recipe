package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// OhSweetBasil ports recipe_scrapers.OhSweetBasil for ohsweetbasil.com.
// Implemented fields: host, ingredient_groups, ingredients
var ohSweetBasilScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return ohSweetBasilIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".wprm-recipe-ingredient-group h4",
				`.wprm-recipe-ingredient-group li.wprm-recipe-ingredient:has(.wprm-recipe-ingredient-name)`,
			)
		},
	},
}

const ohSweetBasilIngredientParts = ".wprm-recipe-ingredient-amount, .wprm-recipe-ingredient-unit, .wprm-recipe-ingredient-name, .wprm-recipe-ingredient-notes"

func ohSweetBasilIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient-group li.wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if element.Find(".wprm-recipe-ingredient-name").Length() == 0 {
			return
		}
		parts := element.Find(ohSweetBasilIngredientParts)
		texts := make([]string, 0, parts.Length())
		parts.Each(func(_ int, part *goquery.Selection) {
			text := ohSweetBasilStrippedText(ctx, part)
			if text != "" {
				texts = append(texts, text)
			}
		})
		out = append(out, strings.TrimSpace(strings.Join(texts, " ")))
	})
	return out
}

// ohSweetBasilStrippedText mirrors BeautifulSoup's get_text(strip=True)
// without a separator.
func ohSweetBasilStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
