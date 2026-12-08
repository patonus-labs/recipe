package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Drinkoteket ports recipe_scrapers.Drinkoteket.
var drinkoteketScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return drinkoteketEquipment(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return drinkoteketIngredients(ctx), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return "", true, nil
		},
	},
}

func drinkoteketIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("ul.ingredients > li")
	if items == nil {
		return out
	}
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if item.HasClass("separator") {
			return false
		}
		text := item.Text()
		if text != "" {
			out = append(out, strings.TrimSpace(text))
		}
		return true
	})
	return out
}

func drinkoteketEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("div.rbs-img-content")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, drinkoteketStrippedText(ctx, item))
	})
	return out
}

// drinkoteketStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func drinkoteketStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
