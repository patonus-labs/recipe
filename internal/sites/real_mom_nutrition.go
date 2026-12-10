package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// RealMomNutrition ports recipe_scrapers.RealMomNutrition for
// realmomnutrition.com.
var realMomNutritionScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return realMomNutritionEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients ul li")
		},
	},
}

// realMomNutritionEquipment reads the MV Create product names.
func realMomNutritionEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("ul.mv-create-products-list div.mv-create-products-product-name").Each(func(_ int, item *goquery.Selection) {
		out = append(out, realMomNutritionStrippedText(ctx, item))
	})
	return out
}

// realMomNutritionStrippedText mirrors BeautifulSoup's get_text(strip=True).
func realMomNutritionStrippedText(ctx *Context, selection *goquery.Selection) string {
	var out strings.Builder
	for _, text := range ctx.DOM.TextNodes(selection) {
		out.WriteString(strings.TrimSpace(text))
	}
	return out.String()
}
