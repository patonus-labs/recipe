package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// Arla ports recipe_scrapers.Arla for arla.se.
var arlaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return arlaIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return arlaInstructions(ctx), true, nil
		},
		"ingredient_groups": arlaIngredientGroups,
	},
}

func arlaIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	rows := ctx.DOM.Selections(".c-recipe__ingredients-group tr")
	if rows == nil {
		return out
	}
	rows.Each(func(_ int, row *goquery.Selection) {
		if ingredient := arlaRowIngredient(ctx, row, false); ingredient != "" {
			out = append(out, ingredient)
		}
	})
	return out
}

func arlaInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	placeholders := map[string]bool{
		"Första instruktionen": true,
		"Nästa instruktion":    true, //nolint:misspell // Swedish page text
		"Sista instruktionen":  true,
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if placeholders[line] {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func arlaIngredientGroups(ctx *Context) (any, bool, error) {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups, true, nil
	}
	containers := ctx.DOM.Selections(".c-recipe__ingredients-group")
	if containers == nil {
		return groups, true, nil
	}
	containers.Each(func(_ int, container *goquery.Selection) {
		purpose := ""
		if heading := container.Find("h3").First(); heading.Length() > 0 {
			purpose = arlaStrippedText(ctx, heading)
		}

		ingredients := []string{}
		container.Find("tr").Each(func(_ int, row *goquery.Selection) {
			if ingredient := arlaRowIngredient(ctx, row, true); ingredient != "" {
				ingredients = append(ingredients, ingredient)
			}
		})
		if len(ingredients) > 0 {
			groups = append(groups, grouping.Group{
				Ingredients: ingredients,
				Purpose:     purpose,
			})
		}
	})
	return groups, true, nil
}

func arlaRowIngredient(ctx *Context, row *goquery.Selection, capitalize bool) string {
	name := ""
	if nameElement := row.Find("th").First(); nameElement.Length() > 0 {
		name = arlaStrippedText(ctx, nameElement)
	}
	amount := ""
	if amountElement := row.Find("td").First(); amountElement.Length() > 0 {
		amount = arlaStrippedText(ctx, amountElement)
	}
	if capitalize && name != "" {
		runes := []rune(name)
		name = strings.ToUpper(string(runes[0])) + string(runes[1:])
	}
	return strings.TrimSpace(amount + " " + name)
}

// arlaStrippedText mirrors BeautifulSoup's get_text(strip=True): every text
// node is stripped and concatenated without separators.
func arlaStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
