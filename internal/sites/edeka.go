package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// EDEKA ports recipe_scrapers.EDEKA for edeka.de.
var eDEKAScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return edekaIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div.o-recipes-m315-method__item-content"), "\n"), true, nil
		},
	},
}

func edekaIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	prefix := "o-recipes-m314-ingredients-and-serves__ingredients-"
	items := ctx.DOM.Selections("li.o-recipes-m314-ingredients-and-serves__ingredients-item")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		count := item.Find("span[data-element='" + prefix + "count']").First().Text()
		unit := item.Find("span[data-element='" + prefix + "unit']").First().Text()
		label := item.Find("span[data-element='" + prefix + "label']").First().Text()
		out = append(out, normalize.String(count+" "+unit+" "+label))
	})
	return out
}
