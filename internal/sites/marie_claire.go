package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// MarieClaire ports recipe_scrapers.MarieClaire for marieclaire.fr.
// Implemented fields: host, ingredient_groups, ingredients
var marieClaireScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return marieClaireIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				`.Article-recipeText:has(ul:not(.Article-recipeItems)) > p > strong`,
				`.Article-recipeText:has(ul:not(.Article-recipeItems)) > ul:not(.Article-recipeItems) > li`,
			)
		},
	},
}

// marieClaireIngredientSelector is upstream's :has(> ul:not(...)) selector
// rewritten because cascadia does not accept a leading combinator inside
// :has(). The direct-child part of the selector is unchanged.
const marieClaireIngredientSelector = `.Article-recipeText:has(ul:not(.Article-recipeItems)) > ul:not(.Article-recipeItems) > li`

func marieClaireIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(marieClaireIngredientSelector)
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		out = append(out, marieClaireSeparatedText(ctx, element))
	})
	return out
}

// marieClaireSeparatedText mirrors BeautifulSoup's
// get_text(" ", strip=True).
func marieClaireSeparatedText(ctx *Context, element *goquery.Selection) string {
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(element) {
		if node = strings.TrimSpace(node); node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}
