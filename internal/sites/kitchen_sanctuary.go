package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// KitchenSanctuary ports recipe_scrapers.KitchenSanctuary for
// kitchensanctuary.com.
var kitchenSanctuaryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": kitchenSanctuaryIngredientGroups,
	},
}

// kitchenSanctuaryIngredientGroups ports the site's custom grouping: slice the
// schema ingredients by the <li> count of each WPRM ingredient group.
func kitchenSanctuaryIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil || ctx.Schema == nil || !ctx.Schema.Available() {
		return nil, false, nil
	}
	ingredients := ctx.Schema.Ingredients()
	groups := ctx.DOM.Selections("div.wprm-recipe-ingredient-group")
	if groups == nil {
		return []grouping.Group{}, true, nil
	}
	out := make([]grouping.Group, 0, groups.Length())
	base := 0
	groups.Each(func(_ int, group *goquery.Selection) {
		count := base + group.Find("li").Length()
		start := base
		if start > len(ingredients) {
			start = len(ingredients)
		}
		end := count
		if end > len(ingredients) {
			end = len(ingredients)
		}
		purpose := ""
		if heading := group.Find("h4.wprm-recipe-ingredient-group-name").First(); heading.Length() > 0 {
			purpose = heading.Text()
		}
		out = append(out, grouping.Group{
			Ingredients: append([]string(nil), ingredients[start:end]...),
			Purpose:     purpose,
		})
		base = count
	})
	return out, true, nil
}
