package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

// LazyCatKitchen ports recipe_scrapers.LazyCatKitchen.
// Hosts: lazycatkitchen.com
// Implemented fields: host, ingredient_groups
var lazyCatKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			value, handled, err := Grouped(ctx, ".ingredients-section p", ".ingredients-section li")
			if err != nil || !handled {
				return value, handled, err
			}
			groups, ok := value.([]grouping.Group)
			if !ok || len(groups) != 1 {
				return value, handled, nil
			}
			// A lone "Ingredients" heading is dropped upstream.
			if purpose := strings.ToLower(strings.TrimSpace(groups[0].Purpose)); purpose == "" || purpose == "ingredients" {
				return []grouping.Group{{Ingredients: groups[0].Ingredients}}, handled, nil
			}
			return groups, handled, nil
		},
	},
}
