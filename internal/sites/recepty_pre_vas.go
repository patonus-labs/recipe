package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// ReceptyPreVas ports recipe_scrapers.ReceptyPreVas for receptyprevas.sk.
// Implemented fields: description, host, ingredient_groups
var receptyPreVasScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return receptyPreVasDescription(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return receptyPreVasIngredientGroups(ctx), true, nil
		},
	},
}

func receptyPreVasDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.single-content-self")
	if container == nil {
		return ""
	}
	parts := []string{}
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		if text := strings.TrimSpace(paragraph.Text()); text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, " ")
}

func receptyPreVasIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	table := ctx.DOM.Selection("table.ingredients-table")
	if table == nil {
		return groups
	}
	index := map[string]int{}
	purpose := ""
	rows := table.Find("tr")
	rows.Each(func(_ int, row *goquery.Selection) {
		if row.Find("div.ingredient-heading").Length() > 0 {
			purpose = strings.TrimSpace(row.Text())
			group := grouping.Group{
				Ingredients: []string{},
				Purpose:     purpose,
			}
			if position, ok := index[purpose]; ok {
				groups[position] = group
			} else {
				index[purpose] = len(groups)
				groups = append(groups, group)
			}
			return
		}

		name := ""
		if element := row.Find("span.ingredient-name").First(); element.Length() > 0 {
			name = strings.TrimSpace(element.Text())
		}
		amount := ""
		if element := row.Find("span.ingredient-amount").First(); element.Length() > 0 {
			amount = strings.TrimSpace(element.Text())
		}
		if amount != "" {
			name += ": " + amount
		}

		if purpose != "" {
			position, ok := index[purpose]
			if !ok {
				position = len(groups)
				index[purpose] = position
				groups = append(groups, grouping.Group{Ingredients: []string{}, Purpose: purpose})
			}
			groups[position].Ingredients = append(groups[position].Ingredients, name)
			return
		}
		position, ok := index[""]
		if !ok {
			position = len(groups)
			index[""] = position
			groups = append(groups, grouping.Group{Ingredients: []string{}})
		}
		groups[position].Ingredients = append(groups[position].Ingredients, name)
	})
	return groups
}
