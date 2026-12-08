package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var bofrostScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"nutrients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			nutrients := map[string]string{}
			container := ctx.DOM.Selection(".recipe-nutrations")
			if container == nil {
				return nutrients, true, nil
			}
			names := map[string]string{
				"calories":            "Kalorien",
				"fatContent":          "Fett",
				"saturatedFatContent": "Gesättigte Fette",
				"carbohydrateContent": "Kohlenhydrate",
				"sugarContent":        "Zucker",
				"proteinContent":      "Eiweiß",
				"sodiumContent":       "Salz",
				"fiberContent":        "Ballaststoffe",
			}
			container.Find(".row").Each(func(_ int, row *goquery.Selection) {
				items := row.Find(".col-6.recipe-nutrations-item")
				if items.Length() != 2 {
					return
				}
				key := strings.ReplaceAll(strings.TrimSpace(items.Eq(0).Text()), ":", "")
				for field, name := range names {
					if key != name {
						continue
					}
					nutrients[field] = normalize.String(strings.TrimSpace(items.Eq(1).Text()))
					break
				}
			})
			return nutrients, true, nil
		},
	},
}
