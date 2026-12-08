package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var aFarmGirlsDabblesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return aFarmGirlsDabblesIngredients(ctx), true, nil
		},
	},
}

func aFarmGirlsDabblesIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		parts := element.Find(".wprm-recipe-ingredient-amount, .wprm-recipe-ingredient-unit, .wprm-recipe-ingredient-name, .wprm-recipe-ingredient-notes")
		texts := make([]string, 0, parts.Length())
		parts.Each(func(_ int, part *goquery.Selection) {
			if text := aFarmGirlsDabblesStrippedText(ctx, part); text != "" {
				texts = append(texts, text)
			}
		})
		out = append(out, strings.TrimSpace(strings.Join(texts, " ")))
	})
	return out
}

// aFarmGirlsDabblesStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without separators.
func aFarmGirlsDabblesStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
