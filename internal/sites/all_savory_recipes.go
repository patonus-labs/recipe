package sites

import "strings"

// AllSavoryRecipes ports recipe_scrapers.AllSavoryRecipes for allsavoryrecipes.com.
var allSavoryRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"instructions": func(ctx *Context) (any, bool, error) {
			return allSavoryRecipesInstructions(ctx), true, nil
		},
	},
}

// allSavoryRecipesInstructions drops schema step headings.
func allSavoryRecipesInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "Step") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
