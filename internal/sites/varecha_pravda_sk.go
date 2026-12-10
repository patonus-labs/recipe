package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// VarechaPravdaSK ports recipe_scrapers.VarechaPravdaSK for varecha.pravda.sk.
var varechaPravdaSKScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return varechaPravdaSKIngredients(ctx), true, nil
		},
		"ingredient_groups": varechaPravdaSKIngredientGroups,
	},
}

func varechaPravdaSKIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	rows := ctx.DOM.Selections("div.suroviny table tr.recipe-ingredients__row")
	if rows == nil {
		return out
	}
	rows.Each(func(_ int, row *goquery.Selection) {
		out = append(out, varechaPravdaSKFormatIngredient(row))
	})
	return out
}

func varechaPravdaSKFormatIngredient(row *goquery.Selection) string {
	name := ""
	if element := row.Find("td.recipe-ingredients__ingredient").First(); element.Length() > 0 {
		name = normalize.String(element.Text())
	}
	amount := ""
	if element := row.Find("td.recipe-ingredients__amount").First(); element.Length() > 0 {
		amount = normalize.String(element.Text())
	}
	if amount != "" {
		return amount + " " + name
	}
	return name
}

func varechaPravdaSKIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := varechaPravdaSKIngredients(ctx)
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		".recipe-ingredients__group",
		".recipe-ingredients__row",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}
