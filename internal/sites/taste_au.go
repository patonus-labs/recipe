package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

// TasteAU ports recipe_scrapers.TasteAU for taste.com.au.
var tasteAUScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return tasteAUIngredients(ctx), true, nil
		},
		"ingredient_groups": tasteAUIngredientGroups,
		"instructions": func(ctx *Context) (any, bool, error) {
			return tasteAUInstructions(ctx), true, nil
		},
	},
}

func tasteAUIngredients(ctx *Context) []string {
	return Attrs(ctx, "div.ingredient-description", "data-raw-ingredient")
}

func tasteAUIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := tasteAUIngredients(ctx)
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		"li.section-heading h3",
		"div.ingredient-description",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

func tasteAUInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "step") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
