package sites

import (
	"fmt"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// TheFlavorBender ports recipe_scrapers.TheFlavorBender.
// Hosts: theflavorbender.com
// Implemented fields: host, ingredient_groups
var theFlavorBenderScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			ingredients := ctx.Schema.Ingredients()
			groups := ctx.DOM.Selections(".wprm-recipe-ingredient-group")
			if groups == nil || groups.Length() == 0 {
				return []grouping.Group{{Ingredients: ingredients}}, true, nil
			}

			// Upstream trusts WPRM's DOM order and slices the flat schema list
			// by each group's element count instead of fuzzy matching.
			counts := make([]int, 0, groups.Length())
			count := 0
			groups.Each(func(_ int, group *goquery.Selection) {
				found := ctx.DOM.Find(group, ".wprm-recipe-ingredient").Length()
				counts = append(counts, found)
				count += found
			})
			if count != len(ingredients) {
				return nil, true, fmt.Errorf(
					"found %d grouped ingredients but was expecting to find %d",
					count,
					len(ingredients),
				)
			}

			result := make([]grouping.Group, 0, len(counts))
			start := 0
			groups.Each(func(index int, group *goquery.Selection) {
				end := start + counts[index]
				purpose := ""
				if heading := ctx.DOM.Find(group, ".wprm-recipe-ingredient-group-name"); heading != nil && heading.Length() > 0 {
					purpose = normalize.String(heading.First().Text())
				}
				result = append(result, grouping.Group{
					Ingredients: append([]string(nil), ingredients[start:end]...),
					Purpose:     purpose,
				})
				start = end
			})
			return result, true, nil
		},
	},
}
