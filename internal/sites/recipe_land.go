package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// RecipeLand ports recipe_scrapers.RecipeLand for recipeland.com.
var recipeLandScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": recipeLandIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return recipeLandIngredients(ctx), true, nil
		},
	},
}

func recipeLandIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	rows := ctx.DOM.Selections("#ingredient_list tbody tr")
	if rows == nil {
		return out
	}
	rows.Each(func(_ int, row *goquery.Selection) {
		if row.Find("th.i-head").Length() > 0 {
			return
		}
		out = append(out, recipeLandIngredientRow(row))
	})
	return out
}

// recipeLandIngredientRow ports _parse_ingredient_row. Missing cells become
// the literal "None" because upstream interpolates the optional values into an
// f-string.
func recipeLandIngredientRow(row *goquery.Selection) string {
	amount := "None"
	if element := row.Find(".amount").First(); element.Length() > 0 {
		amount = element.Text()
	}
	measure := "None"
	if element := row.Find(".measure").First(); element.Length() > 0 {
		measure = element.Text()
	}
	ingredient := "None"
	if element := row.Find(".ingred").First(); element.Length() > 0 {
		ingredient = element.Text()
	}
	return normalize.String(amount + " " + measure + " " + ingredient)
}

// recipeLandIngredientGroups walks the ingredient table, starting a new group
// at every th.i-head header.
func recipeLandIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	rows := ctx.DOM.Selections("#ingredient_list tbody tr")
	if rows == nil {
		return []grouping.Group{}, true, nil
	}
	groups := []grouping.Group{}
	currentPurpose := ""
	currentIngredients := []string{}
	rows.Each(func(_ int, row *goquery.Selection) {
		if header := row.Find("th.i-head").First(); header.Length() > 0 {
			if currentPurpose != "" || len(currentIngredients) > 0 {
				groups = append(groups, grouping.Group{
					Ingredients: currentIngredients,
					Purpose:     currentPurpose,
				})
			}
			currentPurpose = recipeLandStrippedText(ctx, header)
			currentIngredients = []string{}
			return
		}
		fullIngredient := recipeLandIngredientRow(row)
		if fullIngredient != "" {
			currentIngredients = append(currentIngredients, fullIngredient)
		}
	})
	if currentPurpose != "" || len(currentIngredients) > 0 {
		groups = append(groups, grouping.Group{
			Ingredients: currentIngredients,
			Purpose:     currentPurpose,
		})
	}
	return groups, true, nil
}

// recipeLandStrippedText mirrors BeautifulSoup's get_text(strip=True).
func recipeLandStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
