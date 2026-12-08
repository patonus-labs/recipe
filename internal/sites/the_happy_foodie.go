package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// TheHappyFoodie ports recipe_scrapers.TheHappyFoodie for
// thehappyfoodie.co.uk.
// Implemented fields: host, ingredient_groups, ingredients
var theHappyFoodieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return theHappyFoodieIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".heading th",
				".hf-ingredients__single-group tr:not(.heading, .spacer)",
			)
		},
	},
}

func theHappyFoodieIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection("div.hf-ingredients__container")
	if container == nil {
		return out
	}
	container.Find("tr").Each(func(_ int, row *goquery.Selection) {
		if class, ok := row.Attr("class"); ok && strings.TrimSpace(class) != "" {
			return
		}
		cells := row.Find("td")
		if cells.Length() < 2 {
			return
		}
		amount := cells.Eq(0).Text()
		name := cells.Eq(1).Text()
		out = append(out, normalize.String(amount+" "+name))
	})
	return out
}
