package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// SimpleGreenSmoothies ports recipe_scrapers.SimpleGreenSmoothies.
var simpleGreenSmoothiesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return simpleGreenSmoothiesIngredients(ctx), true, nil
		},
	},
}

func simpleGreenSmoothiesIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	selectors := []string{
		".wprm-recipe-ingredient-amount",
		".wprm-recipe-ingredient-unit",
		".wprm-recipe-ingredient-name",
		".wprm-recipe-ingredient-notes",
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		parts := make([]string, 0, len(selectors))
		for _, selector := range selectors {
			part := element.Find(selector).First()
			if part.Length() == 0 {
				continue
			}
			if text := simpleGreenSmoothiesStrippedText(ctx, part); text != "" {
				parts = append(parts, text)
			}
		}
		out = append(out, strings.Join(parts, " "))
	})
	return out
}

// simpleGreenSmoothiesStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func simpleGreenSmoothiesStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
