package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// CleanEatingKitchen ports recipe_scrapers.CleanEatingKitchen for
// cleaneatingkitchen.com.
var cleanEatingKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": cleanEatingKitchenIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return cleanEatingKitchenIngredients(ctx), true, nil
		},
	},
}

// cleanEatingKitchenIngredients returns list items that are not group
// headings, mirroring li:not(:has(strong)) and get_text(" ", strip=True).
func cleanEatingKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".tasty-recipes-ingredients ul li")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Find("strong").Length() > 0 {
			return
		}
		out = append(out, cleanEatingKitchenSpacedText(ctx, item))
	})
	return out
}

func cleanEatingKitchenIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		cleanEatingKitchenIngredients(ctx),
		ctx.DOM,
		".tasty-recipes-ingredients ul li:has(strong)",
		".tasty-recipes-ingredients ul li:not(:has(strong))",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// cleanEatingKitchenSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func cleanEatingKitchenSpacedText(ctx *Context, selection *goquery.Selection) string {
	var parts []string
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}
