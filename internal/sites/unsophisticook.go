package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Unsophisticook ports recipe_scrapers.Unsophisticook.
var unsophisticookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return unsophisticookEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients li")
		},
	},
}

func unsophisticookEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("div.mv-create-products-product-name")
	if items == nil {
		return out
	}
	seen := map[string]bool{}
	items.Each(func(_ int, item *goquery.Selection) {
		value := normalize.String(item.Text())
		if seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	return out
}
