package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// CdKitchen ports recipe_scrapers.CdKitchen for cdkitchen.com.
// Implemented fields: host, ingredient_groups, ingredients
var cdKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return cdKitchenIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return cdKitchenIngredientGroups(ctx), true, nil
		},
	},
}

const cdKitchenIngredientSelector = `p.ml-30 span[itemprop="recipeIngredient"]`

func cdKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(cdKitchenIngredientSelector)
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if element.Find("span.uline.big2").Length() > 0 {
			return
		}
		out = append(out, cdKitchenCollapsedText(ctx, element))
	})
	return out
}

func cdKitchenIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	elements := ctx.DOM.Selections(cdKitchenIngredientSelector)
	if elements == nil {
		return groups
	}
	current := -1
	elements.Each(func(_ int, element *goquery.Selection) {
		if element.Find("span.uline.big2").Length() > 0 {
			purpose := cdKitchenCollapsedText(ctx, element)
			groups = append(groups, grouping.Group{
				Ingredients: []string{},
				Purpose:     purpose,
			})
			current = len(groups) - 1
			return
		}
		if current < 0 {
			groups = append(groups, grouping.Group{Ingredients: []string{}})
			current = len(groups) - 1
		}
		groups[current].Ingredients = append(groups[current].Ingredients, cdKitchenCollapsedText(ctx, element))
	})
	return groups
}

// cdKitchenCollapsedText mirrors " ".join(el.get_text(strip=True).split()).
func cdKitchenCollapsedText(ctx *Context, element *goquery.Selection) string {
	return strings.Join(strings.Fields(cdKitchenStrippedText(ctx, element)), " ")
}

// cdKitchenStrippedText mirrors BeautifulSoup's get_text(strip=True) without a
// separator.
func cdKitchenStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
