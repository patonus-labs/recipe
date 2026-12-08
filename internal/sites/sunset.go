package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Sunset ports recipe_scrapers.Sunset for sunset.com.
var sunsetScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": sunsetIngredientGroups,
	},
}

// sunsetIngredientGroups ports the site's custom grouping: walk the cooked
// ingredient entries, starting a new group at every cooked-heading.
func sunsetIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{}, true, nil
	}
	var groups []grouping.Group
	var current []string
	purpose := ""
	elements := ctx.DOM.Selections(".recipe-ingredients .cooked-single-ingredient")
	if elements != nil {
		elements.Each(func(_ int, element *goquery.Selection) {
			switch {
			case element.HasClass("cooked-heading"):
				if len(current) > 0 {
					groups = append(groups, grouping.Group{
						Ingredients: current,
						Purpose:     purpose,
					})
				}
				current = make([]string, 0, 1)
				purpose = normalize.String(element.Text())
			case element.HasClass("cooked-ingredient"):
				current = append(current, normalize.String(sunsetSeparatedText(ctx, element)))
			}
		})
	}
	if len(current) > 0 {
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     purpose,
		})
	}
	if groups == nil {
		groups = []grouping.Group{}
	}
	return groups, true, nil
}

// sunsetSeparatedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True) followed by whitespace collapsing.
func sunsetSeparatedText(ctx *Context, element *goquery.Selection) string {
	text := strings.Join(ctx.DOM.TextNodes(element), " ")
	return strings.Join(strings.Fields(text), " ")
}
